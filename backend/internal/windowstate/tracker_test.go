package windowstate_test

import (
	"fluowrite/backend/internal/windowstate"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTrackerIgnoresObservationsBeforeStart(t *testing.T) {
	harness := newTrackerHarness(windowstate.Snapshot{Bounds: rect(100, 100, 800, 600)})
	tracker := harness.newTracker()

	tracker.Observe()
	assert.Empty(t, harness.saves)
}

func TestTrackerKeepsNormalBoundsThroughMaximizeAndMinimize(t *testing.T) {
	harness := newTrackerHarness(windowstate.Snapshot{Bounds: rect(100, 100, 800, 600)})
	tracker := harness.newTracker()
	tracker.Start(newPlacement(100, 100, 800, 600, false))

	harness.setSnapshot(windowstate.Snapshot{Bounds: rect(200, 150, 900, 700)})
	tracker.Observe()

	harness.setSnapshot(windowstate.Snapshot{Bounds: rect(0, 0, 1920, 1040), Maximized: true})
	tracker.Observe()

	harness.setSnapshot(windowstate.Snapshot{Bounds: rect(100, 100, 800, 600), Minimized: true})
	tracker.Observe()

	harness.setSnapshot(windowstate.Snapshot{Bounds: rect(300, 200, 1000, 800)})
	tracker.Observe()

	require.Equal(t, []windowstate.Placement{
		newPlacement(200, 150, 900, 700, false),
		newPlacement(200, 150, 900, 700, true),
		newPlacement(300, 200, 1000, 800, false),
	}, harness.saves)
}

func TestTrackerKeepsNormalPlacementThroughFullscreen(t *testing.T) {
	harness := newTrackerHarness(windowstate.Snapshot{Bounds: rect(100, 100, 800, 600)})
	tracker := harness.newTracker()
	tracker.Start(newPlacement(100, 100, 800, 600, false))

	// Fullscreen makes the native normal rectangle monitor-sized. It must not
	// replace the last restored placement.
	harness.setSnapshot(windowstate.Snapshot{
		Bounds:          rect(0, 0, 1920, 1080),
		NormalBounds:    rect(0, 0, 1920, 1080),
		HasNormalBounds: true,
		Fullscreen:      true,
	})
	tracker.Observe()

	harness.setSnapshot(windowstate.Snapshot{Bounds: rect(100, 100, 800, 600)})
	tracker.Observe()

	require.Equal(t, []windowstate.Placement{
		newPlacement(100, 100, 800, 600, false),
	}, harness.saves)
}

func TestTrackerKeepsMaximizedPlacementThroughFullscreen(t *testing.T) {
	harness := newTrackerHarness(windowstate.Snapshot{
		Bounds:          rect(0, 0, 1920, 1040),
		NormalBounds:    rect(100, 100, 800, 600),
		HasNormalBounds: true,
		Maximized:       true,
	})
	tracker := harness.newTracker()
	tracker.Start(newPlacement(100, 100, 800, 600, true))

	harness.setSnapshot(windowstate.Snapshot{
		Bounds:          rect(0, 0, 1920, 1080),
		NormalBounds:    rect(0, 0, 1920, 1080),
		HasNormalBounds: true,
		Maximized:       true,
		Fullscreen:      true,
	})
	tracker.Observe()

	// The exit restore may not expose native normal bounds; the cached
	// pre-fullscreen normal bounds and maximized flag must still be used.
	harness.setSnapshot(windowstate.Snapshot{Bounds: rect(0, 0, 1920, 1040), Maximized: true})
	tracker.Observe()

	require.Equal(t, []windowstate.Placement{
		newPlacement(100, 100, 800, 600, true),
	}, harness.saves)
}

func TestTrackerPrefersLatestNativeNormalBoundsOnMaximize(t *testing.T) {
	harness := newTrackerHarness(windowstate.Snapshot{Bounds: rect(100, 100, 800, 600)})
	tracker := harness.newTracker()
	tracker.Start(newPlacement(100, 100, 800, 600, false))

	harness.setSnapshot(windowstate.Snapshot{
		Bounds:          rect(0, 0, 1920, 1040),
		NormalBounds:    rect(400, 300, 1000, 800),
		HasNormalBounds: true,
		Maximized:       true,
	})
	tracker.Observe()

	require.Equal(t, []windowstate.Placement{
		newPlacement(400, 300, 1000, 800, true),
	}, harness.saves)
}

func TestTrackerStartsMaximizedWithoutOverwritingNormalBounds(t *testing.T) {
	harness := newTrackerHarness(windowstate.Snapshot{Bounds: rect(0, 0, 1920, 1040), Maximized: true})
	tracker := harness.newTracker()
	tracker.Start(newPlacement(100, 100, 800, 600, true))

	tracker.Observe()
	require.Equal(t, []windowstate.Placement{
		newPlacement(100, 100, 800, 600, true),
	}, harness.saves)

	harness.setSnapshot(windowstate.Snapshot{Bounds: rect(200, 150, 900, 700)})
	tracker.Observe()

	require.Equal(t, []windowstate.Placement{
		newPlacement(100, 100, 800, 600, true),
		newPlacement(200, 150, 900, 700, false),
	}, harness.saves)
}

func TestTrackerWaitsForAValidNormalState(t *testing.T) {
	harness := newTrackerHarness(windowstate.Snapshot{})
	tracker := harness.newTracker()

	tracker.Start(windowstate.Placement{})
	tracker.Observe()
	assert.Empty(t, harness.saves)

	harness.setSnapshot(windowstate.Snapshot{Bounds: rect(400, 300, 700, 500)})
	tracker.Observe()

	require.Equal(t, []windowstate.Placement{
		newPlacement(400, 300, 700, 500, false),
	}, harness.saves)
}

func TestTrackerIgnoresInvalidMinimizedAndDraggingObservations(t *testing.T) {
	harness := newTrackerHarness(windowstate.Snapshot{Bounds: rect(100, 100, 800, 600)})
	tracker := harness.newTracker()
	tracker.Start(newPlacement(100, 100, 800, 600, false))

	harness.setSnapshot(windowstate.Snapshot{Bounds: rect(0, 0, 0, 600)})
	tracker.Observe()

	harness.setSnapshot(windowstate.Snapshot{Bounds: rect(5000, 5000, 800, 600), Minimized: true})
	tracker.Observe()

	harness.setSnapshot(windowstate.Snapshot{Bounds: rect(200, 150, 900, 700), Dragging: true})
	tracker.Observe()

	assert.Empty(t, harness.saves)
}

type trackerHarness struct {
	snapshot windowstate.Snapshot
	saves    []windowstate.Placement
}

func newTrackerHarness(snapshot windowstate.Snapshot) *trackerHarness {
	return &trackerHarness{snapshot: snapshot}
}

func (harness *trackerHarness) newTracker() *windowstate.Tracker {
	return windowstate.NewTracker(
		func() windowstate.Snapshot { return harness.snapshot },
		func(placement windowstate.Placement) { harness.saves = append(harness.saves, placement) },
	)
}

func (harness *trackerHarness) setSnapshot(snapshot windowstate.Snapshot) {
	harness.snapshot = snapshot
}

func rect(x, y, width, height int) windowstate.Rect {
	return windowstate.Rect{X: x, Y: y, Width: width, Height: height}
}
