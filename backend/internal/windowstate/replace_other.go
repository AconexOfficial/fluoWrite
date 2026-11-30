//go:build !windows

package windowstate

import (
	"fmt"
	"os"
)

// replaceFile publishes temp as target with a same-directory rename.
func replaceFile(temp, target string) error {
	err := os.Rename(temp, target)
	if err != nil {
		return fmt.Errorf("replace window state file: %w", err)
	}

	return nil
}
