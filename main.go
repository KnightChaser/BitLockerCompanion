package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	app := application.New(application.Options{
		Name:        "BitLocker Companion",
		Description: "Offline-only BitLocker volume management utility",
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
	})

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:     "BitLocker Companion",
		Width:     760,
		Height:    560,
		MinWidth:  500,
		MinHeight: 420,
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
