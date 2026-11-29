package project

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

func atomicWrite(root *os.Root, name string, data []byte, mode fs.FileMode) error {
	return writeAtomically(root, name, data, mode, root.Rename)
}

func atomicCreateEmpty(root *os.Root, name string, mode fs.FileMode) error {
	return writeAtomically(root, name, nil, mode, func(temp, name string) error {
		return reserveAndRename(root, temp, name, mode)
	})
}

func writeAtomically(
	root *os.Root, name string, data []byte, mode fs.FileMode, publish func(string, string) error,
) error {
	temp := filepath.Join(filepath.Dir(name), ".fluowrite-"+rand.Text()+".tmp")
	file, err := root.OpenFile(temp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if err != nil {
		return fmt.Errorf("create temporary file for %q: %w", name, err)
	}

	err = writeAndClose(file, data)
	if err == nil {
		err = publish(temp, name)
	}
	if err != nil {
		return fmt.Errorf("replace %q: %w", name, errors.Join(err, root.Remove(temp)))
	}

	return nil
}

func reserveAndRename(root *os.Root, temp, name string, mode fs.FileMode) error {
	// Reserve the destination exclusively so a new chapter cannot replace an existing file.
	reservation, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if err != nil {
		return fmt.Errorf("reserve file %q: %w", name, err)
	}
	err = reservation.Close()
	if err == nil {
		err = root.Rename(temp, name)
	}
	if err != nil {
		return errors.Join(err, root.Remove(name))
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
