//go:build !desktop_qa || !windows

package windowstate_test

import (
	"fluowrite/backend/internal/windowstate"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDefaultPathUsesUserConfigDirectory(t *testing.T) {
	path, err := windowstate.DefaultPath()
	require.NoError(t, err)
	require.True(t, filepath.IsAbs(path))
	require.Equal(t, "window-state.json", filepath.Base(path))
	require.Equal(t, "fluoWrite", filepath.Base(filepath.Dir(path)))
}
