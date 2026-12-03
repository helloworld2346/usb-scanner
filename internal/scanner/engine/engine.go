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
	Total     int  `json:"total"`
	Scanned   int  `json:"scanned"` // chỉ đếm phase 1
	DeepQueue int  `json:"deep_queue"`
	DeepTotal int  `json:"deep_total"`
	Findings  int  `json:"findings"`
	Done      bool `json:"done"`
}

type Engine struct {
	cfg      *config.Config
	lib      *rules.Library
	minScore int

	sem       chan struct{} // worker pool phase 1
	findings  []Finding
	errs      []ScanError
	mu        sync.Mutex
	scanned   atomic.Int64
	deepQ     atomic.Int64
	deepTotal atomic.Int64
	total     int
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
	}
}

// Collect phase walk: trả danh sách file + total cho progress.
func (e *Engine) Collect(roots []string, seen map[string]int64) ([]fsutil.FileInfo, error) {
	opt := fsutil.WalkOptions{
		Extensions:    e.cfg.Scan.Extensions,
		IncludeHidden: e.cfg.Scan.IncludeHidden,
		IncludeTemp:   e.cfg.Scan.IncludeTemp,
		SkipPaths:     e.cfg.Scan.SkipPaths,
		MaxFileSize:   e.cfg.Scan.MaxFileSizeMB << 20,
		Seen:          seen,
	}
	files, err := fsutil.Walk(roots, opt, func(path, code string) {
		e.addErr(path, code)
	})
	e.total = len(files)
	return files, err
}

// Run chạy phase 1 worker pool. Trả channel deep jobs — caller đọc hết
// channel này bằng DeepWorker (channel đóng khi phase 1 xong).
func (e *Engine) Run(ctx context.Context, files []fsutil.FileInfo) <-chan fsutil.FileInfo {
	deepJobs := make(chan fsutil.FileInfo, 64)
	go func() {
		defer close(deepJobs)
		var wg sync.WaitGroup
		for _, fi := range files {
			select {
			case <-ctx.Done():
				wg.Wait()
				return
			case e.sem <- struct{}{}:
			}
			wg.Add(1)
			go func(f fsutil.FileInfo) {
				defer wg.Done()
				defer func() { <-e.sem }()
				e.scanOne(ctx, f, deepJobs)
			}(fi)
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
		// chỉ deep scan pdf + ảnh — office ít text không có gì để OCR
		switch fi.Ext {
		case "pdf", "png", "jpg", "jpeg", "tif", "tiff", "bmp", "gif":
			e.deepQ.Add(1)
			e.deepTotal.Add(1)
			select {
			case jobs <- fi:
			case <-ctx.Done():
				e.deepQ.Add(-1)
				e.deepTotal.Add(-1)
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

// DeepWorker chạy deep queue: gọi với channel trả về từ Run().
// workers riêng ít hơn (mặc định 2), chỉ chạy khi deep.Available().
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
	return Progress{
		Total:     e.total,
		Scanned:   scanned,
		DeepQueue: deepQueue,
		DeepTotal: int(e.deepTotal.Load()),
		Findings:  n,
		Done:      scanned >= e.total && deepQueue == 0,
	}
}

func (e *Engine) Results() ([]Finding, []ScanError) {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]Finding(nil), e.findings...), append([]ScanError(nil), e.errs...)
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
