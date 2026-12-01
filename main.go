// Package main configures and runs the Wails application.
package main

import (
	"embed"
	"fluowrite/backend/services"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// Wails uses Go's `embed` package to embed the frontend files into the binary.
// Any files in the frontend/dist folder will be embedded into the binary and
// made available to the frontend.
// See https://pkg.go.dev/embed for more information.

//go:embed all:frontend/dist
var assets embed.FS

const (
	mainWindowWidth     = 1280
	mainWindowHeight    = 720
	mainWindowMinWidth  = 640
	mainWindowMinHeight = 480
)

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

	options := application.WebviewWindowOptions{
		Name:             "main",
		Title:            "fluoWrite",
		Width:            mainWindowWidth,
		Height:           mainWindowHeight,
		MinWidth:         mainWindowMinWidth,
		MinHeight:        mainWindowMinHeight,
		Frameless:        true,
		BackgroundColour: application.NewRGB(23, 23, 23),
		URL:              "/",
		// Disable the default WebView2 context menu in production builds; Wails still
		// preserves the debug-mode menu ("Inspect") when running in dev mode.
		DefaultContextMenuDisabled: true,
	}
	services.SetupMainWindow(app, projectService, options, mainWindowMinWidth, mainWindowMinHeight)

	err := app.Run()
	if err != nil {
		log.Fatal(err)
	}
}
