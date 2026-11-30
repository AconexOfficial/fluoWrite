//go:build desktop_qa

package project

import (
	"errors"
	"os"
	"path/filepath"
)

var errInvalidQALibrary = errors.New("desktop QA requires an absolute FLUOWRITE_QA_LIBRARY path")

// DefaultDirectory requires a disposable library supplied by the native QA launcher.
func DefaultDirectory() (string, error) {
	directory := os.Getenv("FLUOWRITE_QA_LIBRARY")
	if !filepath.IsAbs(directory) {
		return "", errInvalidQALibrary
	}

	return filepath.Clean(directory), nil
}
