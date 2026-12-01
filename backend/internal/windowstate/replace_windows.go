//go:build windows

package windowstate

import (
	"fmt"

	"golang.org/x/sys/windows"
)

// replaceFile publishes temp as target with one documented same-volume rename.
// MoveFileEx with MOVEFILE_REPLACE_EXISTING replaces the destination in one
// operation. MOVEFILE_COPY_ALLOWED is intentionally omitted so a cross-volume
// target fails instead of degrading into a copy/delete path.
// MOVEFILE_WRITE_THROUGH asks Windows to flush the move before returning; it
// does not provide transactional replace semantics. On failure the previous
// destination remains in place.
func replaceFile(temp, target string) error {
	from, err := windows.UTF16PtrFromString(temp)
	if err != nil {
		return fmt.Errorf("encode temporary window state path: %w", err)
	}
	to, err := windows.UTF16PtrFromString(target)
	if err != nil {
		return fmt.Errorf("encode window state path: %w", err)
	}
	flags := uint32(windows.MOVEFILE_REPLACE_EXISTING | windows.MOVEFILE_WRITE_THROUGH)
	err = windows.MoveFileEx(from, to, flags)
	if err != nil {
		return fmt.Errorf("replace window state file: %w", err)
	}

	return nil
}
