// Package services adapts the project backend to the desktop runtime.
package services

import (
	"context"
	"errors"
	"fluowrite/backend/internal/project"
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

var errNoProject = errors.New("no project is open")

// ProjectService binds the active writing project to the desktop window.
type ProjectService struct {
	mutex         sync.Mutex
	active        *project.Project
	closeApproved atomic.Bool
}

// ConfirmClose allows the window to close after the frontend handles pending edits.
func (service *ProjectService) ConfirmClose() {
	service.closeApproved.Store(true)
}

// AllowClose asks the frontend to handle a native close request before closing.
func AllowClose(service *ProjectService) bool {
	if service.closeApproved.Load() {
		return true
	}
	application.Get().Event.Emit("project:close-requested")

	return false
}

// OpenProject prompts for a project folder. Cancellation returns no manifest.
func (service *ProjectService) OpenProject(ctx context.Context, title string) (*project.Manifest, error) {
	folder, err := promptProjectFolder(title)
	if err != nil || folder == "" {
		return nil, err
	}
	opened, err := project.Open(ctx, folder)
	if err != nil {
		return nil, fmt.Errorf("open selected project: %w", err)
	}

	return service.activate(opened)
}

// GetProjectsDirectory returns the default library path, with its trailing separator for previews.
func (*ProjectService) GetProjectsDirectory() (string, error) {
	directory, err := project.DefaultDirectory()
	if err != nil {
		return "", fmt.Errorf("locate projects directory: %w", err)
	}

	return directory + string(os.PathSeparator), nil
}

// NewProject creates a new story inside the default library.
func (service *ProjectService) NewProject(ctx context.Context, title string) (*project.Manifest, error) {
	directory, err := project.DefaultDirectory()
	if err != nil {
		return nil, fmt.Errorf("locate projects directory: %w", err)
	}
	created, err := project.CreateInLibrary(ctx, directory, title, time.Now())
	if err != nil {
		return nil, fmt.Errorf("create project: %w", err)
	}

	return service.activate(created)
}

// ServiceShutdown closes the active project when Wails shuts down.
func (service *ProjectService) ServiceShutdown() error {
	service.mutex.Lock()
	defer service.mutex.Unlock()

	if service.active == nil {
		return nil
	}
	err := service.active.Close()
	service.active = nil
	if err != nil {
		return fmt.Errorf("release active project: %w", err)
	}

	return nil
}

// ReadChapter returns the text of a listed chapter in the active project.
func (service *ProjectService) ReadChapter(ctx context.Context, path string) (string, error) {
	service.mutex.Lock()
	defer service.mutex.Unlock()

	if service.active == nil {
		return "", errNoProject
	}
	text, err := service.active.ReadMarkdown(ctx, path)
	if err != nil {
		return "", fmt.Errorf("read chapter: %w", err)
	}

	return text, nil
}

// SaveProject persists the requested changes to the active project.
func (service *ProjectService) SaveProject(ctx context.Context, changes project.SaveChanges) (project.Manifest, error) {
	service.mutex.Lock()
	defer service.mutex.Unlock()

	if service.active == nil {
		return project.Manifest{}, errNoProject
	}
	manifest, err := service.active.Save(ctx, changes, time.Now())
	if err != nil {
		return project.Manifest{}, fmt.Errorf("save project: %w", err)
	}

	return manifest, nil
}

func (service *ProjectService) activate(opened *project.Project) (*project.Manifest, error) {
	service.mutex.Lock()
	defer service.mutex.Unlock()

	if service.active != nil {
		err := service.active.Close()
		if err != nil {
			return nil, fmt.Errorf("replace active project: %w", errors.Join(err, opened.Close()))
		}
	}
	service.active = opened
	manifest := opened.Manifest()

	return &manifest, nil
}

func promptProjectFolder(title string) (string, error) {
	app := application.Get()
	dialog := app.Dialog.OpenFile().SetTitle(title).CanChooseFiles(false).CanChooseDirectories(true)
	if window, exists := app.Window.GetByName("main"); exists {
		dialog.AttachToWindow(window)
	}
	folder, err := dialog.PromptForSingleSelection()
	// Wails' Windows picker returns an internal cancellation sentinel.
	if err != nil && err.Error() == "cancelled by user" {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("select project folder: %w", err)
	}

	return folder, nil
}
