package tray

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/KnightChaser/BitLockerCompanion/internal/volume"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// DriveAction represents a per-drive tray menu action for an eligible data volume.
type DriveAction struct {
	VolumeID    string
	DriveLetter string
	Action      string // "lock" or "unlock"
}

// AggregateTooltip summarizes the state of eligible non-OS data volumes.
func AggregateTooltip(vols []volume.VolumeSnapshot) string {
	var locked, unlocked, unknown int
	for _, v := range vols {
		if v.IsOSVolume || v.Eligibility != volume.EligibilityEligible {
			continue
		}
		if v.LockStatus == nil {
			unknown++
			continue
		}
		switch *v.LockStatus {
		case volume.LockStatusLocked:
			locked++
		case volume.LockStatusUnlocked:
			unlocked++
		default:
			unknown++
		}
	}
	total := locked + unlocked + unknown
	if total == 0 {
		return "BitLocker Companion — No eligible data drives"
	}
	if locked == total {
		return "BitLocker Companion — All data drives locked"
	}
	if unlocked == total {
		return "BitLocker Companion — All data drives unlocked"
	}
	if unknown == total {
		return "BitLocker Companion — Data drive status unknown"
	}
	return "BitLocker Companion — Mixed data drive states"
}

// BuildMenuItems returns per-drive Lock/Unlock actions for eligible data volumes.
func BuildMenuItems(vols []volume.VolumeSnapshot) []DriveAction {
	var items []DriveAction
	for _, v := range vols {
		if v.IsOSVolume || v.Eligibility != volume.EligibilityEligible || v.LockStatus == nil {
			continue
		}
		switch *v.LockStatus {
		case volume.LockStatusUnlocked:
			items = append(items, DriveAction{
				VolumeID:    v.VolumeID,
				DriveLetter: v.DriveLetter,
				Action:      "lock",
			})
		case volume.LockStatusLocked:
			items = append(items, DriveAction{
				VolumeID:    v.VolumeID,
				DriveLetter: v.DriveLetter,
				Action:      "unlock",
			})
		}
	}
	return items
}

// Manager coordinates the native Windows system tray icon and context menu.
type Manager struct {
	app    *application.App
	win    *application.WebviewWindow
	svc    *volume.Service
	tray   *application.SystemTray
	onShow func()
	onExit func()

	mu sync.Mutex
}

// NewManager initializes the Wails v3 system tray. If initialization fails, Available() returns false
// and the main window remains accessible.
func NewManager(
	app *application.App,
	win *application.WebviewWindow,
	svc *volume.Service,
	onShow func(),
	onExit func(),
) *Manager {
	m := &Manager{
		app:    app,
		win:    win,
		svc:    svc,
		onShow: onShow,
		onExit: onExit,
	}
	if app == nil {
		return m
	}
	st := app.SystemTray.New()
	if st == nil {
		return m
	}
	st.SetIcon(neutralShieldPNG())
	st.SetTooltip("BitLocker Companion")
	st.OnClick(func() {
		m.showWindow()
	})
	m.tray = st
	m.Update(nil)
	return m
}

// Available reports whether the system tray was initialized.
func (m *Manager) Available() bool {
	return m.tray != nil
}

// Update refreshes the tray tooltip and context menu from the latest volume snapshots.
func (m *Manager) Update(vols []volume.VolumeSnapshot) {
	if m.tray == nil || m.app == nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()

	m.tray.SetTooltip(AggregateTooltip(vols))

	menu := m.app.NewMenu()
	menu.Add("Open BitLocker Companion").OnClick(func(_ *application.Context) {
		m.showWindow()
	})

	actions := BuildMenuItems(vols)
	if len(actions) > 0 {
		menu.AddSeparator()
		for _, act := range actions {
			a := act
			if a.Action == "lock" {
				menu.Add(fmt.Sprintf("Lock %s", a.DriveLetter)).OnClick(func(_ *application.Context) {
					go m.handleLock(a.VolumeID)
				})
			} else {
				menu.Add(fmt.Sprintf("Unlock %s…", a.DriveLetter)).OnClick(func(_ *application.Context) {
					m.showWindow()
					m.app.Event.Emit("tray:unlock", a.VolumeID)
				})
			}
		}
	}

	menu.AddSeparator()
	menu.Add("Refresh").OnClick(func(_ *application.Context) {
		go m.handleRefresh()
	})
	menu.Add("Exit").OnClick(func(_ *application.Context) {
		if m.onExit != nil {
			m.onExit()
		}
	})

	m.tray.SetMenu(menu)
}

func (m *Manager) showWindow() {
	if m.win != nil {
		m.win.Show()
		m.win.Focus()
	}
	if m.onShow != nil {
		m.onShow()
	}
}

func (m *Manager) handleLock(volumeID string) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	_ = m.svc.LockVolume(ctx, volumeID)
	m.handleRefresh()
}

func (m *Manager) handleRefresh() {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if vols, err := m.svc.RefreshVolumes(ctx); err == nil {
		m.Update(vols)
	}
}
