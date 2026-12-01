package services_test

import (
	"fluowrite/backend/internal/windowstate"
	"fluowrite/backend/services"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLatestWriterPersistsNewestSnapshotAfterInFlightWrite(t *testing.T) {
	first := windowPlacement(10, 20, 800, 600, false)
	superseded := windowPlacement(30, 40, 900, 700, false)
	newest := windowPlacement(50, 60, 1000, 800, true)

	started := make(chan struct{})
	release := make(chan struct{})
	var startOnce sync.Once
	calls := make(chan windowstate.Placement, 3)
	writer := services.NewLatestWriterForTest(func(placement windowstate.Placement) error {
		if placement == first {
			startOnce.Do(func() { close(started) })
			<-release
		}
		calls <- placement

		return nil
	})

	writer.EnqueueForTest(first)
	<-started
	writer.EnqueueForTest(superseded)
	writer.EnqueueForTest(newest)
	close(release)

	assert.Equal(t, first, nextPlacement(t, calls))
	assert.Equal(t, newest, nextPlacement(t, calls))
}

func TestLatestWriterSkipsSeededStateAndRetriesSameFailure(t *testing.T) {
	seeded := windowPlacement(10, 20, 800, 600, false)
	changed := windowPlacement(30, 40, 900, 700, false)

	calls := make(chan windowstate.Placement, 4)
	var attempts atomic.Int32
	writer := services.NewLatestWriterForTest(func(placement windowstate.Placement) error {
		calls <- placement
		if attempts.Add(1) == 1 {
			return os.ErrPermission
		}

		return nil
	})

	writer.SeedForTest(seeded)
	writer.EnqueueForTest(seeded)
	writer.EnqueueForTest(changed)
	assert.Equal(t, changed, nextPlacement(t, calls))

	writer.EnqueueForTest(changed)
	assert.Equal(t, changed, nextPlacement(t, calls))
	assert.Equal(t, int32(2), attempts.Load())
}

func TestLatestWriterClearsStaleFailureWhenNewestMatchesLastSuccessful(t *testing.T) {
	stable := windowPlacement(10, 20, 800, 600, false)
	failed := windowPlacement(30, 40, 900, 700, false)

	calls := make(chan windowstate.Placement, 2)
	writer := services.NewLatestWriterForTest(func(placement windowstate.Placement) error {
		calls <- placement

		return os.ErrPermission
	})

	writer.SeedForTest(stable)
	writer.EnqueueForTest(failed)
	assert.Equal(t, failed, nextPlacement(t, calls))

	writer.EnqueueForTest(stable)
	assertNoPlacement(t, calls)
}

func TestStartupPlacementUsesObservedNormalBounds(t *testing.T) {
	tests := []struct {
		name     string
		restored windowstate.Placement
		current  windowstate.Snapshot
		want     windowstate.Placement
	}{
		{
			name:     "normal startup records actual bounds",
			restored: windowPlacement(100, 100, 800, 600, false),
			current:  windowstate.Snapshot{Bounds: rect(200, 150, 900, 700)},
			want:     windowPlacement(200, 150, 900, 700, false),
		},
		{
			name:     "maximized startup keeps restored normal bounds",
			restored: windowPlacement(100, 100, 800, 600, true),
			current:  windowstate.Snapshot{Bounds: rect(0, 0, 1920, 1040), Maximized: true},
			want:     windowPlacement(100, 100, 800, 600, true),
		},
		{
			name:     "maximized startup prefers native normal bounds",
			restored: windowPlacement(100, 100, 800, 600, true),
			current: windowstate.Snapshot{
				Bounds:          rect(0, 0, 1920, 1040),
				NormalBounds:    rect(250, 180, 900, 700),
				HasNormalBounds: true,
				Maximized:       true,
			},
			want: windowPlacement(250, 180, 900, 700, true),
		},
		{
			name:     "failed maximize falls back to observed bounds",
			restored: windowPlacement(100, 100, 800, 600, true),
			current:  windowstate.Snapshot{Bounds: rect(300, 200, 1000, 800)},
			want:     windowPlacement(300, 200, 1000, 800, false),
		},
		{
			name:     "no saved state records actual bounds",
			restored: windowstate.Placement{},
			current:  windowstate.Snapshot{Bounds: rect(400, 300, 700, 500)},
			want:     windowPlacement(400, 300, 700, 500, false),
		},
		{
			name:     "minimized startup keeps restored placement",
			restored: windowPlacement(100, 100, 800, 600, false),
			current:  windowstate.Snapshot{Minimized: true},
			want:     windowPlacement(100, 100, 800, 600, false),
		},
		{
			name:     "invalid observation keeps restored placement",
			restored: windowPlacement(100, 100, 800, 600, false),
			current:  windowstate.Snapshot{},
			want:     windowPlacement(100, 100, 800, 600, false),
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assert.Equal(t, test.want, services.StartupPlacementForTest(test.restored, test.current))
		})
	}
}

func TestWorkspaceRectToScreenPreservesOffsetsAndNegativeCoordinates(t *testing.T) {
	tests := []struct {
		name   string
		offset windowstate.Rect
		rect   [4]int
		want   windowstate.Rect
	}{
		{
			name: "primary workspace at origin",
			rect: [4]int{200, 100, 1000, 700},
			want: rect(200, 100, 800, 600),
		},
		{
			name:   "top taskbar offset",
			offset: rect(0, 40, 1920, 1000),
			rect:   [4]int{200, 100, 1000, 700},
			want:   rect(200, 140, 800, 600),
		},
		{
			name:   "left taskbar offset",
			offset: rect(80, 0, 1840, 1080),
			rect:   [4]int{100, 50, 900, 650},
			want:   rect(180, 50, 800, 600),
		},
		{
			name:   "secondary monitor work-area offset",
			offset: rect(0, 80, 1920, 1000),
			rect:   [4]int{-1500, 200, -700, 800},
			want:   rect(-1500, 280, 800, 600),
		},
		{
			name:   "negative secondary monitor",
			offset: rect(0, 40, 1920, 1000),
			rect:   [4]int{-1000, 100, -200, 700},
			want:   rect(-1000, 140, 800, 600),
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := services.WorkspaceRectToScreenForTest(
				test.rect[0], test.rect[1], test.rect[2], test.rect[3], test.offset,
			)
			assert.Equal(t, test.want, got)
		})
	}
}

func TestSettleObserverCoalescesRequests(t *testing.T) {
	var calls atomic.Int32
	observer := services.NewSettleObserverForTest(100*time.Millisecond, func() {
		calls.Add(1)
	})

	observer.RequestForTest()
	observer.RequestForTest()
	assert.Eventually(t, func() bool { return calls.Load() == 1 }, 2*time.Second, 5*time.Millisecond)
	time.Sleep(30 * time.Millisecond)
	assert.Equal(t, int32(1), calls.Load())
}

func TestSettleObserverNowCancelsPendingRequest(t *testing.T) {
	var calls atomic.Int32
	observer := services.NewSettleObserverForTest(100*time.Millisecond, func() {
		calls.Add(1)
	})

	observer.RequestForTest()
	observer.NowForTest()
	assert.Equal(t, int32(1), calls.Load())

	time.Sleep(150 * time.Millisecond)
	assert.Equal(t, int32(1), calls.Load())
}

func windowPlacement(x, y, width, height int, maximized bool) windowstate.Placement {
	return windowstate.Placement{
		NormalBounds: windowstate.Rect{X: x, Y: y, Width: width, Height: height},
		Maximized:    maximized,
	}
}

func rect(x, y, width, height int) windowstate.Rect {
	return windowstate.Rect{X: x, Y: y, Width: width, Height: height}
}

func TestPlanStartupRestoresOnlyUsableSavedPlacement(t *testing.T) {
	primary := windowstate.Display{
		Bounds:      rect(0, 0, 1920, 1080),
		WorkArea:    rect(0, 0, 1920, 1040),
		ScaleFactor: 1,
		Primary:     true,
	}
	minimum := windowstate.MinimumSize{Width: 640, Height: 480}

	normal := windowPlacement(100, 100, 800, 600, false)
	placement, apply, seed := services.PlanStartupForTest(&normal, []windowstate.Display{primary}, minimum)
	assert.True(t, apply)
	assert.Equal(t, normal, placement)
	require.Equal(t, &normal, seed)

	maximized := windowPlacement(100, 100, 800, 600, true)
	placement, apply, seed = services.PlanStartupForTest(&maximized, []windowstate.Display{primary}, minimum)
	assert.True(t, apply)
	assert.Equal(t, maximized, placement)
	require.Equal(t, &maximized, seed)

	offscreen := windowPlacement(5000, 3000, 800, 600, false)
	placement, apply, seed = services.PlanStartupForTest(&offscreen, []windowstate.Display{primary}, minimum)
	assert.True(t, apply)
	assert.Equal(t, windowPlacement(560, 220, 800, 600, false), placement)
	require.Equal(t, &offscreen, seed)
}

func TestPlanStartupFallsBackWithoutConsumingDiskPlacement(t *testing.T) {
	minimum := windowstate.MinimumSize{Width: 640, Height: 480}
	saved := windowPlacement(100, 100, 800, 600, false)

	placement, apply, seed := services.PlanStartupForTest(nil, nil, minimum)
	assert.False(t, apply)
	assert.Equal(t, windowstate.Placement{}, placement)
	assert.Nil(t, seed)

	placement, apply, seed = services.PlanStartupForTest(&saved, nil, minimum)
	assert.False(t, apply)
	assert.Equal(t, windowstate.Placement{}, placement)
	require.Equal(t, &saved, seed)
}

func nextPlacement(t *testing.T, calls <-chan windowstate.Placement) windowstate.Placement {
	t.Helper()
	select {
	case placement := <-calls:
		return placement
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for a persisted placement")

		return windowstate.Placement{}
	}
}

func assertNoPlacement(t *testing.T, calls <-chan windowstate.Placement) {
	t.Helper()
	select {
	case placement := <-calls:
		t.Fatalf("unexpected persisted placement: %+v", placement)
	case <-time.After(50 * time.Millisecond):
	}
}
