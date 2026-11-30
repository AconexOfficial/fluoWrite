package project

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode"
)

const (
	contentDirectory = "content"
	starterChapter   = contentDirectory + "/Dummy.md"
	maxTitleBytes    = 255
)

var (
	errInvalidTitle = errors.New("project title is not a valid folder name")
	// ErrProjectExists indicates the destination name was taken at creation time.
	ErrProjectExists = errors.New("project already exists")
)

// Create makes a new project under parentFolder, without opening or replacing an existing folder.
// The caller owns the returned project and must close it.
func Create(ctx context.Context, parentFolder, title string, now time.Time) (*Project, error) {
	title = strings.TrimSpace(title)
	err := validateTitle(title)
	if err != nil {
		return nil, err
	}
	parent, err := os.OpenRoot(parentFolder)
	if err != nil {
		return nil, fmt.Errorf("open project parent: %w", err)
	}
	current, createErr := createProject(ctx, parent, title, now)
	closeErr := parent.Close()
	if createErr != nil {
		return nil, errors.Join(createErr, closeErr)
	}
	if closeErr != nil {
		return nil, fmt.Errorf("close project parent: %w", errors.Join(closeErr, current.Close()))
	}

	return current, nil
}

// validateTitle enforces the union of Windows, macOS, and Linux folder-name
// restrictions so a project folder stays valid when moved between systems.
func validateTitle(title string) error {
	base, _, _ := strings.Cut(title, ".")
	reservedNames := []string{
		"CON", "PRN", "AUX", "NUL",
		"COM1", "COM2", "COM3", "COM4", "COM5", "COM6", "COM7", "COM8", "COM9", "COM¹", "COM²", "COM³",
		"LPT1", "LPT2", "LPT3", "LPT4", "LPT5", "LPT6", "LPT7", "LPT8", "LPT9", "LPT¹", "LPT²", "LPT³",
	}
	reserved := slices.Contains(reservedNames, strings.ToUpper(strings.TrimRight(base, " ")))
	if reserved || len(title) > maxTitleBytes || strings.HasSuffix(title, ".") ||
		strings.ContainsAny(title, `<>:"/\|?*`) || strings.ContainsFunc(title, unicode.IsControl) ||
		!filepath.IsLocal(title) {
		return fmt.Errorf("%w: %q", errInvalidTitle, title)
	}

	return nil
}

func createProject(ctx context.Context, parent *os.Root, title string, now time.Time) (*Project, error) {
	id, err := newBlockID()
	if err != nil {
		return nil, err
	}
	manifest := Manifest{
		Version:   manifestVersion,
		LastSaved: now.UTC(),
		Title:     title,
		Manuscript: []Block{
			{ID: id, Type: MarkdownBlock, Path: starterChapter, Export: new(true)},
		},
	}
	data, err := EncodeManifest(manifest)
	if err != nil {
		return nil, err
	}
	err = ctx.Err()
	if err != nil {
		return nil, fmt.Errorf("create project: %w", err)
	}
	err = parent.Mkdir(title, 0o750)
	if errors.Is(err, os.ErrExist) {
		return nil, fmt.Errorf("%w: %w", ErrProjectExists, err)
	}
	if err != nil {
		return nil, fmt.Errorf("create project folder %q: %w", title, err)
	}
	root, err := parent.OpenRoot(title)
	if err != nil {
		return nil, errors.Join(fmt.Errorf("open new project %q: %w", title, err), parent.Remove(title))
	}
	err = writeNewProject(root, data)
	if err != nil {
		return nil, errors.Join(err, root.Close(), parent.Remove(title))
	}

	return &Project{
		root:         root,
		manifest:     manifest,
		manifestHash: sha256.Sum256(data),
		chapters:     map[string]struct{}{starterChapter: {}},
	}, nil
}

func writeNewProject(root *os.Root, data []byte) error {
	err := root.Mkdir(contentDirectory, 0o750)
	if err != nil {
		return fmt.Errorf("create content directory: %w", err)
	}

	chapter := filepath.FromSlash(starterChapter)
	err = atomicWrite(root, chapter, nil, 0o600)
	if err != nil {
		return errors.Join(err, root.Remove(contentDirectory))
	}
	err = atomicWrite(root, manifestFilename, data, 0o600)
	if err != nil {
		return errors.Join(err, root.Remove(chapter), root.Remove(contentDirectory))
	}

	return nil
}
