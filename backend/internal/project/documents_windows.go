//go:build !desktop_qa

package project

import (
	"fmt"

	"golang.org/x/sys/windows"
)

func documentsDirectory() (string, error) {
	path, err := windows.KnownFolderPath(windows.FOLDERID_Documents, windows.KF_FLAG_DONT_VERIFY)
	if err != nil {
		return "", fmt.Errorf("resolve Documents folder: %w", err)
	}

	return path, nil
}
