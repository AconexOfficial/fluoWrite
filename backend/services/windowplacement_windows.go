//go:build windows

package services

import (
	"fluowrite/backend/internal/windowstate"
	"fmt"
	"log"
	"sync"
	"time"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/w32"
	syswindows "golang.org/x/sys/windows"
)

const (
	placementSettleDelay = 250 * time.Millisecond
	guiInMoveSize        = 0x00000002 // GUITHREADINFO.Flags while a move/size loop is active.
)

// SetupMainWindow creates the main window from the native ApplicationStarted
// event. Wails sets running before emitting that event, so NewWithOptions runs
// the native window synchronously; after it returns the HWND and screen data
// are ready. The window is created hidden, its close guard is installed, the
// fitted placement is applied, and only then is it shown.
func SetupMainWindow(
	app *application.App,
	projectService *ProjectService,
	options application.WebviewWindowOptions,
	minimumWidth, minimumHeight int,
) {
	var once sync.Once
	app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
		once.Do(func() {
			createTrackedMainWindow(app, projectService, options, minimumWidth, minimumHeight)
		})
	})
}

func createTrackedMainWindow(
	app *application.App,
	projectService *ProjectService,
	options application.WebviewWindowOptions,
	minimumWidth, minimumHeight int,
) {
	options.Hidden = true
	window := app.Window.NewWithOptions(options)
	registerMainWindowCloseGuard(window, projectService)

	store, saved := loadWindowPlacement()
	writer := newLatestWriter(func(placement windowstate.Placement) error {
		return saveWindowPlacement(store, placement)
	})
	if saved != nil {
		// Seed only the placement actually read from disk. No default or
		// synthesized startup state is recorded as persisted.
		writer.seed(*saved)
	}

	minimum := windowstate.MinimumSize{Width: minimumWidth, Height: minimumHeight}
	plan := planStartup(saved, windowDisplays(app), minimum)
	if plan.Apply {
		window.SetPhysicalBounds(toWailsRect(plan.Placement.NormalBounds))
		if plan.Placement.Maximized {
			window.Maximise()
		}
	}
	window.Show()

	snapshot := captureWindowSnapshot(window)
	tracker := windowstate.NewTracker(
		func() windowstate.Snapshot { return captureWindowSnapshot(window) },
		writer.enqueue,
	)
	tracker.Start(startupPlacement(plan.Placement, snapshot))
	registerPlacementEvents(window, newSettleObserver(placementSettleDelay, tracker.Observe))
}

func saveWindowPlacement(store *windowstate.Store, placement windowstate.Placement) error {
	if store == nil {
		return nil
	}
	err := store.Save(placement)
	if err != nil {
		return fmt.Errorf("save window placement: %w", err)
	}

	return nil
}

func loadWindowPlacement() (*windowstate.Store, *windowstate.Placement) {
	path, err := windowstate.DefaultPath()
	if err != nil {
		log.Printf("load window placement: %v", err)

		return nil, nil
	}
	store := windowstate.NewStore(path)
	placement, ok, err := store.Load()
	if err != nil {
		log.Printf("load window placement: %v", err)

		return store, nil
	}
	if !ok {
		return store, nil
	}

	return store, &placement
}

func windowDisplays(app *application.App) []windowstate.Display {
	screens := app.Screen.GetAll()
	displays := make([]windowstate.Display, 0, len(screens))
	for _, screen := range screens {
		displays = append(displays, windowstate.Display{
			Bounds:      toWindowstateRect(screen.PhysicalBounds),
			WorkArea:    toWindowstateRect(screen.PhysicalWorkArea),
			ScaleFactor: float64(screen.ScaleFactor),
			Primary:     screen.IsPrimary,
		})
	}

	return displays
}

func registerPlacementEvents(window *application.WebviewWindow, observe *settleObserver) {
	// Wails dispatches hooks from its window-event goroutines, so synchronous
	// UI dispatch from the sampler cannot deadlock against the hook that
	// initiated it. Drag gating is decided from native state inside every
	// sample, so event ordering and timer races cannot admit intermediate
	// geometry.
	settleEnd := func(*application.WindowEvent) {
		observe.now()
		// Capture once more after the modal loop flag has certainly cleared. If
		// the immediate sample was accepted, the writer deduplicates the repeat.
		observe.request()
	}
	window.RegisterHook(events.Windows.WindowEndMove, settleEnd)
	window.RegisterHook(events.Windows.WindowEndResize, settleEnd)
	window.RegisterHook(events.Windows.WindowDidMove, func(*application.WindowEvent) { observe.request() })
	window.RegisterHook(events.Windows.WindowDidResize, func(*application.WindowEvent) { observe.request() })
	window.RegisterHook(events.Windows.WindowRestore, func(*application.WindowEvent) { observe.request() })
	window.RegisterHook(events.Windows.WindowMaximise, func(*application.WindowEvent) { observe.now() })
	window.RegisterHook(events.Windows.WindowUnMaximise, func(*application.WindowEvent) { observe.now() })
	// Wails clears its fullscreen flag only after restoring the previous
	// placement, so the restore-time resize event can be observed while the
	// flag is still set. Resample on the native exit event to capture the
	// restored normal or maximized state once the transition is complete.
	window.RegisterHook(events.Windows.WindowUnFullscreen, func(*application.WindowEvent) { observe.now() })
}

// captureWindowSnapshot reads bounds, show state, drag state, and the native
// restored rectangle in one UI-thread dispatch so the values describe the same
// state. Wails is per-monitor DPI aware, so GetWindowRect, GetWindowPlacement,
// and monitor work areas use physical desktop pixels. WINDOWPLACEMENT's restored
// rectangle is in workspace coordinates; the current monitor's work-area offset
// converts it to screen pixels.
func captureWindowSnapshot(window *application.WebviewWindow) windowstate.Snapshot {
	var snapshot windowstate.Snapshot

	application.InvokeSync(func() {
		snapshot = sampleWindow(window)
	})

	return snapshot
}

func sampleWindow(window *application.WebviewWindow) windowstate.Snapshot {
	hwnd := w32.HWND(window.NativeWindow())
	if hwnd == 0 {
		return windowstate.Snapshot{}
	}
	rect := w32.GetWindowRect(hwnd)
	if rect == nil {
		return windowstate.Snapshot{}
	}
	bounds := rectToWindowstate(*rect)
	if bounds.Width < 1 || bounds.Height < 1 {
		return windowstate.Snapshot{}
	}
	snapshot := windowstate.Snapshot{
		Bounds:   bounds,
		Dragging: nativeMoveSize(),
		// sampleWindow already runs on the UI thread, where Wails' IsFullscreen
		// dispatch executes inline instead of posting, so reading it here is
		// safe. Wails sets the flag before entering fullscreen and clears it
		// only after restoring the previous placement on exit, so this coherent
		// bounds+flag pair never records fullscreen geometry as a placement.
		Fullscreen: window.IsFullscreen(),
	}
	placement, ok := readWindowPlacement(hwnd)
	if !ok {
		// Keep live persistence working even if placement enumeration fails;
		// the tracker falls back to its cached normal bounds while maximized.
		snapshot.Maximized = styleHas(hwnd, w32.WS_MAXIMIZE)
		snapshot.Minimized = styleHas(hwnd, w32.WS_MINIMIZE)

		return snapshot
	}
	snapshot.Maximized = isMaximized(placement.ShowCmd)
	snapshot.Minimized = isMinimized(placement.ShowCmd)
	normal := workspaceRectToScreen(
		int(placement.RcNormalPosition.Left),
		int(placement.RcNormalPosition.Top),
		int(placement.RcNormalPosition.Right),
		int(placement.RcNormalPosition.Bottom),
		monitorWorkOffset(hwnd),
	)
	if normal.Width > 0 && normal.Height > 0 {
		snapshot.NormalBounds = normal
		snapshot.HasNormalBounds = true
	}

	return snapshot
}

// nativeMoveSize reports the authoritative move/size modal state for the UI
// thread. The sample runs inside Wails' main-thread dispatch, so the current
// thread is the window's owner thread.
func nativeMoveSize() bool {
	info := syswindows.GUIThreadInfo{
		Size: uint32(unsafe.Sizeof(syswindows.GUIThreadInfo{})),
	}
	err := syswindows.GetGUIThreadInfo(syswindows.GetCurrentThreadId(), &info)

	return err == nil && info.Flags&guiInMoveSize != 0
}

func readWindowPlacement(hwnd w32.HWND) (w32.WINDOWPLACEMENT, bool) {
	placement := w32.WINDOWPLACEMENT{
		Length: uint32(unsafe.Sizeof(w32.WINDOWPLACEMENT{})),
	}

	return placement, w32.GetWindowPlacement(hwnd, &placement)
}

func isMaximized(showCmd uint32) bool {
	return showCmd == uint32(w32.SW_SHOWMAXIMIZED)
}

func isMinimized(showCmd uint32) bool {
	return showCmd == uint32(w32.SW_SHOWMINIMIZED)
}

func styleHas(hwnd w32.HWND, mask int32) bool {
	return w32.GetWindowLong(hwnd, w32.GWL_STYLE)&mask != 0
}

func rectToWindowstate(rect w32.RECT) windowstate.Rect {
	return windowstate.Rect{
		X:      int(rect.Left),
		Y:      int(rect.Top),
		Width:  int(rect.Right - rect.Left),
		Height: int(rect.Bottom - rect.Top),
	}
}

// monitorWorkOffset returns the current monitor's work-area origin relative to
// its screen origin. MonitorFromWindow uses the monitor the window is on, which
// is the monitor WINDOWPLACEMENT's workspace coordinates are relative to.
func monitorWorkOffset(hwnd w32.HWND) windowstate.Rect {
	monitor := w32.MonitorFromWindow(hwnd, w32.MONITOR_DEFAULTTONEAREST)
	info := w32.MONITORINFO{CbSize: uint32(unsafe.Sizeof(w32.MONITORINFO{}))}
	if !w32.GetMonitorInfo(monitor, &info) {
		return windowstate.Rect{}
	}

	return windowstate.Rect{
		X: int(info.RcWork.Left - info.RcMonitor.Left),
		Y: int(info.RcWork.Top - info.RcMonitor.Top),
	}
}

func toWailsRect(rect windowstate.Rect) application.Rect {
	return application.Rect{X: rect.X, Y: rect.Y, Width: rect.Width, Height: rect.Height}
}

func toWindowstateRect(rect application.Rect) windowstate.Rect {
	return windowstate.Rect{X: rect.X, Y: rect.Y, Width: rect.Width, Height: rect.Height}
}
