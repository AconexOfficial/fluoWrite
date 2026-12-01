// Package windowstate persists and fits the desktop window placement. Saved
// normal bounds and display rectangles are physical desktop pixels; minimum
// sizes are logical (DIP) pixels before per-display DPI scaling.
package windowstate

const maxSavedCoordinate = 1_000_000 // Rejects absurd persisted geometry before arithmetic.

// Rect is a rectangle in physical desktop pixels. X and Y may be negative for
// displays left of or above the primary display.
type Rect struct {
	X      int `json:"x"`
	Y      int `json:"y"`
	Width  int `json:"width"`
	Height int `json:"height"`
}

// Size is a width and height in physical desktop pixels.
type Size struct {
	Width  int
	Height int
}

// MinimumSize is the window's configured minimum size in logical (DIP) pixels,
// before scaling for the selected display's DPI.
type MinimumSize struct {
	Width  int
	Height int
}

// Placement is the app-wide window placement. NormalBounds is the last
// non-maximized geometry in physical desktop pixels, and Maximized records
// whether the window should be maximized after those bounds are restored.
type Placement struct {
	NormalBounds Rect
	Maximized    bool
}

// validSavedBounds rejects geometry that cannot describe a real window or that
// would make overlap arithmetic unreliable.
func validSavedBounds(bounds Rect) bool {
	if bounds.Width < 1 || bounds.Height < 1 {
		return false
	}
	if bounds.Width > maxSavedCoordinate || bounds.Height > maxSavedCoordinate {
		return false
	}

	return withinCoordinateLimit(bounds.X) && withinCoordinateLimit(bounds.Y)
}

func withinCoordinateLimit(value int) bool {
	return value >= -maxSavedCoordinate && value <= maxSavedCoordinate
}
