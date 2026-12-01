//go:build desktop_qa && windows

package windowstate_test

import (
	"fluowrite/backend/internal/windowstate"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDefaultPathUsesDisposableQARun(t *testing.T) {
	t.Setenv("FLUOWRITE_QA_LIBRARY", "")
	_, err := windowstate.DefaultPath()
	require.Error(t, err)

	run := t.TempDir()
	library := filepath.Join(run, "manuscripts")
	t.Setenv("FLUOWRITE_QA_LIBRARY", library)

	path, err := windowstate.DefaultPath()
	require.NoError(t, err)
	require.Equal(t, filepath.Join(run, "preferences", "window-state.json"), path)
}
