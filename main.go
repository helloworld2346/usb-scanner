package main

import (
	"embed"
	"os"
	"path/filepath"

	"usb-secret-scanner/internal/platform/config"
	"usb-secret-scanner/internal/platform/logger"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	exe, _ := os.Executable()
	exeDir := filepath.Dir(exe)
	logFile, err := logger.Init(config.OutputDir(exeDir, ""))
	if err == nil {
		defer logFile.Close()
	}

	app := NewApp()

	err = wails.Run(&options.App{
		Title:         "Quét Dấu Mật Tài Liệu",
		Width:         1100,
		Height:        720,
		MinWidth:      1100,
		MaxWidth:      1100,
		MinHeight:     720,
		MaxHeight:     720,
		DisableResize: true,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		OnStartup: app.startup,
		Bind: []interface{}{
			app,
		},
	})
	if err != nil {
		println("Error:", err.Error())
	}
}
