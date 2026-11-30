//go:build desktop_qa

package windowstate

import (
	"errors"
	"os"
	"path/filepath"
)

var errInvalidQALibrary = errors.New("desktop QA requires an absolute FLUOWRITE_QA_LIBRARY path")

// DefaultPath keeps window placement inside the native QA run's disposable
// directory. The QA launcher supplies <run>/manuscripts as the library, so
// preferences live beside the evidence and never touch the developer's real
// user configuration.
func DefaultPath() (string, error) {
	library := os.Getenv("FLUOWRITE_QA_LIBRARY")
	if !filepath.IsAbs(library) {
		return "", errInvalidQALibrary
	}
	runDirectory := filepath.Dir(filepath.Clean(library))

	return filepath.Join(runDirectory, "preferences", "window-state.json"), nil
}
