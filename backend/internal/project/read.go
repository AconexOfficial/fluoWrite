package project

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"unicode/utf8"
)

const maxMarkdownBytes = 32 << 20

var errInvalidProjectFile = errors.New("invalid project file")

// ReadMarkdown reads a listed manuscript file as UTF-8 text without modifying it.
func (project *Project) ReadMarkdown(ctx context.Context, chapterPath string) (string, error) {
	project.mutex.Lock()
	defer project.mutex.Unlock()

	return project.readListedChapter(ctx, chapterPath)
}

func (project *Project) readListedChapter(ctx context.Context, chapterPath string) (string, error) {
	if _, listed := project.chapters[chapterPath]; !listed {
		return "", fmt.Errorf("%w: %q", errUnknownChapter, chapterPath)
	}

	data, err := readProjectFile(ctx, project.root, chapterPath, maxMarkdownBytes)
	if err != nil {
		return "", err
	}
	if !utf8.Valid(data) {
		return "", fmt.Errorf("%w: %q is not UTF-8", errInvalidProjectFile, chapterPath)
	}

	return string(data), nil
}

func checkProjectFile(root *os.Root, filePath string) error {
	name := filepath.FromSlash(filePath)
	parent := filepath.Dir(name)
	for parent != "." {
		info, err := root.Lstat(parent)
		if err != nil {
			return fmt.Errorf("inspect project directory %q: %w", parent, err)
		}
		if !info.IsDir() {
			return fmt.Errorf("%w: %q is not a project directory", errInvalidProjectFile, parent)
		}
		parent = filepath.Dir(parent)
	}

	info, err := root.Lstat(name)
	if err != nil {
		return fmt.Errorf("inspect project file %q: %w", filePath, err)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("%w: %q is not a regular file", errInvalidProjectFile, filePath)
	}

	return nil
}

func readProjectFile(ctx context.Context, root *os.Root, filePath string, limit int64) ([]byte, error) {
	err := ctx.Err()
	if err != nil {
		return nil, fmt.Errorf("read project file %q: %w", filePath, err)
	}
	err = checkProjectFile(root, filePath)
	if err != nil {
		return nil, err
	}

	file, err := root.Open(filepath.FromSlash(filePath))
	if err != nil {
		return nil, fmt.Errorf("open project file %q: %w", filePath, err)
	}
	data, readErr := io.ReadAll(io.LimitReader(file, limit+1))
	err = errors.Join(readErr, file.Close(), ctx.Err())
	if err != nil {
		return nil, fmt.Errorf("read project file %q: %w", filePath, err)
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("%w: %q exceeds the maximum size", errInvalidProjectFile, filePath)
	}

	return data, nil
}
