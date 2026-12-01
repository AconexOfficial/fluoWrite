package services

import (
	"context"
	"errors"
	"fluowrite/backend/internal/project"
	"fluowrite/backend/internal/windowstate"
	"fmt"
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

// PasteReplayCapacityForTest exposes the bounded retained paste result count.
const PasteReplayCapacityForTest = maxPasteReplayEntries

// PasteReplayIDCapacityForTest exposes the bounded paste request ID history.
const PasteReplayIDCapacityForTest = maxPasteReplayIDs

// SetClockForTest overrides the service clock for deterministic replay expiry tests.
func SetClockForTest(service *ProjectService, now func() time.Time) {
	service.mutex.Lock()
	defer service.mutex.Unlock()

	service.now = now
}

// SetPasteBlocksForTest overrides the project paste call for service tests.
func SetPasteBlocksForTest(
	service *ProjectService,
	paste func(context.Context, project.BlockPaste, time.Time) (project.BlockPasteResult, error),
) {
	service.mutex.Lock()
	defer service.mutex.Unlock()

	service.pasteBlocksFn = paste
}

// PasteReplayStatsForTest describes cached paste replay state.
type PasteReplayStatsForTest struct {
	Entries   int
	Results   int
	Uncertain bool
}

// SeedPasteReplayForTest fills the bounded request-ID history with synthetic IDs.
func SeedPasteReplayForTest(service *ProjectService, count int) {
	service.mutex.Lock()
	defer service.mutex.Unlock()

	if service.pasteReplay == nil {
		service.pasteReplay = &pasteReplayCache{entries: make(map[string]pasteReplayEntry)}
	}
	for index := range count {
		requestID := fmt.Sprintf("seed-%d", index)
		service.pasteReplay.entries[requestID] = pasteReplayEntry{}
		service.pasteReplay.order = append(service.pasteReplay.order, requestID)
	}
}

// PasteReplayStats reports cached entries, unexpired results, and the uncertainty fence.
func PasteReplayStats(service *ProjectService) PasteReplayStatsForTest {
	service.mutex.Lock()
	defer service.mutex.Unlock()

	stats := PasteReplayStatsForTest{Uncertain: service.pasteUncertain}
	if service.pasteReplay == nil {
		return stats
	}
	for _, entry := range service.pasteReplay.entries {
		stats.Entries++
		if entry.result != nil {
			stats.Results++
		}
	}

	return stats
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
