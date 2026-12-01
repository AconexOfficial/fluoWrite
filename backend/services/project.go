// Package services adapts the project backend to the desktop runtime.
package services

import (
	"context"
	"errors"
	"fluowrite/backend/internal/project"
	"fmt"
	"log"
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

var errNoProject = errors.New("no project is open")

// ProjectCloseResult reports the outcome of an interactive project close.
// Warning is empty when the project folder handle was released cleanly. When
// releasing the handle fails after the active project has still been cleared,
// Warning describes that failure so the frontend can leave the workspace and
// surface it without mistaking a completed close for a transport failure.
type ProjectCloseResult struct {
	Warning string `json:"warning"`
}

// ProjectNameSnapshot contains the library path and names occupied when the dialog opens.
type ProjectNameSnapshot struct {
	Directory       string   `json:"directory"`
	OccupiedNames   []string `json:"occupiedNames"`
	CaseInsensitive bool     `json:"caseInsensitive"`
}

// Wails includes exported fields on returned errors in the runtime error's cause.
type projectNameConflictError struct {
	error

	NameTaken bool `json:"nameTaken"`
}

// ProjectService binds the active writing project to the desktop window.
type ProjectService struct {
	mutex           sync.Mutex
	active          *project.Project
	closeApproved   atomic.Bool
	pasteReplay     *pasteReplayCache
	pasteUncertain  bool
	projectRevision uint64
	now             func() time.Time
	pasteBlocksFn   func(context.Context, project.BlockPaste, time.Time) (project.BlockPasteResult, error)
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

// ListProjects returns the projects available in the default library.
func (*ProjectService) ListProjects(ctx context.Context) ([]project.LibraryEntry, error) {
	directory, err := project.DefaultDirectory()
	if err != nil {
		return nil, fmt.Errorf("locate projects directory: %w", err)
	}
	entries, err := project.Discover(ctx, directory)
	if err != nil {
		return nil, fmt.Errorf("list projects: %w", err)
	}

	return entries, nil
}

// OpenProject opens one folder from the default library.
func (service *ProjectService) OpenProject(ctx context.Context, folder string) (*project.Manifest, error) {
	directory, err := project.DefaultDirectory()
	if err != nil {
		return nil, fmt.Errorf("locate projects directory: %w", err)
	}
	opened, err := project.OpenFromLibrary(ctx, directory, folder)
	if err != nil {
		return nil, fmt.Errorf("open selected project: %w", err)
	}

	return service.activate(opened)
}

// GetProjectNameSnapshot lists occupied names and returns the library path for previews.
func (*ProjectService) GetProjectNameSnapshot() (ProjectNameSnapshot, error) {
	directory, err := project.DefaultDirectory()
	if err != nil {
		return ProjectNameSnapshot{}, fmt.Errorf("locate projects directory: %w", err)
	}
	names, err := project.ListOccupiedNames(directory)
	if err != nil {
		return ProjectNameSnapshot{}, fmt.Errorf("load project names: %w", err)
	}

	return ProjectNameSnapshot{
		Directory:       directory + string(os.PathSeparator),
		OccupiedNames:   names,
		CaseInsensitive: runtime.GOOS == "windows",
	}, nil
}

// NewProject creates a new story inside the default library.
func (service *ProjectService) NewProject(ctx context.Context, title string) (*project.Manifest, error) {
	directory, err := project.DefaultDirectory()
	if err != nil {
		return nil, fmt.Errorf("locate projects directory: %w", err)
	}
	created, err := project.CreateInLibrary(ctx, directory, title, time.Now())
	if errors.Is(err, project.ErrProjectExists) {
		return nil, projectNameConflictError{error: err, NameTaken: true}
	}
	if err != nil {
		return nil, fmt.Errorf("create project: %w", err)
	}

	return service.activate(created)
}

// CloseProject closes the active project and returns the app to its no-project
// workspace. It is idempotent: closing with no active project succeeds without
// changes. A folder handle release failure is reported in the result as a
// warning because the active project has still been cleared.
func (service *ProjectService) CloseProject() (ProjectCloseResult, error) {
	return service.closeWithRelease((*project.Project).Close)
}

// ServiceShutdown closes the active project when Wails shuts down.
func (service *ProjectService) ServiceShutdown() error {
	service.mutex.Lock()
	defer service.mutex.Unlock()

	err := service.releaseActive((*project.Project).Close)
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
	err := service.checkPasteFence()
	if err != nil {
		return project.Manifest{}, err
	}
	manifest, err := service.active.Save(ctx, changes, time.Now())
	if err != nil {
		return project.Manifest{}, fmt.Errorf("save project: %w", err)
	}
	service.noteProjectMutation()

	return manifest, nil
}

// AddManuscriptBlock adds a Text or Group to the active project's outline.
func (service *ProjectService) AddManuscriptBlock(
	ctx context.Context, request project.BlockCreation,
) (project.BlockAddition, error) {
	service.mutex.Lock()
	defer service.mutex.Unlock()

	if service.active == nil {
		return project.BlockAddition{}, errNoProject
	}
	err := service.checkPasteFence()
	if err != nil {
		return project.BlockAddition{}, err
	}
	added, err := service.active.AddBlock(ctx, request, time.Now())
	if err != nil {
		return project.BlockAddition{}, fmt.Errorf("add manuscript block: %w", err)
	}
	service.noteProjectMutation()

	return added, nil
}

// RenameManuscriptBlock updates a block's display name in the active project's outline.
func (service *ProjectService) RenameManuscriptBlock(
	ctx context.Context, request project.BlockRename,
) (project.Manifest, error) {
	service.mutex.Lock()
	defer service.mutex.Unlock()

	if service.active == nil {
		return project.Manifest{}, errNoProject
	}
	err := service.checkPasteFence()
	if err != nil {
		return project.Manifest{}, err
	}
	renamed, err := service.active.RenameBlock(ctx, request, time.Now())
	if err != nil {
		return project.Manifest{}, fmt.Errorf("rename manuscript block: %w", err)
	}
	service.noteProjectMutation()

	return renamed, nil
}

// GroupManuscriptBlocks wraps the selected blocks in the active project's outline.
func (service *ProjectService) GroupManuscriptBlocks(
	ctx context.Context, request project.BlockGrouping,
) (project.BlockAddition, error) {
	service.mutex.Lock()
	defer service.mutex.Unlock()

	if service.active == nil {
		return project.BlockAddition{}, errNoProject
	}
	err := service.checkPasteFence()
	if err != nil {
		return project.BlockAddition{}, err
	}
	grouped, err := service.active.GroupBlocks(ctx, request, time.Now())
	if err != nil {
		return project.BlockAddition{}, fmt.Errorf("group manuscript blocks: %w", err)
	}
	service.noteProjectMutation()

	return grouped, nil
}

// MoveManuscriptBlock relocates a block in the active project's outline.
func (service *ProjectService) MoveManuscriptBlock(
	ctx context.Context, request project.BlockMove,
) (project.BlockAddition, error) {
	service.mutex.Lock()
	defer service.mutex.Unlock()

	if service.active == nil {
		return project.BlockAddition{}, errNoProject
	}
	err := service.checkPasteFence()
	if err != nil {
		return project.BlockAddition{}, err
	}
	moved, err := service.active.MoveBlock(ctx, request, time.Now())
	if err != nil {
		return project.BlockAddition{}, fmt.Errorf("move manuscript block: %w", err)
	}
	service.noteProjectMutation()

	return moved, nil
}

// MoveManuscriptBlocks relocates siblings together in the active project's outline.
func (service *ProjectService) MoveManuscriptBlocks(
	ctx context.Context, request project.BlockBatchMove,
) (project.BlockBatchMoveResult, error) {
	service.mutex.Lock()
	defer service.mutex.Unlock()

	if service.active == nil {
		return project.BlockBatchMoveResult{}, errNoProject
	}
	err := service.checkPasteFence()
	if err != nil {
		return project.BlockBatchMoveResult{}, err
	}
	moved, err := service.active.MoveBlocks(ctx, request, time.Now())
	if err != nil {
		return project.BlockBatchMoveResult{}, fmt.Errorf("move manuscript blocks: %w", err)
	}
	service.noteProjectMutation()

	return moved, nil
}

// DeleteManuscriptBlocks archives and removes the selected manuscript blocks.
func (service *ProjectService) DeleteManuscriptBlocks(
	ctx context.Context, request project.BlockDeletion,
) (project.BlockDeletionResult, error) {
	service.mutex.Lock()
	defer service.mutex.Unlock()

	if service.active == nil {
		return project.BlockDeletionResult{}, errNoProject
	}
	err := service.checkPasteFence()
	if err != nil {
		return project.BlockDeletionResult{}, err
	}
	deleted, err := service.active.DeleteBlocks(ctx, request, time.Now())
	if err != nil {
		return project.BlockDeletionResult{}, fmt.Errorf("delete manuscript blocks: %w", err)
	}
	service.noteProjectMutation()

	return deleted, nil
}

// closeWithRelease runs one completed interactive close with the given folder
// release function. A release failure becomes a warning rather than an error.
func (service *ProjectService) closeWithRelease(closeFolder func(*project.Project) error) (ProjectCloseResult, error) {
	service.mutex.Lock()
	defer service.mutex.Unlock()

	return closeResult(service.releaseActive(closeFolder)), nil
}

// closeResult converts a project release error into the result of an
// interactive close. The close completes at the IPC boundary; a release failure
// is reported as a warning so the frontend can leave the workspace without
// mistaking it for a transport failure.
func closeResult(releaseErr error) ProjectCloseResult {
	if releaseErr == nil {
		return ProjectCloseResult{}
	}

	return ProjectCloseResult{Warning: "release active project: " + releaseErr.Error()}
}

// releaseActive closes and clears the active project using closeFolder. A
// completed close always clears the active project, even when the folder handle
// release reports an error; that error is returned so callers can fail a
// shutdown or report an interactive close warning. The caller must hold
// service.mutex.
func (service *ProjectService) releaseActive(closeFolder func(*project.Project) error) error {
	if service.active == nil {
		service.resetPasteState()

		return nil
	}
	err := closeFolder(service.active)
	service.active = nil
	service.resetPasteState()

	return err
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
	service.resetPasteState()
	err := opened.ClearCompletedCache()
	if err != nil {
		log.Printf("clear cache for opened project: %v", err)
	}
	manifest := opened.Manifest()

	return &manifest, nil
}
