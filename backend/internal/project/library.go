package project

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const maxLibraryEntries = 4096

var (
	errLibraryTooLarge = errors.New("projects directory has too many entries")
	errInvalidFolder   = errors.New("invalid project folder")
)

// LibraryEntry identifies an immediate project folder and its manifest title.
type LibraryEntry struct {
	Folder string `json:"folder"`
	Title  string `json:"title"`
}

// ListOccupiedNames returns all immediate library entries without opening their contents.
// An absent library is empty and is not created by this operation.
func ListOccupiedNames(directory string) ([]string, error) {
	names := []string{}
	root, err := os.OpenRoot(directory)
	if errors.Is(err, os.ErrNotExist) {
		return names, nil
	}
	if err != nil {
		return nil, fmt.Errorf("open projects directory: %w", err)
	}
	entries, readErr := readLibraryEntries(root)
	err = errors.Join(readErr, root.Close())
	if err != nil {
		return nil, fmt.Errorf("list occupied project names: %w", err)
	}
	for _, entry := range entries {
		names = append(names, entry.Name())
	}

	return names, nil
}

// DefaultDirectory resolves the default library inside the user's Documents folder.
func DefaultDirectory() (string, error) {
	documents, err := documentsDirectory()
	if err != nil {
		return "", err
	}

	return filepath.Join(documents, "fluoWrite", "Projects"), nil
}

// CreateInLibrary creates the library if needed, then creates a project without replacing any folder.
func CreateInLibrary(ctx context.Context, directory, title string, now time.Time) (*Project, error) {
	title = strings.TrimSpace(title)
	err := validateTitle(title)
	if err != nil {
		return nil, err
	}
	err = ctx.Err()
	if err != nil {
		return nil, fmt.Errorf("create project: %w", err)
	}
	err = os.MkdirAll(directory, 0o750)
	if err != nil {
		return nil, fmt.Errorf("create projects directory: %w", err)
	}

	return Create(ctx, directory, title, now)
}

// Discover lists immediate folders with valid manifests, ordered by title then folder.
// An absent library is empty; failure to read the library itself is an error.
func Discover(ctx context.Context, directory string) ([]LibraryEntry, error) {
	projects := []LibraryEntry{}
	root, err := os.OpenRoot(directory)
	if errors.Is(err, os.ErrNotExist) {
		return projects, nil
	}
	if err != nil {
		return nil, fmt.Errorf("open projects directory: %w", err)
	}
	projects, scanErr := scanLibrary(ctx, root)
	err = errors.Join(scanErr, root.Close())
	if err != nil {
		return nil, fmt.Errorf("scan projects directory: %w", err)
	}

	return projects, nil
}

func scanLibrary(ctx context.Context, root *os.Root) ([]LibraryEntry, error) {
	entries, err := readLibraryEntries(root)
	if err != nil {
		return nil, err
	}

	projects := make([]LibraryEntry, 0, len(entries))
	for _, entry := range entries {
		err = ctx.Err()
		if err != nil {
			return nil, fmt.Errorf("discover projects: %w", err)
		}
		project, valid := discoverProject(ctx, root, entry)
		if valid {
			projects = append(projects, project)
		}
	}
	slices.SortFunc(projects, compareLibraryEntries)

	return projects, nil
}

func readLibraryEntries(root *os.Root) ([]os.DirEntry, error) {
	directory, err := root.Open(".")
	if err != nil {
		return nil, fmt.Errorf("open library listing: %w", err)
	}
	entries, readErr := directory.ReadDir(maxLibraryEntries + 1)
	if errors.Is(readErr, io.EOF) {
		readErr = nil
	}
	err = errors.Join(readErr, directory.Close())
	if err != nil {
		return nil, fmt.Errorf("read library listing: %w", err)
	}
	if len(entries) > maxLibraryEntries {
		return nil, errLibraryTooLarge
	}

	return entries, nil
}

func discoverProject(ctx context.Context, library *os.Root, entry os.DirEntry) (LibraryEntry, bool) {
	if !entry.IsDir() {
		return LibraryEntry{}, false
	}
	folder := entry.Name()
	root, err := openLibraryFolder(library, folder)
	if err != nil {
		return LibraryEntry{}, false
	}
	data, readErr := readProjectFile(ctx, root, manifestFilename, maxManifestBytes)
	err = errors.Join(readErr, root.Close())
	if err != nil {
		return LibraryEntry{}, false
	}
	manifest, err := DecodeManifest(data)
	if err != nil {
		return LibraryEntry{}, false
	}

	return LibraryEntry{Folder: folder, Title: manifest.Title}, true
}

func compareLibraryEntries(left, right LibraryEntry) int {
	titleOrder := strings.Compare(strings.ToLower(left.Title), strings.ToLower(right.Title))
	if titleOrder != 0 {
		return titleOrder
	}

	return strings.Compare(left.Folder, right.Folder)
}

// OpenFromLibrary opens one direct, non-symlink child of the library.
func OpenFromLibrary(ctx context.Context, directory, folder string) (*Project, error) {
	library, err := os.OpenRoot(directory)
	if err != nil {
		return nil, fmt.Errorf("open projects directory: %w", err)
	}
	root, openErr := openLibraryFolder(library, folder)
	err = errors.Join(openErr, library.Close())
	if err != nil {
		if root != nil {
			err = errors.Join(err, root.Close())
		}
		return nil, fmt.Errorf("open project from library: %w", err)
	}

	return loadProject(ctx, root)
}

func openLibraryFolder(library *os.Root, folder string) (*os.Root, error) {
	if !filepath.IsLocal(folder) || folder == "." || strings.ContainsAny(folder, `/\`) {
		return nil, fmt.Errorf("%w: %q", errInvalidFolder, folder)
	}
	info, err := library.Lstat(folder)
	if err != nil {
		return nil, fmt.Errorf("inspect project folder %q: %w", folder, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%w: %q is not a directory", errInvalidFolder, folder)
	}
	root, err := library.OpenRoot(folder)
	if err != nil {
		return nil, fmt.Errorf("open library folder %q: %w", folder, err)
	}

	return root, nil
}
