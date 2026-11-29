package project

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const cacheDirectory = ".fluowrite-cache"

type projectCache struct{ root *os.Root }

func (cache projectCache) begin(bucket string) (string, error) {
	directory := filepath.Join(cacheDirectory, bucket)
	for _, name := range []string{cacheDirectory, directory} {
		err := cache.root.Mkdir(name, 0o700)
		if err != nil && !errors.Is(err, fs.ErrExist) {
			return "", fmt.Errorf("create cache directory %q: %w", name, err)
		}
		err = cache.checkDirectory(name)
		if err != nil {
			return "", err
		}
	}
	entry := filepath.Join(directory, "pending-"+rand.Text())
	err := cache.root.Mkdir(entry, 0o700)
	if err != nil {
		return "", fmt.Errorf("create cache entry %q: %w", entry, err)
	}

	return entry, nil
}

func (cache projectCache) complete(entry string) error {
	name := "complete-" + strings.TrimPrefix(filepath.Base(entry), "pending-")

	err := cache.root.Rename(entry, filepath.Join(filepath.Dir(entry), name))
	if err != nil {
		return fmt.Errorf("complete cache entry %q: %w", entry, err)
	}

	return nil
}

func (cache projectCache) checkDirectory(name string) error {
	info, err := cache.root.Lstat(name)
	if err != nil {
		return fmt.Errorf("inspect cache directory %q: %w", name, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("%w: cache path %q is not a directory", errInvalidProjectFile, name)
	}

	return nil
}

func (cache projectCache) clearCompleted(bucket string) error {
	directory := filepath.Join(cacheDirectory, bucket)
	for _, name := range []string{cacheDirectory, directory} {
		err := cache.checkDirectory(name)
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
	}
	return cache.removeCompletedEntries(directory)
}

func (cache projectCache) removeCompletedEntries(directory string) error {
	entries, err := cache.readEntries(directory)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if !isCompletedEntry(entry) {
			continue
		}
		name := filepath.Join(directory, entry.Name())
		err = cache.root.RemoveAll(name)
		if err != nil {
			return fmt.Errorf("remove completed cache entry %q: %w", name, err)
		}
	}

	return nil
}

func (cache projectCache) readEntries(directory string) ([]fs.DirEntry, error) {
	file, err := cache.root.Open(directory)
	if err != nil {
		return nil, fmt.Errorf("open cache directory %q: %w", directory, err)
	}
	entries, readErr := file.ReadDir(maxBlocks)
	if errors.Is(readErr, io.EOF) {
		readErr = nil
	}
	err = errors.Join(readErr, file.Close())
	if err != nil {
		return nil, fmt.Errorf("read cache directory %q: %w", directory, err)
	}

	return entries, nil
}

func isCompletedEntry(entry fs.DirEntry) bool {
	id, completed := strings.CutPrefix(entry.Name(), "complete-")

	return entry.IsDir() && completed && len(id) == 26 &&
		strings.Trim(id, "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567") == ""
}

func (project *Project) checkCachePaths() error {
	for name := range project.chapters {
		if strings.HasPrefix(strings.ToLower(name), cacheDirectory+"/") {
			return fmt.Errorf("%w: manuscript path %q overlaps the project cache", errInvalidProjectFile, name)
		}
	}

	return nil
}

// CacheSession tracks which projects have had completed cache entries cleared this app launch.
// The caller serializes accesses to a session.
type CacheSession struct{ checked []fs.FileInfo }

// ClearOnFirstAccess clears completed entries once for the opened project.
func (session *CacheSession) ClearOnFirstAccess(project *Project) error {
	project.mutex.Lock()
	defer project.mutex.Unlock()

	info, err := project.root.Stat(".")
	if err != nil {
		return fmt.Errorf("identify project directory: %w", err)
	}
	for _, previous := range session.checked {
		if os.SameFile(info, previous) {
			return nil
		}
	}
	err = project.checkCachePaths()
	if err != nil {
		return nil // A legacy project can use this directory for live manuscript files.
	}
	err = (projectCache{root: project.root}).clearCompleted(trashBucket)
	if err != nil {
		return err
	}
	session.checked = append(session.checked, info)

	return nil
}
