package project

import (
	"crypto/sha256"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
	"time"
)

func TestReconcilePasteWrite(t *testing.T) {
	old := []byte("previous manifest")
	next := []byte("updated manifest")
	project := Project{manifestHash: sha256.Sum256(old)}
	writeErr := fs.ErrPermission
	for _, test := range []struct {
		name string
		disk []byte
		want error
	}{
		{name: "before commit", disk: old, want: writeErr},
		{name: "after commit", disk: next},
		{name: "unknown contents", disk: []byte("external edit"), want: ErrPasteOutcomeUncertain},
		{name: "unreadable manifest", want: ErrPasteOutcomeUncertain},
	} {
		t.Run(test.name, func(t *testing.T) {
			root := openPasteTestRoot(t, test.disk)
			write := project.reconcilePasteWrite(t.Context(), func(*os.Root, string, []byte, fs.FileMode) error {
				return writeErr
			})
			err := write(root, manifestFilename, next, 0o600)
			if !errors.Is(err, test.want) {
				t.Errorf("got %v, want %v", err, test.want)
			}
		})
	}
}

func openPasteTestRoot(t *testing.T, data []byte) *os.Root {
	t.Helper()
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		closeErr := root.Close()
		if closeErr != nil {
			t.Error(closeErr)
		}
	})
	if data == nil {
		return root
	}
	err = root.WriteFile(manifestFilename, data, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	return root
}

func TestCheckPasteBoundsRejectsBlockCountOverflow(t *testing.T) {
	copies := []Block{{Type: MarkdownBlock}}
	err := checkPasteBounds(make([]Block, maxBlocks-1), copies, 0)
	if err != nil {
		t.Fatalf("paste at the block limit was rejected: %v", err)
	}
	err = checkPasteBounds(make([]Block, maxBlocks), copies, 0)
	if err == nil {
		t.Fatal("accepted a paste beyond the block limit")
	}
}

const (
	pasteWriterTitle = "Manuscript"
	pasteWriterText  = "pasted writer text"
)

func TestPasteWithWriterCleansUpConfirmedPreWriteFailure(t *testing.T) {
	book, folder := newPasteWriterFixture(t)
	captured := capturePasteWriterSnapshot(t, book)
	before := book.Manifest()
	filesBefore := pasteWriterContentNames(t, folder)
	writeErr := fs.ErrPermission

	err := failedPasteWithWriter(t, book, before, func(*os.Root, string, []byte, fs.FileMode) error {
		if count := len(pasteWriterContentNames(t, folder)); count != len(filesBefore)+1 {
			t.Fatalf("expected a pasted file before the manifest write, got %d", count)
		}

		return writeErr
	})
	if !errors.Is(err, writeErr) || errors.Is(err, ErrPasteOutcomeUncertain) {
		t.Fatalf("expected a confirmed write failure, got %v", err)
	}
	if !reflect.DeepEqual(book.Manifest(), before) {
		t.Fatal("confirmed write failure changed the in-memory manifest")
	}
	if !slices.Equal(pasteWriterContentNames(t, folder), filesBefore) {
		t.Fatal("confirmed write failure left pasted files behind")
	}
	assertPasteWriterSnapshot(t, book, captured)
}

func TestPasteWithWriterReconcilesWriteReportingError(t *testing.T) {
	book, folder := newPasteWriterFixture(t)
	capturePasteWriterSnapshot(t, book)
	source := book.Manifest().Manuscript[0]
	writeErr := fs.ErrPermission

	result, err := book.pasteWithWriter(
		t.Context(),
		BlockPaste{Addresses: [][]int{{0}}},
		book.Manifest().LastSaved,
		// Simulate a publish that reached disk but reported a failure anyway.
		func(root *os.Root, name string, data []byte, mode fs.FileMode) error {
			return errors.Join(atomicWrite(root, name, data, mode), writeErr)
		},
	)
	if err != nil {
		t.Fatalf("reconciled manifest write failed: %v", err)
	}
	if !reflect.DeepEqual(result.Addresses, [][]int{{0}}) {
		t.Fatalf("unexpected pasted addresses: %v", result.Addresses)
	}
	if len(result.Manifest.Manuscript) != 2 {
		t.Fatalf("unexpected pasted manuscript: %+v", result.Manifest.Manuscript)
	}
	copied := result.Manifest.Manuscript[0]
	if copied.ID == source.ID || copied.Path == source.Path {
		t.Fatal("paste reused source metadata")
	}
	assertPasteWriterText(t, book, copied.Path)

	reopened := openPasteWriterProject(t, folder)
	if !reflect.DeepEqual(reopened.Manifest(), result.Manifest) {
		t.Fatal("reconciled paste did not persist")
	}
	assertPasteWriterText(t, reopened, copied.Path)
}

func TestPasteWithWriterRetainsFilesWhenOutcomeUncertain(t *testing.T) {
	writeErr := fs.ErrPermission
	for _, test := range []struct {
		name  string
		write replaceFile
	}{
		{
			// A failed publish can leave bytes that match neither manifest version.
			name: "unknown manifest contents",
			write: func(root *os.Root, name string, _ []byte, mode fs.FileMode) error {
				return errors.Join(atomicWrite(root, name, []byte("external edit"), mode), writeErr)
			},
		},
		{
			name: "unreadable manifest",
			write: func(root *os.Root, name string, _ []byte, _ fs.FileMode) error {
				return errors.Join(root.Remove(name), writeErr)
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			book, folder := newPasteWriterFixture(t)
			captured := capturePasteWriterSnapshot(t, book)
			before := book.Manifest()
			filesBefore := pasteWriterContentNames(t, folder)
			err := failedPasteWithWriter(t, book, before, test.write)
			if !errors.Is(err, ErrPasteOutcomeUncertain) || !errors.Is(err, writeErr) {
				t.Fatalf("expected an uncertain paste failure, got %v", err)
			}
			assertPasteOutcomeUncertain(t, book, folder, before, filesBefore)
			assertPasteWriterSnapshot(t, book, captured)
		})
	}
}

func newPasteWriterFixture(t *testing.T) (*Project, string) {
	t.Helper()
	parent := t.TempDir()
	book, err := Create(t.Context(), parent, pasteWriterTitle, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		closeErr := book.Close()
		if closeErr != nil {
			t.Error(closeErr)
		}
	})
	err = book.root.WriteFile(filepath.FromSlash(starterChapter), []byte(pasteWriterText), 0o600)
	if err != nil {
		t.Fatal(err)
	}

	return book, filepath.Join(parent, pasteWriterTitle)
}

func failedPasteWithWriter(t *testing.T, book *Project, before Manifest, write replaceFile) error {
	t.Helper()
	result, err := book.pasteWithWriter(
		t.Context(),
		BlockPaste{Addresses: [][]int{{0}}},
		before.LastSaved,
		write,
	)
	if len(result.Addresses) != 0 || len(result.Manifest.Manuscript) != 0 {
		t.Fatalf("failed paste returned a result: %+v", result)
	}

	return err
}

func assertPasteOutcomeUncertain(
	t *testing.T, book *Project, folder string, before Manifest, filesBefore []string,
) {
	t.Helper()
	if !reflect.DeepEqual(book.Manifest(), before) {
		t.Fatal("uncertain paste changed the in-memory manifest")
	}
	created := newPasteWriterContent(t, filesBefore, pasteWriterContentNames(t, folder))
	content, err := os.ReadFile(filepath.Join(folder, contentDirectory, created))
	if err != nil || string(content) != pasteWriterText {
		t.Fatalf("pasted file %q was not retained: %q, %v", created, content, err)
	}
}

func capturePasteWriterSnapshot(t *testing.T, book *Project) BlockSnapshot {
	t.Helper()
	snapshot, err := book.CaptureBlocks(t.Context(), BlockSelection{Addresses: [][]int{{0}}})
	if err != nil {
		t.Fatal(err)
	}

	return snapshot
}

func openPasteWriterProject(t *testing.T, folder string) *Project {
	t.Helper()
	book, err := Open(t.Context(), folder)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		closeErr := book.Close()
		if closeErr != nil {
			t.Error(closeErr)
		}
	})

	return book
}

func assertPasteWriterText(t *testing.T, book *Project, name string) {
	t.Helper()
	content, err := book.ReadMarkdown(t.Context(), name)
	if err != nil || content != pasteWriterText {
		t.Fatalf("pasted text %q: %q, %v", name, content, err)
	}
}

func assertPasteWriterSnapshot(t *testing.T, book *Project, expected BlockSnapshot) {
	t.Helper()
	snapshot, err := book.currentCopySnapshot()
	if err != nil {
		t.Fatalf("failed paste discarded its snapshot: %v", err)
	}
	if !reflect.DeepEqual(*snapshot, expected) {
		t.Fatal("paste changed the captured snapshot")
	}
}

func pasteWriterContentNames(t *testing.T, folder string) []string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(folder, contentDirectory))
	if err != nil {
		t.Fatal(err)
	}
	names := make([]string, len(entries))
	for index, entry := range entries {
		names[index] = entry.Name()
	}

	return names
}

func newPasteWriterContent(t *testing.T, before, after []string) string {
	t.Helper()
	created := make([]string, 0, 1)
	for _, name := range after {
		if !slices.Contains(before, name) {
			created = append(created, name)
		}
	}
	if len(created) != 1 {
		t.Fatalf("unexpected created content files: %v -> %v", before, after)
	}

	return created[0]
}
