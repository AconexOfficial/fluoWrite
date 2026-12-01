package services

import (
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

// registerMainWindowCloseGuard installs the existing close approval flow before
// the window can become interactive.
func registerMainWindowCloseGuard(window *application.WebviewWindow, projectService *ProjectService) {
	window.RegisterHook(events.Common.WindowClosing, func(event *application.WindowEvent) {
		if !AllowClose(projectService) {
			event.Cancel()
		}
	})
}
