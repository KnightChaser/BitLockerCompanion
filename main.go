package main

import (
	"embed"
	"log"

	"github.com/KnightChaser/BitLockerCompanion/internal/app"
	"github.com/KnightChaser/BitLockerCompanion/internal/volume"
	"github.com/KnightChaser/BitLockerCompanion/internal/wmi"
	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	adapter := wmi.NewAdapter()
	defer func() {
		_ = adapter.Close()
	}()

	volSvc := volume.NewService(adapter)
	appSvc := app.NewAppService(volSvc)

	wailsApp := application.New(application.Options{
		Name:        "BitLocker Companion",
		Description: "Offline-only BitLocker volume management utility",
		Services: []application.Service{
			application.NewService(appSvc),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
	})

	wailsApp.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:     "BitLocker Companion",
		Width:     760,
		Height:    560,
		MinWidth:  500,
		MinHeight: 420,
	})

	if err := wailsApp.Run(); err != nil {
		log.Fatal(err)
	}
}
