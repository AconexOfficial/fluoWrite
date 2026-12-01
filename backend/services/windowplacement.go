package services

import (
	"fluowrite/backend/internal/windowstate"
	"sync"
	"time"
)

// latestWriter persists the newest enqueued placement with one serialized
// goroutine. Enqueue never blocks, and a snapshot still waiting is replaced by
// a newer one so the final state is never lost. Successful snapshots are
// deduplicated, and a failed snapshot is retried when the same state is
// enqueued again.
//
// Persistence is independent of quit. If the process exits before the queued
// snapshot is written, the previous valid file remains and that change is not
// persisted.
type latestWriter struct {
	save func(windowstate.Placement) error

	wake chan struct{}

	mutex         sync.Mutex
	pending       windowstate.Placement
	hasPending    bool
	lastPersisted windowstate.Placement
	hasPersisted  bool
}

func newLatestWriter(save func(windowstate.Placement) error) *latestWriter {
	writer := &latestWriter{
		save: save,
		wake: make(chan struct{}, 1),
	}
	go writer.run()

	return writer
}

// seed records the placement already on disk without writing it, so startup
// observations of the restored state do not create a preference write.
func (writer *latestWriter) seed(placement windowstate.Placement) {
	writer.mutex.Lock()
	defer writer.mutex.Unlock()

	writer.lastPersisted = placement
	writer.hasPersisted = true
}

func (writer *latestWriter) enqueue(placement windowstate.Placement) {
	writer.mutex.Lock()
	writer.pending = placement
	writer.hasPending = true
	writer.mutex.Unlock()

	select {
	case writer.wake <- struct{}{}:
	default:
	}
}

func (writer *latestWriter) run() {
	for range writer.wake {
		for {
			placement, ok := writer.take()
			if !ok {
				break
			}
			writer.persist(placement)
		}
	}
}

func (writer *latestWriter) persist(placement windowstate.Placement) {
	writer.mutex.Lock()
	if writer.hasPersisted && placement == writer.lastPersisted {
		writer.mutex.Unlock()

		return
	}
	writer.mutex.Unlock()

	err := writer.save(placement)
	if err != nil {
		// The store logs the failure. Leaving lastPersisted unchanged makes a
		// later observation of this state retry it.
		return
	}

	writer.mutex.Lock()
	writer.lastPersisted = placement
	writer.hasPersisted = true
	writer.mutex.Unlock()
}

func (writer *latestWriter) take() (windowstate.Placement, bool) {
	writer.mutex.Lock()
	defer writer.mutex.Unlock()

	if !writer.hasPending {
		return windowstate.Placement{}, false
	}
	writer.hasPending = false

	return writer.pending, true
}

// startupPlacement combines the restored placement with the state observed
// after the window is shown. A normal window records its actual bounds, while a
// maximized window keeps the restored normal bounds and maximized flag. A
// failed maximize falls back to the observed normal bounds.
func startupPlacement(restored windowstate.Placement, current windowstate.Snapshot) windowstate.Placement {
	if current.Minimized {
		return restored
	}
	if current.Maximized {
		if current.HasNormalBounds && current.NormalBounds.Width > 0 && current.NormalBounds.Height > 0 {
			return windowstate.Placement{NormalBounds: current.NormalBounds, Maximized: true}
		}
		restored.Maximized = true

		return restored
	}
	if current.Bounds.Width < 1 || current.Bounds.Height < 1 {
		return restored
	}

	return windowstate.Placement{NormalBounds: current.Bounds}
}

// startupPlan describes the only saved state that may be applied and the exact
// on-disk placement that may seed the writer. No current/default placement is
// seeded.
type startupPlan struct {
	Placement windowstate.Placement
	Apply     bool
	Seed      *windowstate.Placement
}

func planStartup(
	saved *windowstate.Placement, displays []windowstate.Display, minimum windowstate.MinimumSize,
) startupPlan {
	if saved == nil {
		return startupPlan{}
	}
	fitted, usable := windowstate.Fit(*saved, displays, minimum)
	if !usable {
		return startupPlan{Seed: saved}
	}

	return startupPlan{Placement: fitted, Apply: true, Seed: saved}
}

// workspaceRectToScreen converts WINDOWPLACEMENT's workspace coordinates to
// physical screen coordinates. The offset is the current monitor's work-area
// origin relative to that monitor's screen origin, matching how Windows defines
// workspace coordinates. Negative coordinates on displays left of or above the
// primary monitor are preserved.
func workspaceRectToScreen(left, top, right, bottom int, offset windowstate.Rect) windowstate.Rect {
	return windowstate.Rect{
		X:      offset.X + left,
		Y:      offset.Y + top,
		Width:  right - left,
		Height: bottom - top,
	}
}

// settleObserver coalesces high-frequency move/resize notifications into one
// settled observation. Drag gating happens from native state at capture time,
// so timer delivery order cannot change whether a snapshot is accepted.
type settleObserver struct {
	delay   time.Duration
	observe func()

	mutex sync.Mutex
	timer *time.Timer
}

func newSettleObserver(delay time.Duration, observe func()) *settleObserver {
	return &settleObserver{delay: delay, observe: observe}
}

func (observer *settleObserver) request() {
	observer.mutex.Lock()
	defer observer.mutex.Unlock()

	observer.stopTimer()
	observer.timer = time.AfterFunc(observer.delay, observer.observe)
}

func (observer *settleObserver) now() {
	observer.mutex.Lock()
	observer.stopTimer()
	observer.mutex.Unlock()

	observer.observe()
}

func (observer *settleObserver) stopTimer() {
	if observer.timer != nil {
		observer.timer.Stop()
		observer.timer = nil
	}
}
