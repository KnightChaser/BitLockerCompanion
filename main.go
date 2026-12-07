package main

import (
	"context"
	"embed"
	"encoding/json"
	"log"
	"os"
	"sync/atomic"
	"time"

	"github.com/KnightChaser/BitLockerCompanion/internal/app"
	"github.com/KnightChaser/BitLockerCompanion/internal/diagnostics"
	"github.com/KnightChaser/BitLockerCompanion/internal/lifecycle"
	"github.com/KnightChaser/BitLockerCompanion/internal/notify"
	"github.com/KnightChaser/BitLockerCompanion/internal/tray"
	"github.com/KnightChaser/BitLockerCompanion/internal/volume"
	"github.com/KnightChaser/BitLockerCompanion/internal/wmi"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	// Restricted headless diagnostic worker mode (invoked by IsolatedNativeProvider).
	if len(os.Args) == 4 && os.Args[1] == "--diag-scan" {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		report := diagnostics.ScanVolumeNative(ctx, os.Args[2], os.Args[3])
		_ = json.NewEncoder(os.Stdout).Encode(report)
		os.Exit(0)
	}
	releaseMutex, alreadyRunning, err := lifecycle.AcquireSingleInstance(`Local\BitLockerCompanion_SingleInstance`)
	if err == nil {
		if alreadyRunning {
			return
		}
		defer releaseMutex()
	}

	adapter := wmi.NewAdapter()
	defer func() {
		_ = adapter.Close()
	}()

	volSvc := volume.NewService(adapter)
	volSvc.SetProcessFinder(wmi.WindowsProcessFinder{})
	appSvc := app.NewAppServiceWithDiagnostics(
		volSvc,
		diagnostics.IsolatedNativeProvider{Fallback: diagnostics.BaselineProvider{}},
		notify.NewService(notify.WindowsTrayNotifier{}),
	)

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

	mainWin := wailsApp.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:                      "BitLocker Companion",
		Width:                      760,
		Height:                     560,
		MinWidth:                   500,
		MinHeight:                  420,
		DevToolsEnabled:            false,
		DefaultContextMenuDisabled: true,
		EnableFileDrop:             false,
		AllowSimpleEventEmit:       false,
	})

	var quitting atomic.Bool
	var visible atomic.Bool
	visible.Store(true)

	trayMgr := tray.NewManager(
		wailsApp,
		mainWin,
		volSvc,
		func() { visible.Store(true) },
		func() {
			quitting.Store(true)
			wailsApp.Quit()
		},
	)

	mainWin.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		if !quitting.Load() && trayMgr.Available() {
			visible.Store(false)
			mainWin.Hide()
			e.Cancel()
		}
	})

	stopPoll := make(chan struct{})
	defer close(stopPoll)
	go func() {
		for {
			interval := 15 * time.Second
			if visible.Load() {
				interval = 5 * time.Second
			}
			select {
			case <-stopPoll:
				return
			case <-time.After(interval):
				ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
				vols, err := volSvc.ListVolumes(ctx)
				cancel()
				if err == nil {
					trayMgr.Update(vols)
				}
			}
		}
	}()

	if err := wailsApp.Run(); err != nil {
		log.Fatal(err)
	}
}
