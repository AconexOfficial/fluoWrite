package project_test

import (
	"fluowrite/backend/internal/project"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestProjectLibrary(t *testing.T) {
	const (
		zulu  = "Zulu"
		alpha = "alpha"
	)
	directory := filepath.Join(t.TempDir(), "fluoWrite", "Projects")
	ctx := t.Context()

	entries, err := project.Discover(ctx, directory)
	require.NoError(t, err)
	require.Empty(t, entries)
	require.NoDirExists(t, directory)

	_, err = project.CreateInLibrary(ctx, directory, "../escape", time.Now())
	require.Error(t, err)
	require.NoDirExists(t, directory)

	for _, folder := range []string{zulu, alpha, "renamed-alpha", "Archive/Nested"} {
		parent := filepath.Join(directory, filepath.Dir(folder))
		created, createErr := project.CreateInLibrary(ctx, parent, filepath.Base(folder), time.Now())
		require.NoError(t, createErr)
		require.NoError(t, created.Close())
	}
	_, err = project.CreateInLibrary(ctx, directory, zulu, time.Now())
	require.ErrorIs(t, err, os.ErrExist)

	duplicate := filepath.Join(directory, "renamed-alpha", "project.yaml")
	original, err := os.ReadFile(filepath.Join(directory, alpha, "project.yaml"))
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(duplicate, original, 0o600)) //nolint:gosec // The path is inside t.TempDir.
	require.NoError(t, os.Mkdir(filepath.Join(directory, "Invalid"), 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(directory, "Invalid", "project.yaml"), []byte("["), 0o600))

	entries, err = project.Discover(ctx, directory)
	require.NoError(t, err)
	require.Equal(t, []project.LibraryEntry{
		{Folder: alpha, Title: alpha},
		{Folder: "renamed-alpha", Title: alpha},
		{Folder: zulu, Title: zulu},
	}, entries)

	opened, err := project.OpenFromLibrary(ctx, directory, zulu)
	require.NoError(t, err)
	defer func() { require.NoError(t, opened.Close()) }()
	text, err := opened.ReadMarkdown(ctx, "content/Dummy.md")
	require.NoError(t, err)
	require.Empty(t, text)

	for _, folder := range []string{"..", "Archive/Nested", `Archive\Nested`, directory} {
		_, err = project.OpenFromLibrary(ctx, directory, folder)
		require.Error(t, err, folder)
	}
	_, err = project.Discover(ctx, duplicate)
	require.Error(t, err)
}

func TestLibraryRejectsSymlinkedProject(t *testing.T) {
	directory := t.TempDir()
	parent := t.TempDir()
	created, err := project.Create(t.Context(), parent, "Outside", time.Now())
	require.NoError(t, err)
	require.NoError(t, created.Close())
	err = os.Symlink(filepath.Join(parent, "Outside"), filepath.Join(directory, "Link"))
	if err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}

	entries, err := project.Discover(t.Context(), directory)
	require.NoError(t, err)
	require.Empty(t, entries)
	_, err = project.OpenFromLibrary(t.Context(), directory, "Link")
	require.Error(t, err)
}

func TestOccupiedNamesAndLateCollision(t *testing.T) {
	directory := filepath.Join(t.TempDir(), "Projects")
	names, err := project.ListOccupiedNames(directory)
	require.NoError(t, err)
	require.Empty(t, names)
	require.NoDirExists(t, directory)

	require.NoError(t, os.MkdirAll(filepath.Join(directory, "Archive", "Nested"), 0o750))
	const blocker = "Notes"
	writeFixture(t, directory, blocker, "kept")
	names, err = project.ListOccupiedNames(directory)
	require.NoError(t, err)
	require.ElementsMatch(t, []string{"Archive", blocker}, names)

	const late = "Late"
	writeFixture(t, directory, late, "still here")
	_, err = project.CreateInLibrary(t.Context(), directory, late, time.Now())
	require.ErrorIs(t, err, project.ErrProjectExists)
	require.ErrorIs(t, err, os.ErrExist)
	content, err := os.ReadFile(filepath.Join(directory, late))
	require.NoError(t, err)
	require.Equal(t, "still here", string(content))

	_, err = project.CreateInLibrary(t.Context(), filepath.Join(directory, blocker), "New", time.Now())
	require.Error(t, err)
	require.NotErrorIs(t, err, project.ErrProjectExists)
}
