// Package main configures and runs the Wails application.
package main

import (
	"embed"
	"fluowrite/backend/services"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

// Wails uses Go's `embed` package to embed the frontend files into the binary.
// Any files in the frontend/dist folder will be embedded into the binary and
// made available to the frontend.
// See https://pkg.go.dev/embed for more information.

//go:embed all:frontend/dist
var assets embed.FS

// main configures and runs the Fluowrite desktop application window.
func main() {
	projectService := &services.ProjectService{}
	app := application.New(application.Options{
		Name:        "fluoWrite",
		Description: "Local-first novel-writing desktop app",
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
		ShouldQuit: func() bool { return services.AllowClose(projectService) },
	})
	app.RegisterService(application.NewService(projectService))

	window := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:             "main",
		Title:            "fluoWrite",
		Width:            1280,
		Height:           720,
		MinWidth:         640,
		MinHeight:        480,
		Frameless:        true,
		BackgroundColour: application.NewRGB(23, 23, 23),
		URL:              "/",
	})
	window.RegisterHook(events.Common.WindowClosing, func(event *application.WindowEvent) {
		if !services.AllowClose(projectService) {
			event.Cancel()
		}
	})

	err := app.Run()
	if err != nil {
		log.Fatal(err)
	}
}
