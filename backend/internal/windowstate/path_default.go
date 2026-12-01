//go:build !desktop_qa || !windows

package windowstate

import (
	"fmt"
	"os"
	"path/filepath"
)

// DefaultPath returns the app-wide window placement file inside the user's
// configuration directory.
func DefaultPath() (string, error) {
	directory, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("resolve user config directory: %w", err)
	}

	return filepath.Join(directory, "fluoWrite", "window-state.json"), nil
}
