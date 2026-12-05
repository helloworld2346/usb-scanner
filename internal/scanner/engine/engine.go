package engine

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"

	"usb-secret-scanner/internal/platform/config"
	"usb-secret-scanner/internal/platform/fsutil"
	"usb-secret-scanner/internal/scanner/cases"
	"usb-secret-scanner/internal/scanner/deep"
	"usb-secret-scanner/internal/scanner/extract/ole2"
	"usb-secret-scanner/internal/scanner/extract/ooxml"
	"usb-secret-scanner/internal/scanner/extract/pdf"
	"usb-secret-scanner/internal/scanner/rules"
)

// Finding 1 file có marker.
type Finding struct {
	Path            string   `json:"path"`
	Case            string   `json:"case"`
	MarkerType      string   `json:"marker_type"`
	Score           int      `json:"score"`
	MatchedRules    string   `json:"matched_rules"`
	MatchedPatterns []string `json:"matched_patterns,omitempty"`
	Snippets        []string `json:"snippets,omitempty"`
	SHA256          string   `json:"sha256"`
	Size            int64    `json:"size"`
	ModTime         int64    `json:"mod_time"` // unix
}

// ScanError lỗi per-file (log path + error code, không log nội dung).
type ScanError struct {
	Path string `json:"path"`
	Code string `json:"code"`
}

// Progress trạng thái scan đẩy lên UI.
type Progress struct {
	Total      int  `json:"total"`
	Scanned    int  `json:"scanned"` // chỉ đếm phase 1
	DeepQueue  int  `json:"deep_queue"`
	DeepTotal  int  `json:"deep_total"`
	Findings   int  `json:"findings"`
	Collecting bool `json:"collecting"` // đang walk — total chưa chốt
	Done       bool `json:"done"`
}

type Engine struct {
	cfg      *config.Config
	lib      *rules.Library
	minScore int
	deepOK   bool // deep tools có sẵn — check 1 lần lúc New

	sem      chan struct{} // worker pool phase 1
	findings []Finding
	errs     []ScanError
	files    []fsutil.FileInfo // file đã walk được (cho checkpoint)
	mu       sync.Mutex

	scanned   atomic.Int64
	deepQ     atomic.Int64
	deepTotal atomic.Int64
	total     atomic.Int64 // tăng dần trong lúc walk (streaming)
	walkDone  atomic.Bool
}

func New(cfg *config.Config, lib *rules.Library) *Engine {
	workers := cfg.Scan.Workers
	if workers <= 0 {
		workers = 8
	}
	return &Engine{
		cfg:      cfg,
		lib:      lib,
		minScore: cfg.MinScore(),
		sem:      make(chan struct{}, workers),
		deepOK:   deep.Available(),
	}
}

// Scan streaming: walk + scan trong 1 pass — file tìm thấy được đưa thẳng
// vào worker pool, không chờ đếm xong. total tăng dần trong lúc walk.
// Trả channel deep jobs — caller đọc hết bằng DeepWorker.
func (e *Engine) Scan(ctx context.Context, roots []string, seen map[string]int64) <-chan fsutil.FileInfo {
	deepJobs := make(chan fsutil.FileInfo, 64)
	opt := fsutil.WalkOptions{
		Extensions:    e.cfg.Scan.Extensions,
		IncludeHidden: e.cfg.Scan.IncludeHidden,
		IncludeTemp:   e.cfg.Scan.IncludeTemp,
		SkipPaths:     e.cfg.Scan.SkipPaths,
		MaxFileSize:   e.cfg.Scan.MaxFileSizeMB << 20,
		Seen:          seen,
	}
	go func() {
		defer close(deepJobs)        // chạy sau — đăng ký trước
		defer e.walkDone.Store(true) // chạy trước — defer LIFO
		var wg sync.WaitGroup
		err := fsutil.WalkStream(ctx, roots, opt,
			func(fi fsutil.FileInfo) {
				e.total.Add(1)
				e.mu.Lock()
				e.files = append(e.files, fi)
				e.mu.Unlock()
				select {
				case <-ctx.Done():
					return
				case e.sem <- struct{}{}:
				}
				wg.Add(1)
				go func(f fsutil.FileInfo) {
					defer wg.Done()
					defer func() { <-e.sem }()
					e.scanOne(ctx, f, deepJobs)
				}(fi)
			},
			func(path, code string) {
				e.addErr(path, code)
			})
		if err != nil {
			e.addErr("", "WALK_FAILED")
		}
		wg.Wait()
	}()
	return deepJobs
}

func (e *Engine) scanOne(ctx context.Context, fi fsutil.FileInfo, jobs chan<- fsutil.FileInfo) {
	defer func() {
		e.scanned.Add(1)
		if r := recover(); r != nil {
			e.addErr(fi.Path, "EXTRACT_FAILED")
		}
	}()
	select {
	case <-ctx.Done():
		return
	default:
	}

	// PDF: check /Encrypt trước
	if fi.Ext == "pdf" && pdf.IsEncrypted(fi.Path) {
		e.addErr(fi.Path, "PDF_ENCRYPTED")
		e.addFinding(Finding{Path: fi.Path, Case: "NGHI_NGO", MarkerType: "text"})
		return
	}

	text, err := e.extract(fi)
	if err != nil {
		code := "EXTRACT_FAILED"
		if fsutil.IsLocked(err) {
			code = "FILE_LOCKED"
		}
		e.addErr(fi.Path, code)
		return
	}
	if len(strings.TrimSpace(text)) < e.cfg.Deep.MinTextLen {
		if e.deepOK {
			switch fi.Ext {
			case "pdf", "png", "jpg", "jpeg", "tif", "tiff", "bmp", "gif":
				e.enqueueDeep(ctx, fi, jobs)
			case "docx", "xlsx", "pptx":
				e.enqueueOfficeMedia(ctx, fi, jobs)
			}
		}
		return
	}

	res := e.lib.Match(text, rules.SrcText, e.minScore, e.cfg.Scan.HeaderBoost)
	if res.Score > 0 && res.Score >= e.minScore && len(res.MatchedIDs) > 0 {
		e.addFinding(Finding{
			Path:            fi.Path,
			Case:            res.MaxCase.String(),
			MarkerType:      res.MarkerType,
			Score:           res.Score,
			MatchedRules:    joinIDs(res.MatchedIDs),
			MatchedPatterns: res.MatchedPatterns,
			Snippets:        res.Snippets,
			Size:            fi.Size,
			ModTime:         fi.ModTime,
		})
	}
}

func (e *Engine) extract(fi fsutil.FileInfo) (string, error) {
	switch fi.Ext {
	case "docx", "xlsx", "pptx":
		return ooxml.Extract(fi.Path)
	case "doc", "xls", "ppt":
		return ole2.Extract(fi.Path, e.cfg.Deep.MinTextLen)
	case "pdf":
		return pdf.Extract(fi.Path, e.cfg.Scan.ScanScope)
	default: // image + loại khác: không có text -> deep queue
		return "", nil
	}
}

func (e *Engine) enqueueDeep(ctx context.Context, fi fsutil.FileInfo, jobs chan<- fsutil.FileInfo) {
	e.deepQ.Add(1)
	e.deepTotal.Add(1)
	select {
	case jobs <- fi:
	case <-ctx.Done():
		e.deepQ.Add(-1)
		e.deepTotal.Add(-1)
	}
}

// enqueueOfficeMedia extracts embedded images and sends each image to OCR.
func (e *Engine) enqueueOfficeMedia(ctx context.Context, fi fsutil.FileInfo, jobs chan<- fsutil.FileInfo) {
	outDir := config.OutputDir(e.cfg.ExeDir, e.cfg.Report.OutputDir)
	sum := sha256.Sum256([]byte(fi.Path))
	tmp := filepath.Join(outDir, "tmp", "media", hex.EncodeToString(sum[:])[:12])
	imgs, err := ooxml.ExtractMedia(fi.Path, tmp)
	if err != nil || len(imgs) == 0 {
		return
	}
	for _, p := range imgs {
		st, err := os.Stat(p)
		if err != nil {
			continue
		}
		ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(p), "."))
		e.enqueueDeep(ctx, fsutil.FileInfo{
			Path:    p,
			Ext:     ext,
			Size:    st.Size(),
			ModTime: st.ModTime().Unix(),
		}, jobs)
	}
}

// DeepWorker chạy deep queue: gọi với channel trả về từ Scan().
// Luôn spawn (kể cả khi deep unavailable) để drain channel — khi deepOK=false
// scanOne không enqueue nên channel rỗng, return ngay.
func (e *Engine) DeepWorker(ctx context.Context, jobs <-chan fsutil.FileInfo, workers int) {
	if workers <= 0 {
		workers = 2
	}
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for fi := range jobs {
				e.deepScan(ctx, fi)
				e.deepQ.Add(-1)
			}
		}()
	}
	wg.Wait()
}

func (e *Engine) deepScan(ctx context.Context, fi fsutil.FileInfo) {
	switch fi.Ext {
	case "pdf", "png", "jpg", "jpeg", "tif", "tiff", "bmp", "gif":
	default:
		return
	}
	outDir := config.OutputDir(e.cfg.ExeDir, e.cfg.Report.OutputDir)
	opt := deep.Options{
		TimeoutSec:  e.cfg.Deep.TimeoutSec,
		MaxPages:    e.cfg.Deep.MaxPages,
		MaxRenderMP: e.cfg.Deep.MaxRenderMP,
		ScanScope:   e.cfg.Scan.ScanScope,
		TempDir:     filepath.Join(outDir, "tmp"),
	}
	var texts []deep.OCRText
	var err error
	if fi.Ext == "pdf" {
		texts, err = deep.ScanPDF(ctx, fi.Path, opt)
	} else {
		texts, err = deep.ScanImage(ctx, fi.Path, opt)
	}
	if err != nil {
		slog.Error("deep scan failed", "path", fi.Path, "error", err)
		code := "OCR_FAILED"
		if strings.Contains(err.Error(), "OCR_UNAVAILABLE") {
			code = "OCR_UNAVAILABLE"
		}
		e.addErr(fi.Path, code)
	}
	// mọi text OCR qua rule engine y hệt nhánh text (spec §3)
	for _, t := range texts {
		src := rules.SrcBody
		switch t.Source {
		case "strip":
			src = rules.SrcStrip
		case "region":
			src = rules.SrcRegion
		}
		res := e.lib.Match(t.Text, src, e.minScore, e.cfg.Scan.HeaderBoost)
		if res.Score > 0 && res.Score >= e.minScore && len(res.MatchedIDs) > 0 {
			e.addFinding(Finding{
				Path:            fi.Path,
				Case:            res.MaxCase.String(),
				MarkerType:      res.MarkerType,
				Score:           res.Score,
				MatchedRules:    joinIDs(res.MatchedIDs),
				MatchedPatterns: res.MatchedPatterns,
				Snippets:        res.Snippets,
				Size:            fi.Size,
				ModTime:         fi.ModTime,
			})
			return // 1 finding per file đủ
		}
	}
}

// AddDeepFinding ghi finding từ deep queue (marker_type từ rule engine).
func (e *Engine) AddDeepFinding(f Finding) {
	e.addFinding(f)
}

func (e *Engine) addFinding(f Finding) {
	if f.SHA256 == "" {
		f.SHA256 = hashFile(f.Path)
	}
	e.mu.Lock()
	e.findings = append(e.findings, f)
	e.mu.Unlock()
}

func (e *Engine) addErr(path, code string) {
	e.mu.Lock()
	e.errs = append(e.errs, ScanError{Path: path, Code: code})
	e.mu.Unlock()
}

func (e *Engine) Progress() Progress {
	e.mu.Lock()
	n := len(e.findings)
	e.mu.Unlock()
	scanned := int(e.scanned.Load())
	deepQueue := int(e.deepQ.Load())
	total := int(e.total.Load())
	walking := !e.walkDone.Load()
	return Progress{
		Total:      total,
		Scanned:    scanned,
		DeepQueue:  deepQueue,
		DeepTotal:  int(e.deepTotal.Load()),
		Findings:   n,
		Collecting: walking,
		Done:       !walking && scanned >= total && deepQueue == 0,
	}
}

func (e *Engine) Results() ([]Finding, []ScanError) {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]Finding(nil), e.findings...), append([]ScanError(nil), e.errs...)
}

// ScannedFiles trả danh sách file đã walk được trong lần quét này —
// dùng để ghi checkpoint (path -> mtime).
func (e *Engine) ScannedFiles() []fsutil.FileInfo {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]fsutil.FileInfo(nil), e.files...)
}

func joinIDs(ids []string) string {
	return strings.Join(ids, ",")
}

func hashFile(path string) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return ""
	}
	return hex.EncodeToString(h.Sum(nil))
}

// Verdict audit mode: VI_PHAM nếu có finding case thật, NGHI_NGO nếu chỉ có
// nghi ngờ (encrypt), SACH nếu sạch.
func Verdict(findings []Finding) string {
	suspect := false
	for _, f := range findings {
		if f.Case == "NGHI_NGO" {
			suspect = true
			continue
		}
		if _, ok := cases.Parse(f.Case); ok {
			return "VI_PHAM"
		}
	}
	if suspect {
		return "NGHI_NGO"
	}
	return "SACH"
}
