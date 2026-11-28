//go:build !windows && !linux

package project

import "path/filepath"

func configuredDocuments(home string) (string, error) {
	return filepath.Join(home, "Documents"), nil
}
