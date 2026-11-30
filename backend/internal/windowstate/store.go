package windowstate

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"sync"
)

const (
	formatVersion     = 1
	maxPlacementBytes = 4 << 10 // A placement is a few hundred bytes; bound reads defensively.
)

var (
	errPlacementTooLarge  = errors.New("window placement file exceeds the size limit")
	errInvalidPlacement   = errors.New("invalid window placement bounds")
	errMissingField       = errors.New("window placement is missing a required field")
	errUnsupportedVersion = errors.New("unsupported window placement version")
)

// storedPlacement is the on-disk shape. NormalBounds is in physical desktop
// pixels.
type storedPlacement struct {
	Version      int  `json:"version"`
	NormalBounds Rect `json:"normalBounds"`
	Maximized    bool `json:"maximized"`
}

// decodedPlacement uses pointers so null and absent fields are rejected rather
// than silently decoding to zero values.
type decodedPlacement struct {
	Version      *int         `json:"version"`
	NormalBounds *decodedRect `json:"normalBounds"`
	Maximized    *bool        `json:"maximized"`
}

type decodedRect struct {
	X      *int `json:"x"`
	Y      *int `json:"y"`
	Width  *int `json:"width"`
	Height *int `json:"height"`
}

// Store persists window placements to one file. Save calls are synchronous and
// serialized; the caller owns event coalescing and snapshot ordering.
type Store struct {
	path string

	mutex   sync.Mutex
	persist func(path string, data []byte) error
}

// NewStore creates a store that persists placements at path.
func NewStore(path string) *Store {
	return &Store{path: path, persist: writePlacementFile}
}

// Load reads the newest valid placement, whose normal bounds are in physical
// desktop pixels. It reports false when no placement has been saved yet.
// Oversized, corrupt, unsupported, incomplete, or invalid files return an error
// so the caller can log it and keep the default window placement.
func (store *Store) Load() (Placement, bool, error) {
	data, err := readBounded(store.path)
	if errors.Is(err, os.ErrNotExist) {
		return Placement{}, false, nil
	}
	if err != nil {
		return Placement{}, false, err
	}
	placement, err := decodePlacement(data)
	if err != nil {
		return Placement{}, false, err
	}

	return placement, true, nil
}

// Save synchronously encodes and persists placement under a mutex, so
// concurrent calls are serialized without coalescing. Each caller receives the
// result of its own attempt. A failed write is logged and leaves the previous
// file untouched. Callers own debouncing event bursts and choosing the snapshot
// to persist.
func (store *Store) Save(placement Placement) error {
	if !validSavedBounds(placement.NormalBounds) {
		return fmt.Errorf("%w: %+v", errInvalidPlacement, placement.NormalBounds)
	}
	data, err := encodePlacement(placement)
	if err != nil {
		return err
	}

	store.mutex.Lock()
	defer store.mutex.Unlock()

	err = store.persist(store.path, data)
	if err != nil {
		log.Printf("save window placement: %v", err)

		return err
	}

	return nil
}

func encodePlacement(placement Placement) ([]byte, error) {
	data, err := json.MarshalIndent(storedPlacement{
		Version:      formatVersion,
		NormalBounds: placement.NormalBounds,
		Maximized:    placement.Maximized,
	}, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode window placement: %w", err)
	}

	return append(data, '\n'), nil
}

func decodePlacement(data []byte) (Placement, error) {
	var file decodedPlacement
	err := json.Unmarshal(data, &file)
	if err != nil {
		return Placement{}, fmt.Errorf("decode window placement: %w", err)
	}
	if file.Version == nil {
		return Placement{}, missingField("version")
	}
	if *file.Version != formatVersion {
		return Placement{}, fmt.Errorf("%w: %d", errUnsupportedVersion, *file.Version)
	}
	bounds, err := decodeBounds(file.NormalBounds)
	if err != nil {
		return Placement{}, err
	}
	if file.Maximized == nil {
		return Placement{}, missingField("maximized")
	}
	placement := Placement{NormalBounds: bounds, Maximized: *file.Maximized}
	if !validSavedBounds(bounds) {
		return Placement{}, fmt.Errorf("%w: %+v", errInvalidPlacement, bounds)
	}

	return placement, nil
}

func decodeBounds(rect *decodedRect) (Rect, error) {
	if rect == nil {
		return Rect{}, missingField("normalBounds")
	}
	if rect.X == nil {
		return Rect{}, missingField("normalBounds.x")
	}
	if rect.Y == nil {
		return Rect{}, missingField("normalBounds.y")
	}
	if rect.Width == nil {
		return Rect{}, missingField("normalBounds.width")
	}
	if rect.Height == nil {
		return Rect{}, missingField("normalBounds.height")
	}

	return Rect{X: *rect.X, Y: *rect.Y, Width: *rect.Width, Height: *rect.Height}, nil
}

func missingField(name string) error {
	return fmt.Errorf("%w: %s", errMissingField, name)
}

func readBounded(path string) ([]byte, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open window placement: %w", err)
	}
	data, readErr := io.ReadAll(io.LimitReader(file, maxPlacementBytes+1))
	err = errors.Join(readErr, file.Close())
	if err != nil {
		return nil, fmt.Errorf("read window placement: %w", err)
	}
	if len(data) > maxPlacementBytes {
		return nil, fmt.Errorf("read window placement: %w", errPlacementTooLarge)
	}

	return data, nil
}
