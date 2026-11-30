package windowstate_test

import (
	"fluowrite/backend/internal/windowstate"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFitKeepsVisiblePlacements(t *testing.T) {
	saved := newPlacement(100, 120, 1280, 720, false)
	fitted, ok := windowstate.Fit(saved, []windowstate.Display{primaryDisplay()}, testMinimum())
	require.True(t, ok)
	assert.Equal(t, saved, fitted)

	left := newPlacement(-1000, 60, 800, 600, true)
	leftDisplays := []windowstate.Display{primaryDisplay(), leftDisplay()}
	fitted, ok = windowstate.Fit(left, leftDisplays, testMinimum())
	require.True(t, ok)
	assert.Equal(t, left, fitted)
}

func TestFitClampsPartiallyVisiblePlacement(t *testing.T) {
	tests := []struct {
		name     string
		saved    windowstate.Placement
		displays []windowstate.Display
		want     windowstate.Placement
	}{
		{
			name:     "past the left edge of a left display",
			saved:    newPlacement(-1300, 60, 800, 600, false),
			displays: []windowstate.Display{primaryDisplay(), leftDisplay()},
			want:     newPlacement(-1280, 60, 800, 600, false),
		},
		{
			name:     "below the work area while still on the display",
			saved:    newPlacement(100, 1060, 800, 200, false),
			displays: []windowstate.Display{primaryDisplay()},
			want:     newPlacement(100, 560, 800, 480, false),
		},
		{
			name:     "past the right edge of the primary display",
			saved:    newPlacement(1800, 100, 800, 600, false),
			displays: []windowstate.Display{primaryDisplay()},
			want:     newPlacement(1120, 100, 800, 600, false),
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			requireFit(t, test.saved, test.displays, test.want)
		})
	}
}

func TestFitFallsBackToPrimaryWorkArea(t *testing.T) {
	tests := []struct {
		name  string
		saved windowstate.Placement
		want  windowstate.Placement
	}{
		{
			name:  "saved display was removed",
			saved: newPlacement(-1000, 100, 800, 600, false),
			want:  newPlacement(560, 220, 800, 600, false),
		},
		{
			name:  "wholly off-screen bounds",
			saved: newPlacement(5000, 3000, 800, 600, true),
			want:  newPlacement(560, 220, 800, 600, true),
		},
		{
			name:  "invalid bounds center the minimum size",
			saved: newPlacement(0, 0, 0, 500, true),
			want:  newPlacement(640, 280, 640, 480, true),
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			requireFit(t, test.saved, []windowstate.Display{primaryDisplay()}, test.want)
		})
	}
}

func TestFitRespectsSizeLimits(t *testing.T) {
	oversized := newPlacement(-50, -50, 3000, 2000, false)
	requireFit(t, oversized, []windowstate.Display{primaryDisplay()}, newPlacement(0, 0, 1920, 1040, false))

	belowMinimum := newPlacement(1800, 100, 400, 300, false)
	requireFit(t, belowMinimum, []windowstate.Display{primaryDisplay()}, newPlacement(1280, 100, 640, 480, false))

	smallArea := newPlacement(100, 100, 800, 600, false)
	requireFit(t, smallArea, []windowstate.Display{smallDisplay()}, newPlacement(0, 0, 500, 400, false))
}

func TestFitScalesMinimumForSelectedDisplay(t *testing.T) {
	right := rightDisplay()
	right.ScaleFactor = 2
	saved := newPlacement(2000, 100, 800, 600, false)
	want := newPlacement(2000, 80, 1280, 960, false)

	requireFit(t, saved, []windowstate.Display{primaryDisplay(), right}, want)
}

func TestFitScalesPrimaryMinimumForFallback(t *testing.T) {
	primary := primaryDisplay()
	primary.ScaleFactor = 2
	saved := newPlacement(5000, 3000, 800, 600, false)
	want := newPlacement(320, 40, 1280, 960, false)

	requireFit(t, saved, []windowstate.Display{primary}, want)
}

func TestFitFitsDPIAdjustedMinimumIntoSmallWorkArea(t *testing.T) {
	display := windowstate.Display{
		Bounds:      windowstate.Rect{X: 0, Y: 0, Width: 900, Height: 700},
		WorkArea:    windowstate.Rect{X: 0, Y: 0, Width: 900, Height: 700},
		ScaleFactor: 2,
		Primary:     true,
	}
	saved := newPlacement(100, 100, 800, 600, false)
	want := newPlacement(0, 0, 900, 700, false)

	requireFit(t, saved, []windowstate.Display{display}, want)
}

func TestFitChoosesOverlappingDisplay(t *testing.T) {
	mostlyOnRight := newPlacement(1800, 100, 800, 600, false)
	displays := []windowstate.Display{primaryDisplay(), rightDisplay()}
	requireFit(t, mostlyOnRight, displays, newPlacement(1920, 100, 800, 600, false))

	equalOverlap := newPlacement(1520, 100, 800, 600, false)
	displays = []windowstate.Display{rightDisplay(), primaryDisplay()}
	requireFit(t, equalOverlap, displays, newPlacement(1120, 100, 800, 600, false))
}

func TestFitWithoutUsableDisplaysKeepsSavedPlacement(t *testing.T) {
	saved := newPlacement(5000, 3000, 800, 600, false)

	fitted, ok := windowstate.Fit(saved, nil, testMinimum())
	require.False(t, ok)
	assert.Equal(t, saved, fitted)

	invalid := windowstate.Display{
		Bounds:   windowstate.Rect{X: 0, Y: 0, Width: 1920, Height: 1080},
		WorkArea: windowstate.Rect{},
	}
	fitted, ok = windowstate.Fit(saved, []windowstate.Display{invalid}, testMinimum())
	require.False(t, ok)
	assert.Equal(t, saved, fitted)
}

func requireFit(
	t *testing.T, saved windowstate.Placement, displays []windowstate.Display, want windowstate.Placement,
) {
	t.Helper()
	fitted, ok := windowstate.Fit(saved, displays, testMinimum())
	require.True(t, ok)
	assert.Equal(t, want, fitted)
}

func testMinimum() windowstate.MinimumSize {
	return windowstate.MinimumSize{Width: 640, Height: 480}
}

func newPlacement(x, y, width, height int, maximized bool) windowstate.Placement {
	return windowstate.Placement{
		NormalBounds: windowstate.Rect{X: x, Y: y, Width: width, Height: height},
		Maximized:    maximized,
	}
}

func primaryDisplay() windowstate.Display {
	return windowstate.Display{
		Bounds:      windowstate.Rect{X: 0, Y: 0, Width: 1920, Height: 1080},
		WorkArea:    windowstate.Rect{X: 0, Y: 0, Width: 1920, Height: 1040},
		ScaleFactor: 1,
		Primary:     true,
	}
}

func leftDisplay() windowstate.Display {
	return windowstate.Display{
		Bounds:      windowstate.Rect{X: -1280, Y: 0, Width: 1280, Height: 1024},
		WorkArea:    windowstate.Rect{X: -1280, Y: 0, Width: 1280, Height: 984},
		ScaleFactor: 1,
	}
}

func rightDisplay() windowstate.Display {
	return windowstate.Display{
		Bounds:      windowstate.Rect{X: 1920, Y: 0, Width: 1920, Height: 1080},
		WorkArea:    windowstate.Rect{X: 1920, Y: 0, Width: 1920, Height: 1040},
		ScaleFactor: 1,
	}
}

func smallDisplay() windowstate.Display {
	return windowstate.Display{
		Bounds:      windowstate.Rect{X: 0, Y: 0, Width: 500, Height: 400},
		WorkArea:    windowstate.Rect{X: 0, Y: 0, Width: 500, Height: 400},
		ScaleFactor: 1,
		Primary:     true,
	}
}
