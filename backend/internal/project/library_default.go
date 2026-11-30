//go:build !desktop_qa || !windows

package project

import "path/filepath"

// DefaultDirectory resolves the default library inside the user's Documents folder.
func DefaultDirectory() (string, error) {
	documents, err := documentsDirectory()
	if err != nil {
		return "", err
	}

	return filepath.Join(documents, "fluoWrite", "Projects"), nil
}
