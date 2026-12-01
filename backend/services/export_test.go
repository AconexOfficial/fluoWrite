package services

import (
	"errors"
	"fluowrite/backend/internal/project"
	"fluowrite/backend/internal/windowstate"
	"time"
)

// ActivateForTest binds opened to the service as the active project.
func ActivateForTest(service *ProjectService, opened *project.Project) (*project.Manifest, error) {
	return service.activate(opened)
}

// CloseProjectWithReleaseErrorForTest runs the interactive close path with a
// controllable folder handle release failure.
func CloseProjectWithReleaseErrorForTest(
	service *ProjectService, releaseErr error,
) (ProjectCloseResult, error) {
	return service.closeWithRelease(func(*project.Project) error { return releaseErr })
}

// HasActiveProjectForTest reports whether the service still holds a project.
func HasActiveProjectForTest(service *ProjectService) bool {
	service.mutex.Lock()
	defer service.mutex.Unlock()

	return service.active != nil
}

// IsNoProjectErrorForTest reports whether err is the no-project sentinel.
func IsNoProjectErrorForTest(err error) bool {
	return errors.Is(err, errNoProject)
}

// LatestWriterForTest wraps the live-save coalescer for external tests.
type LatestWriterForTest struct {
	writer *latestWriter
}

// NewLatestWriterForTest creates a coalescing writer with a controllable save.
func NewLatestWriterForTest(save func(windowstate.Placement) error) *LatestWriterForTest {
	return &LatestWriterForTest{writer: newLatestWriter(save)}
}

// EnqueueForTest adds a placement to the writer.
func (writer *LatestWriterForTest) EnqueueForTest(placement windowstate.Placement) {
	writer.writer.enqueue(placement)
}

// SeedForTest records an already-persisted placement.
func (writer *LatestWriterForTest) SeedForTest(placement windowstate.Placement) {
	writer.writer.seed(placement)
}

// StartupPlacementForTest exposes the startup state selection.
func StartupPlacementForTest(
	restored windowstate.Placement, current windowstate.Snapshot,
) windowstate.Placement {
	return startupPlacement(restored, current)
}

// PlanStartupForTest exposes the startup restore/seed decision.
func PlanStartupForTest(
	saved *windowstate.Placement, displays []windowstate.Display, minimum windowstate.MinimumSize,
) (windowstate.Placement, bool, *windowstate.Placement) {
	plan := planStartup(saved, displays, minimum)

	return plan.Placement, plan.Apply, plan.Seed
}

// WorkspaceRectToScreenForTest exposes native workspace offset conversion.
func WorkspaceRectToScreenForTest(
	left, top, right, bottom int, offset windowstate.Rect,
) windowstate.Rect {
	return workspaceRectToScreen(left, top, right, bottom, offset)
}

// SettleObserverForTest wraps the debounced settle observer.
type SettleObserverForTest struct {
	observer *settleObserver
}

// NewSettleObserverForTest creates a settle observer with controllable timing.
func NewSettleObserverForTest(delay time.Duration, observe func()) *SettleObserverForTest {
	return &SettleObserverForTest{observer: newSettleObserver(delay, observe)}
}

// RequestForTest schedules a debounced observation.
func (observer *SettleObserverForTest) RequestForTest() {
	observer.observer.request()
}

// NowForTest observes immediately.
func (observer *SettleObserverForTest) NowForTest() {
	observer.observer.now()
}
