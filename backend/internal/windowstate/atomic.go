package windowstate

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

func writePlacementFile(path string, data []byte) error {
	return writeAtomically(path, data, replaceFile)
}

// writeAtomically writes data to a synced sibling temporary file and then
// publishes it with publish, so a failed write or replacement leaves any
// previous placement intact.
func writeAtomically(path string, data []byte, publish func(temp, target string) error) error {
	directory := filepath.Dir(path)
	err := os.MkdirAll(directory, 0o750)
	if err != nil {
		return fmt.Errorf("create window state directory: %w", err)
	}
	file, err := os.CreateTemp(directory, ".window-state-*.tmp")
	if err != nil {
		return fmt.Errorf("create temporary window state file: %w", err)
	}
	temp := file.Name()
	err = writeAndClose(file, data)
	if err == nil {
		err = publish(temp, path)
	}
	if err != nil {
		return fmt.Errorf("replace %q: %w", path, errors.Join(err, os.Remove(temp)))
	}

	return nil
}

func writeAndClose(file *os.File, data []byte) error {
	_, err := file.Write(data)
	if err == nil {
		err = file.Sync()
	}

	return errors.Join(err, file.Close())
}
