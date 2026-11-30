//go:build windows

package windowstate_test

import (
	"errors"
	"fluowrite/backend/internal/windowstate"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/sys/windows"
)

func TestWritePlacementFilePreservesPreviousFileWhenReplacementFails(t *testing.T) {
	path := filepath.Join(t.TempDir(), "window-state.json")
	previous := []byte("previous")
	require.NoError(t, os.WriteFile(path, previous, 0o600))

	name, err := windows.UTF16PtrFromString(path)
	require.NoError(t, err)
	handle, err := windows.CreateFile(
		name,
		windows.GENERIC_READ,
		0, // No sharing: the replacement cannot obtain delete access.
		nil,
		windows.OPEN_EXISTING,
		windows.FILE_ATTRIBUTE_NORMAL,
		0,
	)
	require.NoError(t, err)
	handleClosed := false
	t.Cleanup(func() {
		if handleClosed {
			return
		}
		assert.NoError(t, windows.CloseHandle(handle))
	})

	err = windowstate.WritePlacementFileForTest(path, []byte("replacement"))
	require.Error(t, err)
	lockedOut := errors.Is(err, windows.ERROR_ACCESS_DENIED) || errors.Is(err, windows.ERROR_SHARING_VIOLATION)
	assert.True(t, lockedOut, "replacement should fail because the destination is locked: %v", err)

	require.NoError(t, windows.CloseHandle(handle))
	handleClosed = true

	data, readErr := os.ReadFile(path)
	require.NoError(t, readErr)
	assert.Equal(t, previous, data)
	assertOnlyPlacementFile(t, path)
}
