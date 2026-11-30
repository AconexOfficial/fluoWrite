package project_test

import (
	"errors"
	"fluowrite/backend/internal/project"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestAddBlockPersistsInsertionOrder(t *testing.T) {
	book, folder := newBlockFixture(t)
	addBlockForTest(t, book, project.BlockCreation{Type: project.GroupBlock, Title: " Chapter "}, []int{1})
	addBlockForTest(t, book, project.BlockCreation{Type: project.MarkdownBlock, Anchor: []int{1}}, []int{1, 0})
	second := project.BlockCreation{Type: project.GroupBlock, Title: "Second", Anchor: []int{1, 0}}
	addBlockForTest(t, book, second, []int{1, 1})
	addBlockForTest(t, book, project.BlockCreation{Type: project.MarkdownBlock, Anchor: []int{0}}, []int{1})

	reopened := openFixture(t, folder)
	blocks := reopened.Manifest().Manuscript
	if len(blocks) != 3 || blocks[1].Path != "content/Text 2.md" || blocks[2].Title != "Chapter" {
		t.Fatalf("unexpected root order: %+v", blocks)
	}
	children := blocks[2].Children
	if len(children) != 2 || children[0].Path != "content/Text 1.md" || children[1].Title != "Second" {
		t.Fatalf("unexpected Group order: %+v", children)
	}
	text, err := reopened.ReadMarkdown(t.Context(), children[0].Path)
	if err != nil || text != "" || !*children[0].Export {
		t.Fatalf("expected an empty exported Text, got %q, %v", text, err)
	}
}

func TestAddBlockAssignsCanonicalUniqueIDs(t *testing.T) {
	book, _ := newBlockFixture(t)
	addBlockForTest(t, book, project.BlockCreation{Type: project.GroupBlock}, []int{1})
	addBlockForTest(t, book, project.BlockCreation{Type: project.MarkdownBlock, Anchor: []int{1}}, []int{1, 0})
	addBlockForTest(t, book, project.BlockCreation{Type: project.MarkdownBlock}, []int{2})
	_, err := book.GroupBlocks(t.Context(), project.BlockGrouping{
		Title: wrapperTitle, Addresses: [][]int{{2}},
	}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	assertUniqueCanonicalIDs(t, book.Manifest().Manuscript)
}

func TestAddBlockDoesNotOverwriteUnlistedText(t *testing.T) {
	book, folder := newBlockFixture(t)
	existing := filepath.Join(folder, "content", "Text 1.md")
	err := os.WriteFile(existing, []byte("existing"), 0o600)
	if err != nil {
		t.Fatal(err)
	}
	added := addBlockForTest(t, book, project.BlockCreation{Type: project.MarkdownBlock}, []int{1})
	if added.Manifest.Manuscript[1].Path != "content/Text 2.md" {
		t.Fatalf("unexpected path: %+v", added.Manifest.Manuscript[1])
	}
	data, err := os.ReadFile(existing)
	if err != nil || string(data) != "existing" {
		t.Fatalf("unlisted file changed: %q, %v", data, err)
	}
}

func TestAddBlockAfterNestedGroup(t *testing.T) {
	book, _ := newBlockFixture(t)
	addBlockForTest(t, book, project.BlockCreation{Type: project.GroupBlock, Title: "Outer"}, []int{1})
	nested := project.BlockCreation{Type: project.GroupBlock, Title: "Nested", Anchor: []int{1}}
	addBlockForTest(t, book, nested, []int{1, 0})
	request := project.BlockCreation{Type: project.MarkdownBlock, Anchor: []int{1, 0}, After: true}
	addBlockForTest(t, book, request, []int{1, 1})
	request = project.BlockCreation{Type: project.GroupBlock, Title: "After", Anchor: []int{1, 0}, After: true}
	addBlockForTest(t, book, request, []int{1, 1})
}

func TestAddBlockRollsBackWhenManifestWriteFails(t *testing.T) {
	book, folder := newBlockFixture(t)
	rejectWrite := func(*os.Root, string, []byte, fs.FileMode) error { return fs.ErrPermission }
	request := project.BlockCreation{Type: project.MarkdownBlock}
	_, err := project.AddBlockWithWriterForTest(t.Context(), book, request, time.Now(), rejectWrite)
	if !errors.Is(err, fs.ErrPermission) {
		t.Fatalf("expected manifest write failure, got %v", err)
	}
	if len(book.Manifest().Manuscript) != 1 {
		t.Fatal("failed addition changed the outline")
	}
	_, statErr := os.Stat(filepath.Join(folder, "content", "Text 1.md"))
	if !errors.Is(statErr, fs.ErrNotExist) {
		t.Fatalf("failed addition left a file behind: %v", statErr)
	}
	addBlockForTest(t, book, request, []int{1})
}

func TestAddBlockRejectsInvalidAnchorAndExternalChanges(t *testing.T) {
	book, folder := newBlockFixture(t)
	request := project.BlockCreation{Type: project.MarkdownBlock, Anchor: []int{0, 0}}
	_, err := book.AddBlock(t.Context(), request, time.Now())
	if err == nil || !strings.Contains(err.Error(), "text cannot contain manuscript blocks") {
		t.Fatalf("expected invalid anchor, got %v", err)
	}
	manifestPath := filepath.Join(folder, "project.yaml")
	file, err := os.OpenFile(manifestPath, os.O_WRONLY|os.O_APPEND, 0)
	if err != nil {
		t.Fatal(err)
	}
	_, err = file.WriteString("# External edit\n")
	err = errors.Join(err, file.Close())
	if err != nil {
		t.Fatal(err)
	}
	request.Anchor = nil
	_, err = book.AddBlock(t.Context(), request, time.Now())
	if err == nil || !strings.Contains(err.Error(), "changed outside") {
		t.Fatalf("expected external edit, got %v", err)
	}
}

func newBlockFixture(t *testing.T) (*project.Project, string) {
	t.Helper()
	parent := t.TempDir()
	book, err := project.Create(t.Context(), parent, "Manuscript", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		closeErr := book.Close()
		if closeErr != nil {
			t.Error(closeErr)
		}
	})

	return book, filepath.Join(parent, "Manuscript")
}

func addBlockForTest(
	t *testing.T, book *project.Project, request project.BlockCreation, address []int,
) project.BlockAddition {
	t.Helper()
	added, err := book.AddBlock(t.Context(), request, time.Now())
	if err != nil || !slices.Equal(added.Address, address) {
		t.Fatalf("expected addition at %v, got %v, %v", address, added.Address, err)
	}

	return added
}
