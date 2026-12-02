package windowstate

import "sync"

// Snapshot is one coherent observation of the window in physical desktop
// pixels. NormalBounds is the native restored rectangle when HasNormalBounds is
// true; it is used while the window is maximized. Dragging reports that the
// native window is inside a move/size loop, and Fullscreen reports that the
// platform owns the geometry, so those bounds are not a usable placement.
type Snapshot struct {
	Bounds          Rect
	NormalBounds    Rect
	HasNormalBounds bool
	Maximized       bool
	Minimized       bool
	Dragging        bool
	Fullscreen      bool
}

// Tracker turns live window snapshots into the placement that should be
// persisted. It retains normal bounds through maximized and fullscreen states,
// prefers native normal bounds when available, and ignores minimized geometry.
// Duplicate suppression belongs to the writer.
type Tracker struct {
	snapshot func() Snapshot
	save     func(Placement)

	mutex     sync.Mutex
	normal    Rect
	hasNormal bool
	ready     bool
}

// NewTracker creates a tracker. snapshot reads the live window state and save
// receives each accepted placement; save must not block.
func NewTracker(snapshot func() Snapshot, save func(Placement)) *Tracker {
	return &Tracker{snapshot: snapshot, save: save}
}

// Start initializes the tracker after startup restoration. Observations before
// Start are ignored so restore-generated events cannot persist startup state.
// An invalid initial placement leaves the tracker ready to capture the first
// valid normal state.
func (tracker *Tracker) Start(initial Placement) {
	tracker.mutex.Lock()
	defer tracker.mutex.Unlock()

	tracker.ready = true
	if !validSavedBounds(initial.NormalBounds) {
		return
	}
	tracker.normal = initial.NormalBounds
	tracker.hasNormal = true
}

// Observe captures the live state and emits the placement that should be
// persisted. The caller's save function decides whether it differs from the
// last successful write.
func (tracker *Tracker) Observe() {
	tracker.mutex.Lock()
	defer tracker.mutex.Unlock()

	if !tracker.ready {
		return
	}
	snapshot := tracker.snapshot()
	// Fullscreen bounds are monitor-sized, not a restored placement, so keeping
	// the previously accepted normal/maximized state is the only safe write.
	if snapshot.Dragging || snapshot.Minimized || snapshot.Fullscreen {
		return
	}
	if snapshot.Maximized {
		tracker.observeMaximized(snapshot)

		return
	}
	tracker.observeNormal(snapshot.Bounds)
}

func (tracker *Tracker) observeMaximized(snapshot Snapshot) {
	normal := tracker.normal
	if snapshot.HasNormalBounds && validSavedBounds(snapshot.NormalBounds) {
		normal = snapshot.NormalBounds
	}
	if !validSavedBounds(normal) {
		return
	}
	tracker.normal = normal
	tracker.hasNormal = true
	tracker.save(Placement{NormalBounds: normal, Maximized: true})
}

func (tracker *Tracker) observeNormal(bounds Rect) {
	if !validSavedBounds(bounds) {
		return
	}
	tracker.normal = bounds
	tracker.hasNormal = true
	tracker.save(Placement{NormalBounds: bounds, Maximized: false})
}
