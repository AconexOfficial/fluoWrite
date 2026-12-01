package windowstate_test

import (
	"bytes"
	"fluowrite/backend/internal/windowstate"
	"log"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const boundsJSON = `"normalBounds":{"x":0,"y":0,"width":800,"height":600}`

func TestStoreRoundTripsPlacement(t *testing.T) {
	store, _ := newTestStore(t)
	want := newPlacement(-1200, 40, 1024, 720, true)

	require.NoError(t, store.Save(want))

	got, ok, err := store.Load()
	require.NoError(t, err)
	require.True(t, ok)
	assert.Equal(t, want, got)
}

func TestStoreLoadReportsMissingPlacement(t *testing.T) {
	store, _ := newTestStore(t)

	_, ok, err := store.Load()
	require.NoError(t, err)
	require.False(t, ok)
}

func TestStoreLoadRejectsOversizedFile(t *testing.T) {
	_, path := newTestStore(t)
	data := bytes.Repeat([]byte("x"), windowstate.MaxPlacementBytesForTest+1)
	require.NoError(t, os.WriteFile(path, data, 0o600))

	_, ok, err := windowstate.NewStore(path).Load()
	require.Error(t, err)
	require.False(t, ok)
}

func TestStoreLoadRejectsInvalidFiles(t *testing.T) {
	tests := []struct {
		name string
		data string
	}{
		{name: "corrupt JSON", data: `{"version":1`},
		{
			name: "unsupported version",
			data: `{"version":2,` + boundsJSON + `,"maximized":false}`,
		},
		{name: "missing version", data: `{` + boundsJSON + `,"maximized":false}`},
		{name: "null version", data: `{"version":null,` + boundsJSON + `,"maximized":false}`},
		{name: "missing normal bounds", data: `{"version":1,"maximized":false}`},
		{name: "null normal bounds", data: `{"version":1,"normalBounds":null,"maximized":false}`},
		{name: "missing maximized", data: `{"version":1,` + boundsJSON + `}`},
		{name: "null maximized", data: `{"version":1,` + boundsJSON + `,"maximized":null}`},
		{
			name: "missing x",
			data: `{"version":1,"normalBounds":{"y":0,"width":800,"height":600},"maximized":false}`,
		},
		{
			name: "null width",
			data: `{"version":1,"normalBounds":{"x":0,"y":0,"width":null,"height":600},"maximized":false}`,
		},
		{
			name: "zero width",
			data: `{"version":1,"normalBounds":{"x":0,"y":0,"width":0,"height":600},` +
				`"maximized":false}`,
		},
		{
			name: "extreme coordinate",
			data: `{"version":1,"normalBounds":{"x":1000001,"y":0,"width":800,"height":600},` +
				`"maximized":false}`,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, path := newTestStore(t)
			require.NoError(t, os.WriteFile(path, []byte(test.data), 0o600))

			_, ok, err := windowstate.NewStore(path).Load()
			require.Error(t, err)
			require.False(t, ok)
		})
	}
}

func TestStoreLoadsExplicitFalseMaximized(t *testing.T) {
	_, path := newTestStore(t)
	data := `{"version":1,` + boundsJSON + `,"maximized":false}`
	require.NoError(t, os.WriteFile(path, []byte(data), 0o600))

	got, ok, err := windowstate.NewStore(path).Load()
	require.NoError(t, err)
	require.True(t, ok)
	assert.False(t, got.Maximized)
	assert.Equal(t, windowstate.Rect{X: 0, Y: 0, Width: 800, Height: 600}, got.NormalBounds)
}

func TestStoreSaveRejectsInvalidPlacement(t *testing.T) {
	store, path := newTestStore(t)
	valid := newPlacement(10, 20, 800, 600, false)
	require.NoError(t, store.Save(valid))

	err := store.Save(newPlacement(10, 20, 0, 600, false))
	require.Error(t, err)

	got, ok, loadErr := store.Load()
	require.NoError(t, loadErr)
	require.True(t, ok)
	assert.Equal(t, valid, got)
	assertOnlyPlacementFile(t, path)
}

func TestStoreLaterSavePersistsAfterFailure(t *testing.T) {
	logs := captureLogs(t)
	store, path := newTestStore(t)
	failed := newPlacement(10, 20, 800, 600, false)
	newest := newPlacement(50, 60, 1000, 800, true)

	var attempts atomic.Int32
	windowstate.SetPersistForTest(store, func(path string, data []byte) error {
		if attempts.Add(1) == 1 {
			return os.ErrPermission
		}

		return windowstate.WritePlacementFileForTest(path, data)
	})

	require.Error(t, store.Save(failed))

	_, ok, err := store.Load()
	require.NoError(t, err)
	require.False(t, ok)
	assert.Contains(t, logs.String(), "save window placement")

	require.NoError(t, store.Save(newest))

	got, ok, err := store.Load()
	require.NoError(t, err)
	require.True(t, ok)
	assert.Equal(t, newest, got)
	assertOnlyPlacementFile(t, path)
}

func TestStoreSerializesEachSaveDuringFailedWrites(t *testing.T) {
	logs := captureLogs(t)
	store, _ := newTestStore(t)
	first := newPlacement(10, 20, 800, 600, false)
	second := newPlacement(30, 40, 900, 700, false)
	third := newPlacement(50, 60, 1000, 800, false)
	newest := newPlacement(70, 80, 1100, 900, true)

	started, release, releaseWrite := newBlockingWrite(t)
	var attempts atomic.Int32
	windowstate.SetPersistForTest(store, func(string, []byte) error {
		if attempts.Add(1) == 1 {
			close(started)
			<-release
		}

		return os.ErrPermission
	})

	errs := make(chan error, 3)
	go func() { errs <- store.Save(first) }()
	<-started
	go func() { errs <- store.Save(second) }()
	go func() { errs <- store.Save(third) }()
	releaseWrite()
	for range 3 {
		require.Error(t, <-errs)
	}
	assert.Equal(t, int32(3), attempts.Load())
	assert.Contains(t, logs.String(), "save window placement")

	windowstate.SetPersistForTest(store, windowstate.WritePlacementFileForTest)
	require.NoError(t, store.Save(newest))

	got, ok, err := store.Load()
	require.NoError(t, err)
	require.True(t, ok)
	assert.Equal(t, newest, got)
}

func TestWritePlacementFileReplacesExistingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	require.NoError(t, os.WriteFile(path, []byte("old"), 0o600))

	require.NoError(t, windowstate.WritePlacementFileForTest(path, []byte("new")))

	data, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, "new", string(data))
	assertOnlyPlacementFile(t, path)
}

func TestWritePlacementFileCreatesParentDirectory(t *testing.T) {
	path := filepath.Join(t.TempDir(), "preferences", "window-state.json")

	require.NoError(t, windowstate.WritePlacementFileForTest(path, []byte("new")))
	require.FileExists(t, path)
}

func TestWriteAtomicallyFailureKeepsPreviousFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	previous := []byte("previous")
	require.NoError(t, os.WriteFile(path, previous, 0o600))

	err := windowstate.WriteAtomicallyForTest(path, []byte("replacement"), func(string, string) error {
		return os.ErrPermission
	})
	require.ErrorIs(t, err, os.ErrPermission)

	data, readErr := os.ReadFile(path)
	require.NoError(t, readErr)
	assert.Equal(t, previous, data)
	assertOnlyPlacementFile(t, path)
}

func newTestStore(t *testing.T) (*windowstate.Store, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "window-state.json")

	return windowstate.NewStore(path), path
}

func captureLogs(t *testing.T) *bytes.Buffer {
	t.Helper()
	var logs bytes.Buffer
	previousWriter := log.Writer()
	log.SetOutput(&logs)
	t.Cleanup(func() { log.SetOutput(previousWriter) })

	return &logs
}

func newBlockingWrite(t *testing.T) (chan struct{}, <-chan struct{}, func()) {
	t.Helper()
	started := make(chan struct{})
	release := make(chan struct{})
	var releaseOnce sync.Once
	releaseWrite := func() { releaseOnce.Do(func() { close(release) }) }
	t.Cleanup(releaseWrite)

	return started, release, releaseWrite
}

func assertOnlyPlacementFile(t *testing.T, path string) {
	t.Helper()
	entries, err := os.ReadDir(filepath.Dir(path))
	require.NoError(t, err)
	require.Len(t, entries, 1)
	assert.Equal(t, filepath.Base(path), entries[0].Name())
}
