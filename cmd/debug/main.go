package main

import (
	"fmt"
	"os"
	"path/filepath"

	"usb-secret-scanner/internal/history"
	"usb-secret-scanner/internal/platform/config"
	"usb-secret-scanner/internal/platform/drive"
	"usb-secret-scanner/internal/platform/fsutil"
	"usb-secret-scanner/internal/scanner/rules"
)

func main() {
	// ---- 1. Drive enumeration ----
	fmt.Println("=== DRIVES ===")
	for _, d := range drive.List() {
		fmt.Printf("  %q label=%q\n", d.Path, d.Label)
	}

	// ---- 2. Config ----
	fmt.Println("\n=== CONFIG ===")
	cfg, err := config.Load("configs/config.yaml")
	if err != nil {
		fmt.Println("  config load err:", err)
		return
	}
	fmt.Printf("  extensions=%v scope=%s minScore=%d rulesDir=%s exeDir=%s\n",
		cfg.Scan.Extensions, cfg.Scan.ScanScope, cfg.MinScore(), cfg.Rules.Dir, cfg.ExeDir)

	// ---- 3. Rules — đọc trực tiếp rules/ trong repo ----
	fmt.Println("\n=== RULES ===")
	lib, err := rules.Load("rules", nil, cfg.Rules.Case)
	if err != nil {
		fmt.Println("  rules load err:", err)
		return
	}
	res := lib.Match("TÀI LIỆU MẬT - TUYỆT MẬT - TỐI MẬT", rules.SrcText, 0, 0)
	fmt.Printf("  match test: score=%d matched=%v\n", res.Score, res.MatchedIDs)

	entries, _ := os.ReadDir("rules")
	fmt.Printf("  files trong ./rules: %d\n", len(entries))

	// ---- 4. Walk ----
	target := filepath.Join(os.Getenv("HOME"), "Downloads")
	if len(os.Args) > 1 {
		target = os.Args[1]
	}
	fmt.Printf("\n=== WALK %s ===\n", target)

	opt := fsutil.WalkOptions{
		Extensions:    cfg.Scan.Extensions,
		IncludeHidden: cfg.Scan.IncludeHidden,
		IncludeTemp:   cfg.Scan.IncludeTemp,
		SkipPaths:     cfg.Scan.SkipPaths,
		MaxFileSize:   cfg.Scan.MaxFileSizeMB << 20,
	}
	errCount := 0
	files, err := fsutil.Walk([]string{target}, opt, func(path, code string) {
		errCount++
		if errCount <= 10 {
			fmt.Printf("  ERR %s: %s\n", code, path)
		}
	})
	fmt.Printf("  walk err=%v files=%d errs=%d\n", err, len(files), errCount)
	for i, fi := range files {
		if i >= 10 {
			break
		}
		fmt.Printf("  FILE %s (%d bytes)\n", fi.Path, fi.Size)
	}

	// ---- 5. Walk CÓ checkpoint ----
	cpPath := filepath.Join(config.OutputDir(cfg.ExeDir, cfg.Report.OutputDir), "checkpoint.json")
	cp := history.Load(cpPath)
	fmt.Printf("\n=== CHECKPOINT %s ===\n", cpPath)
	fmt.Printf("  entries=%d\n", len(cp.Files))
	opt.Seen = cp.Files
	files2, _ := fsutil.Walk([]string{target}, opt, nil)
	fmt.Printf("  files sau checkpoint filter=%d (bị skip %d)\n", len(files2), len(files)-len(files2))
}
