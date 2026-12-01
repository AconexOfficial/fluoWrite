//go:build !windows

package services

import "github.com/wailsapp/wails/v3/pkg/application"

// SetupMainWindow creates the main window with the existing non-Windows
// defaults and no placement tracking.
func SetupMainWindow(
	app *application.App,
	projectService *ProjectService,
	options application.WebviewWindowOptions,
	_ int,
	_ int,
) {
	window := app.Window.NewWithOptions(options)
	registerMainWindowCloseGuard(window, projectService)
}
