package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
	"gopkg.in/yaml.v3"

	"usb-secret-scanner/internal/history"
	"usb-secret-scanner/internal/platform/config"
	"usb-secret-scanner/internal/platform/drive"
	"usb-secret-scanner/internal/report"
	"usb-secret-scanner/internal/scanner/deep"
	"usb-secret-scanner/internal/scanner/engine"
	"usb-secret-scanner/internal/scanner/rules"

	goruntime "runtime"
)

type App struct {
	ctx        context.Context
	cfg        *config.Config
	cancel     context.CancelFunc
	mu         sync.Mutex
	engine     *engine.Engine
	lastReport string
}

func NewApp() *App { return &App{} }

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	logPath := filepath.Join(os.TempDir(), "scanner_debug.log")
	logFile, err := os.Create(logPath)
	if err == nil {
		defer logFile.Close()
	}
	log := func(msg string) {
		if logFile != nil {
			logFile.WriteString(msg + "\n")
		}
	}

	log("startup begin")

	// tools giải nén TRƯỚC — không phụ thuộc config
	if err := deep.EnsureToolsFromBlob(toolsDat); err != nil {
		log("tools err: " + err.Error())
	} else {
		log("tools ok available=" + fmt.Sprint(deep.Available()))
	}

	cfgPath := filepath.Join(exeDir(), "configs", "config.yaml")
	cfgPaths := []string{cfgPath}
	if drive.IsRemovable(exeDir()) {
		cfgPaths = append([]string{filepath.Join(userDataDir(), "configs", "config.yaml")}, cfgPaths...)
	}
	var cfg *config.Config
	for _, path := range cfgPaths {
		cfg, err = config.Load(path)
		if err == nil {
			break
		}
	}
	if err != nil {
		cfg, err = config.Parse(defaultConfigYAML)
	}
	if err != nil {
		log("config err: " + err.Error())
		return
	}
	if drive.IsRemovable(cfg.ExeDir) {
		localRulesDir := filepath.Join(userDataDir(), "rules")
		if _, err := os.Stat(filepath.Join(localRulesDir, "default.json")); err == nil {
			cfg.Rules.Dir = localRulesDir
		}
	}
	a.cfg = cfg
	log("config ok exeDir=" + cfg.ExeDir)
}

func userDataDir() string {
	base, err := os.UserCacheDir()
	if err != nil {
		base = os.TempDir()
	}
	return filepath.Join(base, "usb-scanner", "scanner")
}

// outDir report/checkpoint: exe trên USB -> ghi vào máy, không ghi USB.
func (a *App) outDir() string {
	if a.cfg == nil {
		return userDataDir()
	}
	if drive.IsRemovable(a.cfg.ExeDir) {
		return userDataDir()
	}
	return config.OutputDir(a.cfg.ExeDir, a.cfg.Report.OutputDir)
}

func (a *App) configFile() string {
	if a.cfg != nil && drive.IsRemovable(a.cfg.ExeDir) {
		return filepath.Join(userDataDir(), "configs", "config.yaml")
	}
	return filepath.Join(exeDir(), "configs", "config.yaml")
}

// GetConfig trả config cho tab Settings.
func (a *App) GetConfig() *config.Config { return a.cfg }

// ListDrives enum ổ đĩa/thư mục root.
func (a *App) ListDrives() []drive.Drive { return drive.List() }

// DeepAvailable badge trên tab Scan.
func (a *App) DeepAvailable() bool { return deep.Available() }

// configHashParts các field ảnh hưởng kết quả — đổi -> checkpoint invalidate.
func (a *App) configHashParts(extensions []string) []string {
	return []string{
		a.cfg.Scan.Mode,
		a.cfg.Scan.ScanScope,
		a.cfg.Rules.Case,
		a.cfg.Rules.Dir,
		strings.Join(extensions, ","),
		fmt.Sprint(a.cfg.MinScore()),
		fmt.Sprint(a.cfg.Scan.MaxFileSizeMB),
		fmt.Sprint(a.cfg.Scan.IncludeHidden),
		fmt.Sprint(a.cfg.Scan.IncludeTemp),
		strings.Join(a.cfg.Scan.SkipPaths, ","),
	}
}

var supportedScanExtensions = map[string]struct{}{
	"pdf": {}, "doc": {}, "docx": {}, "xls": {}, "xlsx": {}, "ppt": {}, "pptx": {},
	"png": {}, "jpg": {}, "jpeg": {}, "tif": {}, "tiff": {}, "bmp": {}, "gif": {},
}

func normalizeScanExtensions(extensions []string) ([]string, error) {
	normalized := make([]string, 0, len(extensions))
	seen := make(map[string]struct{}, len(extensions))
	for _, extension := range extensions {
		extension = strings.ToLower(strings.TrimPrefix(strings.TrimSpace(extension), "."))
		if _, ok := supportedScanExtensions[extension]; !ok {
			return nil, fmt.Errorf("định dạng tệp không được hỗ trợ: %q", extension)
		}
		if _, ok := seen[extension]; ok {
			continue
		}
		seen[extension] = struct{}{}
		normalized = append(normalized, extension)
	}
	if len(normalized) == 0 {
		return nil, fmt.Errorf("chọn ít nhất một loại tệp để quét")
	}
	sort.Strings(normalized)
	return normalized, nil
}

// StartScan starts a scan using the selected roots and file extensions.
func (a *App) StartScan(roots []string, extensions []string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.cancel != nil {
		return nil // đang chạy
	}
	if a.cfg == nil {
		return fmt.Errorf("config chưa được khởi tạo")
	}
	extensions, err := normalizeScanExtensions(extensions)
	if err != nil {
		return err
	}
	lib, err := rules.Load(a.cfg.Rules.Dir, rulesEmbed, a.cfg.Rules.Case)
	if err != nil {
		return err
	}
	engineCfg := *a.cfg
	engineCfg.Report.OutputDir = a.outDir()
	engineCfg.Scan.Extensions = extensions
	eng := engine.New(&engineCfg, lib)
	a.engine = eng
	ctx, cancel := context.WithCancel(context.Background())
	a.cancel = cancel

	go func() {
		defer func() { a.mu.Lock(); a.cancel = nil; a.mu.Unlock() }()

		// checkpoint: resume chỉ quét file mới/đổi (spec §7)
		outDir := a.outDir()
		cpPath := filepath.Join(outDir, "checkpoint.json")
		hash := history.ConfigHash(a.configHashParts(extensions)...)
		seen := history.Load(cpPath).ValidFor(hash)
		go a.emitProgress()
		deepJobs := eng.Scan(ctx, roots, seen)
		var wg sync.WaitGroup
		for i := 0; i < 3; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				eng.DeepWorker(ctx, deepJobs, 2)
			}()
		}
		wg.Wait()

		// ghi report kể cả khi cancel giữa chừng (partial report)
		findings, _ := eng.Results()
		reportPath, rerr := report.Write(outDir, a.cfg.Report.Format, a.cfg.Scan.Mode, findings)
		if rerr != nil {
			runtime.EventsEmit(a.ctx, "scan:error", "report: "+rerr.Error())
		} else {
			a.mu.Lock()
			a.lastReport = reportPath
			a.mu.Unlock()
		}

		// lưu checkpoint mới
		cp := &history.Checkpoint{ConfigHash: hash, Files: map[string]int64{}}
		for p, mt := range seen { // giữ lại file không đổi từ checkpoint cũ
			cp.Files[p] = mt
		}
		for _, fi := range eng.ScannedFiles() {
			cp.Files[fi.Path] = fi.ModTime
		}
		if err := cp.Save(cpPath); err != nil {
			runtime.EventsEmit(a.ctx, "scan:error", "checkpoint: "+err.Error())
		}

		runtime.EventsEmit(a.ctx, "scan:done", map[string]any{
			"report": reportPath,
		})
	}()
	return nil
}

func (a *App) emitProgress() {
	for {
		a.mu.Lock()
		eng, running := a.engine, a.cancel != nil
		a.mu.Unlock()
		if eng == nil || !running {
			return
		}
		runtime.EventsEmit(a.ctx, "scan:progress", eng.Progress())
		select {
		case <-a.ctx.Done():
			return
		case <-time.After(500 * time.Millisecond):
		}
	}
}

// CancelScan hủy scan — vẫn giữ partial results + partial report.
func (a *App) CancelScan() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.cancel != nil {
		a.cancel()
	}
}

// GetResults trả findings + errors sau scan.
func (a *App) GetResults() map[string]any {
	a.mu.Lock()
	eng := a.engine
	a.mu.Unlock()
	if eng == nil {
		return map[string]any{"findings": []any{}, "errors": []any{}}
	}
	f, errs := eng.Results()
	if f == nil {
		f = []engine.Finding{}
	}
	if errs == nil {
		errs = []engine.ScanError{}
	}
	return map[string]any{
		"findings": f,
		"errors":   errs,
		"verdict":  engine.Verdict(f),
	}
}

// ListRules trả danh sách rule đang active cho tab Quy tắc.
func (a *App) ListRules() ([]rules.Rule, error) {
	lib, err := rules.Load(a.cfg.Rules.Dir, rulesEmbed, a.cfg.Rules.Case)
	if err != nil {
		return nil, err
	}
	return lib.All(), nil
}

// rulesFile resolves the disk override for the default rule set.
func (a *App) rulesFile() string {
	if a.cfg == nil {
		return filepath.Join(exeDir(), "rules", "default.json")
	}
	if drive.IsRemovable(a.cfg.ExeDir) {
		return filepath.Join(userDataDir(), "rules", "default.json")
	}
	dir := a.cfg.Rules.Dir
	if dir == "" {
		dir = filepath.Join(a.cfg.ExeDir, "rules")
	}
	return filepath.Join(dir, "default.json")
}

// SaveRules writes the complete rule set to disk so subsequent scans use it.
func (a *App) SaveRules(list []rules.Rule) error {
	if a.cfg == nil {
		return fmt.Errorf("config chưa được khởi tạo")
	}
	for i := range list {
		if err := rules.Validate(list[i]); err != nil {
			return err
		}
	}
	path := a.rulesFile()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(map[string]any{
		"name":  "default",
		"rules": list,
	}, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return err
	}
	if drive.IsRemovable(a.cfg.ExeDir) {
		a.cfg.Rules.Dir = filepath.Dir(path)
	}
	return nil
}

// ValidateRule validates a rule without loading the rule library.
func (a *App) ValidateRule(r rules.Rule) string {
	if err := rules.Validate(r); err != nil {
		return err.Error()
	}
	return ""
}

// SaveConfig writes config.yaml and applies the new configuration immediately.
func (a *App) SaveConfig(c *config.Config) error {
	if a.cfg == nil {
		return fmt.Errorf("config chưa được khởi tạo")
	}
	if c == nil {
		return fmt.Errorf("config không được để trống")
	}
	data, err := yaml.Marshal(c)
	if err != nil {
		return err
	}
	path := a.configFile()
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return err
	}
	c.ExeDir = a.cfg.ExeDir
	a.cfg = c
	return nil
}

// ListReports liệt kê scan_report_* trong scanner/ cho tab Lịch sử.
func (a *App) ListReports() []string {
	dir := a.outDir()
	entries, err := filepath.Glob(filepath.Join(dir, "scan_report_*"))
	if err != nil {
		return nil
	}
	return entries
}

func (a *App) PickDirectory() (string, error) {
	return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Chọn thư mục cần quét",
	})
}

func (a *App) OpenPath(path string) error {
	var cmd *exec.Cmd
	switch goruntime.GOOS {
	case "darwin":
		cmd = exec.Command("open", path)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", path)
	default:
		cmd = exec.Command("xdg-open", path)
	}
	return cmd.Start()
}

func exeDir() string {
	exe, err := os.Executable()
	if err != nil {
		return "."
	}
	return filepath.Dir(exe)
}

// ExportReport mở Save dialog, copy report mới nhất ra chỗ user chọn.
func (a *App) ExportReport() (string, error) {
	a.mu.Lock()
	src := a.lastReport
	a.mu.Unlock()
	if src == "" {
		return "", fmt.Errorf("chưa có report — quét xong mới export được")
	}
	dst, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "Lưu báo cáo",
		DefaultFilename: filepath.Base(src),
		Filters: []runtime.FileFilter{
			{DisplayName: "Excel", Pattern: "*.xlsx"},
			{DisplayName: "CSV", Pattern: "*.csv"},
		},
	})
	if err != nil || dst == "" {
		return "", err // user cancel
	}
	in, err := os.Open(src)
	if err != nil {
		return "", err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return "", err
	}
	defer out.Close()
	if _, err := io.Copy(out, in); err != nil {
		return "", err
	}
	return dst, nil
}
