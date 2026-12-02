package project_test

import (
	"context"
	"errors"
	"fluowrite/backend/internal/project"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	partTitle    = "Part"
	wrapperTitle = "Wrapper"
	chapterName  = "Chapter"
	textOnePath  = "content/Text 1.md"
	textTwoPath  = "content/Text 2.md"
)

const singleChapter = manifestHeader + `manuscript:
  - id: ` + starterBlockID + `
    type: markdown
    path: content/Dummy.md
    export: true
`

func TestOpenAndReadMarkdown(t *testing.T) {
	folder := projectFixture(t)
	const markdown = "# Chapter\r\n\r\nA cloud on the horizon.\r\n"
	writeFixture(t, folder, "content/Dummy.md", markdown)
	writeFixture(t, folder, "content/notes.md", "# Notes")

	book := openFixture(t, folder)
	snapshot := book.Manifest()
	*snapshot.Manuscript[0].Export = false
	if !*book.Manifest().Manuscript[0].Export {
		t.Fatal("a caller changed the loaded manifest")
	}

	got, err := book.ReadMarkdown(t.Context(), "content/Dummy.md")
	if err != nil || got != markdown {
		t.Fatalf("read listed chapter: got %q, %v", got, err)
	}
	for _, name := range []string{"content/notes.md", "../Dummy.md", "content/./Dummy.md"} {
		assertUnreadable(t, book, name)
	}
	canceled, cancel := context.WithCancel(t.Context())
	cancel()
	_, err = book.ReadMarkdown(canceled, "content/Dummy.md")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("read canceled: got %v", err)
	}
}

func assertUnreadable(t *testing.T, book *project.Project, name string) {
	t.Helper()
	_, err := book.ReadMarkdown(t.Context(), name)
	if err == nil {
		t.Errorf("read file outside the manuscript: %q", name)
	}
}

func openFixture(t *testing.T, folder string) *project.Project {
	t.Helper()
	book, err := project.Open(t.Context(), folder)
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

func TestOpenRejectsMissingChapter(t *testing.T) {
	folder := projectFixture(t)
	_, err := project.Open(t.Context(), folder)
	if !errors.Is(err, os.ErrNotExist) || !strings.Contains(err.Error(), "Dummy.md") {
		t.Fatalf("expected missing chapter error, got %v", err)
	}
}

func TestOpenRejectsVersionOneWithoutWriting(t *testing.T) {
	folder := projectFixture(t)
	versionOne := strings.Replace(singleChapter, "version: 2", "version: 1", 1)
	writeFixture(t, folder, "project.yaml", versionOne)
	writeFixture(t, folder, "content/Dummy.md", "draft")

	_, err := project.Open(t.Context(), folder)
	if err == nil || !strings.Contains(err.Error(), "unsupported project manifest version") {
		t.Fatalf("expected an unsupported version error, got %v", err)
	}
	data, readErr := os.ReadFile(filepath.Join(folder, "project.yaml"))
	if readErr != nil || string(data) != versionOne {
		t.Fatalf("opening a version one project changed its manifest: %q, %v", data, readErr)
	}
}

func TestOpenRejectsChapterLink(t *testing.T) {
	folder := projectFixture(t)
	outside := t.TempDir()
	writeFixture(t, outside, "outside.md", "outside")
	err := os.Symlink(filepath.Join(outside, "outside.md"), filepath.Join(folder, "content", "Dummy.md"))
	if err != nil {
		t.Skipf("symlink creation unavailable: %v", err)
	}
	_, err = project.Open(t.Context(), folder)
	if err == nil {
		t.Fatal("opened project whose chapter points outside the project")
	}
}

func assertUniqueCanonicalIDs(t *testing.T, blocks []project.Block) {
	t.Helper()
	seen := make(map[string]struct{})
	assertBlockIDs(t, blocks, seen)
}

func assertBlockIDs(t *testing.T, blocks []project.Block, seen map[string]struct{}) {
	t.Helper()
	for _, block := range blocks {
		if !project.ValidBlockIDForTest(block.ID) {
			t.Errorf("non-canonical block ID %q", block.ID)
		}
		if _, exists := seen[block.ID]; exists {
			t.Errorf("duplicate block ID %q", block.ID)
		}
		seen[block.ID] = struct{}{}
		assertBlockIDs(t, block.Children, seen)
	}
}

func projectFixture(t *testing.T) string {
	t.Helper()
	folder := t.TempDir()
	err := os.Mkdir(filepath.Join(folder, "content"), 0o750)
	if err != nil {
		t.Fatal(err)
	}
	writeFixture(t, folder, "project.yaml", singleChapter)

	return folder
}

func writeFixture(t *testing.T, folder, name, content string) {
	t.Helper()
	err := os.WriteFile(filepath.Join(folder, filepath.FromSlash(name)), []byte(content), 0o600)
	if err != nil {
		t.Fatal(err)
	}
}
