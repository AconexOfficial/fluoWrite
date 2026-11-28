//go:build !windows

package project

import (
	"fmt"
	"os"
)

func documentsDirectory() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home directory: %w", err)
	}

	return configuredDocuments(home)
}
