package main

import (
	"context"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"usb-secret-scanner/internal/platform/config"
	"usb-secret-scanner/internal/platform/drive"
	"usb-secret-scanner/internal/scanner/deep"
	"usb-secret-scanner/internal/scanner/engine"
	"usb-secret-scanner/internal/scanner/rules"
)

type App struct {
	ctx    context.Context
	cfg    *config.Config
	cancel context.CancelFunc
	mu     sync.Mutex
	engine *engine.Engine
}

func NewApp() *App { return &App{} }

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	cfg, err := config.Load("configs/config.yaml")
	if err == nil {
		a.cfg = cfg
	}
	data, _ := rulesFS.ReadFile("rules/default.json")
	rulesEmbed["default.json"] = data
}

// GetConfig trả config cho tab Settings.
func (a *App) GetConfig() *config.Config { return a.cfg }

// ListDrives enum ổ đĩa/thư mục root.
func (a *App) ListDrives() []string { return drive.List() }

// DeepAvailable badge trên tab Scan.
func (a *App) DeepAvailable() bool { return deep.Available() }

// StartScan bắt đầu quét roots; progress qua event "scan:progress".
func (a *App) StartScan(roots []string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.cancel != nil {
		return nil // đang chạy
	}
	lib, err := rules.Load(a.cfg.Rules.Dir, rulesEmbed, a.cfg.Rules.Case)
	if err != nil {
		return err
	}
	eng := engine.New(a.cfg, lib)
	a.engine = eng
	ctx, cancel := context.WithCancel(context.Background())
	a.cancel = cancel

	go func() {
		defer func() { a.mu.Lock(); a.cancel = nil; a.mu.Unlock() }()
		files, _ := eng.Collect(roots, nil)
		go a.emitProgress() // emit sau khi total đã set
		deepJobs := eng.Run(ctx, files)
		eng.DeepWorker(ctx, deepJobs, 2)
		runtime.EventsEmit(a.ctx, "scan:done")
	}()
	go a.emitProgress()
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

// CancelScan hủy scan — vẫn giữ partial results.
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
	return map[string]any{
		"findings": f,
		"errors":   errs,
		"verdict":  engine.Verdict(f),
	}
}
