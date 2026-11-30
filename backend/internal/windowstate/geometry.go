package windowstate

import "math"

// Display describes one monitor in physical desktop pixels.
type Display struct {
	Bounds      Rect    // Full monitor bounds.
	WorkArea    Rect    // Usable area excluding taskbars and docks.
	ScaleFactor float64 // DPI scale used to convert logical minimum sizes; non-positive values use 1.
	Primary     bool    // Whether this is the primary monitor.
}

// Fit returns saved with its normal bounds fitted into a usable display work
// area and reports whether a usable display was available. Fully visible
// bounds that already satisfy the minimum are kept, including negative
// coordinates on displays left of or above the primary display. Partially
// visible bounds are clamped into the display they overlap most. Bounds that
// overlap no display, or invalid bounds, are centered on the primary work area.
// minimum is the window's minimum size in logical (DIP) pixels; Fit scales it
// for the selected display's DPI. When a work area is smaller than that
// physical minimum, the available work area wins so the window stays reachable.
// Displays without a valid work area are ignored. When no display is usable,
// Fit returns saved unchanged with false; callers must not apply that placement
// and should keep their default geometry.
func Fit(saved Placement, displays []Display, minimum MinimumSize) (Placement, bool) {
	fitted := saved
	usable := usableDisplays(displays)
	if len(usable) == 0 {
		return fitted, false
	}
	primary := primaryDisplay(usable)
	bounds := saved.NormalBounds
	if !validSavedBounds(bounds) {
		fitted.NormalBounds = centeredMinimum(primary, minimum)

		return fitted, true
	}
	display, ok := overlappingDisplay(bounds, usable)
	if !ok {
		fitted.NormalBounds = centeredSaved(bounds, primary, minimum)

		return fitted, true
	}
	fitted.NormalBounds = fitInto(bounds, display.WorkArea, physicalMinimum(minimum, display))

	return fitted, true
}

func usableDisplays(displays []Display) []Display {
	usable := make([]Display, 0, len(displays))
	for _, display := range displays {
		if validRect(display.WorkArea) {
			usable = append(usable, display)
		}
	}

	return usable
}

// primaryDisplay returns the primary display, or the first display when none
// is marked primary. The caller must pass at least one display.
func primaryDisplay(displays []Display) Display {
	for _, display := range displays {
		if display.Primary {
			return display
		}
	}

	return displays[0]
}

// overlappingDisplay picks the display whose bounds the saved rectangle covers
// most. Equal overlaps prefer the primary display so a boundary-straddling
// window does not hop to a secondary display.
func overlappingDisplay(bounds Rect, displays []Display) (Display, bool) {
	var (
		best        Display
		bestArea    int64
		bestPrimary bool
	)
	for _, display := range displays {
		area := intersectionArea(bounds, displayArea(display))
		if area <= 0 {
			continue
		}
		if area > bestArea || (area == bestArea && display.Primary && !bestPrimary) {
			best = display
			bestArea = area
			bestPrimary = display.Primary
		}
	}

	return best, bestArea > 0
}

func displayArea(display Display) Rect {
	if validRect(display.Bounds) {
		return display.Bounds
	}

	return display.WorkArea
}

func validRect(rect Rect) bool {
	return rect.Width > 0 && rect.Height > 0
}

func intersectionArea(left, right Rect) int64 {
	width := overlapLength(int64(left.X), int64(left.Width), int64(right.X), int64(right.Width))
	height := overlapLength(int64(left.Y), int64(left.Height), int64(right.Y), int64(right.Height))

	return width * height
}

func overlapLength(start, length, otherStart, otherLength int64) int64 {
	end := start + length
	otherEnd := otherStart + otherLength
	low := max(start, otherStart)
	high := min(end, otherEnd)
	if high <= low {
		return 0
	}

	return high - low
}

func centeredMinimum(display Display, minimum MinimumSize) Rect {
	size := physicalMinimum(minimum, display)

	return fitInto(centerIn(display.WorkArea, size), display.WorkArea, size)
}

func centeredSaved(bounds Rect, display Display, minimum MinimumSize) Rect {
	physicalMin := physicalMinimum(minimum, display)
	size := Size{
		Width:  fitExtent(bounds.Width, physicalMin.Width, display.WorkArea.Width),
		Height: fitExtent(bounds.Height, physicalMin.Height, display.WorkArea.Height),
	}

	return fitInto(centerIn(display.WorkArea, size), display.WorkArea, physicalMin)
}

// physicalMinimum converts a logical window minimum to the selected display's
// physical pixels. Rounding up never undercuts the constraint Wails enforces.
func physicalMinimum(minimum MinimumSize, display Display) Size {
	scale := display.ScaleFactor
	if math.IsNaN(scale) || math.IsInf(scale, 0) || scale <= 0 {
		scale = 1
	}

	return Size{
		Width:  scaleExtent(minimum.Width, scale),
		Height: scaleExtent(minimum.Height, scale),
	}
}

func scaleExtent(value int, scale float64) int {
	scaled := math.Ceil(float64(value) * scale)
	if scaled < 1 {
		return 1
	}
	if scaled > maxSavedCoordinate {
		return maxSavedCoordinate
	}

	return int(scaled)
}

func fitInto(bounds, area Rect, minimum Size) Rect {
	width := fitExtent(bounds.Width, minimum.Width, area.Width)
	height := fitExtent(bounds.Height, minimum.Height, area.Height)

	return Rect{
		X:      fitOffset(bounds.X, area.X, width, area.Width),
		Y:      fitOffset(bounds.Y, area.Y, height, area.Height),
		Width:  width,
		Height: height,
	}
}

func fitExtent(value, minimum, available int) int {
	if minimum < 1 {
		minimum = 1
	}
	if available < minimum {
		return available
	}
	if value < minimum {
		return minimum
	}
	if value > available {
		return available
	}

	return value
}

func fitOffset(value, origin, extent, available int) int {
	if extent >= available {
		return origin
	}
	maxOffset := int64(origin) + int64(available) - int64(extent)
	if int64(value) < int64(origin) {
		return origin
	}
	if int64(value) > maxOffset {
		return int(maxOffset)
	}

	return value
}

func centerIn(area Rect, size Size) Rect {
	return Rect{
		X:      area.X + (area.Width-size.Width)/2,
		Y:      area.Y + (area.Height-size.Height)/2,
		Width:  size.Width,
		Height: size.Height,
	}
}
