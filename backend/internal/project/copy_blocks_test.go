package project_test

import (
	"encoding/json"
	"errors"
	"fluowrite/backend/internal/project"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const (
	nestedText       = "nested"
	changedText      = "Changed"
	renamedAfterCopy = "Renamed after copy"
)

func TestCaptureBlocksCapturesSelectedSiblingsInManuscriptOrder(t *testing.T) {
	book, folder := newBlockFixture(t)
	addBlockForTest(t, book, project.BlockCreation{Type: project.GroupBlock, Title: partTitle}, []int{1})
	addBlockForTest(t, book, project.BlockCreation{
		Type: project.MarkdownBlock, Anchor: []int{1},
	}, []int{1, 0})
	addBlockForTest(t, book, project.BlockCreation{Type: project.MarkdownBlock}, []int{2})
	manifest := book.Manifest()
	writeFixture(t, folder, manifest.Manuscript[0].Path, "opening")
	writeFixture(t, folder, manifest.Manuscript[1].Children[0].Path, nestedText)
	writeFixture(t, folder, manifest.Manuscript[2].Path, "closing")

	captured, err := book.CaptureBlocks(t.Context(), project.BlockSelection{
		Addresses: [][]int{{2}, {0}, {1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(captured.Blocks(), manifest.Manuscript) {
		t.Fatalf("captured blocks lost tree order:\n got: %+v\nwant: %+v", captured.Blocks(), manifest.Manuscript)
	}
	expected := map[string]string{
		manifest.Manuscript[0].Path:             "opening",
		manifest.Manuscript[1].Children[0].Path: nestedText,
		manifest.Manuscript[2].Path:             "closing",
	}
	if !reflect.DeepEqual(captured.Contents(), expected) {
		t.Fatalf("unexpected captured Markdown: %+v", captured.Contents())
	}
}

func TestCaptureBlocksDropsDuplicatesAndCoveredDescendantsBeforeSiblingCheck(t *testing.T) {
	book, folder := newBlockFixture(t)
	addBlockForTest(t, book, project.BlockCreation{Type: project.GroupBlock, Title: partTitle}, []int{1})
	addBlockForTest(t, book, project.BlockCreation{
		Type: project.MarkdownBlock, Anchor: []int{1},
	}, []int{1, 0})
	addBlockForTest(t, book, project.BlockCreation{Type: project.MarkdownBlock}, []int{2})
	manifest := book.Manifest()
	writeFixture(t, folder, manifest.Manuscript[1].Children[0].Path, nestedText)
	writeFixture(t, folder, manifest.Manuscript[2].Path, "closing")

	captured, err := book.CaptureBlocks(t.Context(), project.BlockSelection{
		Addresses: [][]int{{1, 0}, {1}, {1}, {2}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(captured.Blocks()) != 2 || captured.Blocks()[0].ID != manifest.Manuscript[1].ID ||
		captured.Blocks()[1].ID != manifest.Manuscript[2].ID {
		t.Fatalf("covered descendants or duplicates changed the roots: %+v", captured.Blocks())
	}
	contents := captured.Contents()
	if len(contents) != 2 || contents[manifest.Manuscript[1].Children[0].Path] != nestedText {
		t.Fatalf("covered descendant contents were not captured: %+v", contents)
	}
}

func TestCaptureBlocksRejectsNonSiblingSelectionWithTypedDiagnostic(t *testing.T) {
	book, folder := newBlockFixture(t)
	addBlockForTest(t, book, project.BlockCreation{Type: project.GroupBlock, Title: partTitle}, []int{1})
	addBlockForTest(t, book, project.BlockCreation{
		Type: project.MarkdownBlock, Anchor: []int{1},
	}, []int{1, 0})
	manifest := book.Manifest()
	writeFixture(t, folder, manifest.Manuscript[1].Children[0].Path, nestedText)

	_, err := book.CaptureBlocks(t.Context(), project.BlockSelection{
		Addresses: [][]int{{0}, {1, 0}},
	})
	if err == nil {
		t.Fatal("accepted a non-sibling selection")
	}
	siblingError, isSibling := errors.AsType[project.SiblingSelectionError](
		fmt.Errorf("copy manuscript blocks: %w", err),
	)
	if !isSibling || !siblingError.InvalidSibling {
		t.Fatalf("expected a typed invalid sibling diagnostic, got %v", err)
	}
	data, marshalErr := json.Marshal(siblingError)
	if marshalErr != nil || string(data) != `{"invalidSibling":true}` {
		t.Fatalf("unexpected bridge diagnostic: %s, %v", data, marshalErr)
	}
	if _, exists := project.CapturedSnapshotForTest(book); exists {
		t.Fatal("an invalid capture stored a snapshot")
	}
}

func TestCaptureBlocksValidatesCoveredDescendants(t *testing.T) {
	book, _ := newBlockFixture(t)
	addBlockForTest(t, book, project.BlockCreation{Type: project.GroupBlock, Title: partTitle}, []int{1})
	before := book.Manifest()
	_, err := book.CaptureBlocks(t.Context(), project.BlockSelection{
		Addresses: [][]int{{1}, {1, 7}},
	})
	if err == nil {
		t.Fatal("accepted a stale covered descendant")
	}
	if _, isSibling := errors.AsType[project.SiblingSelectionError](err); isSibling {
		t.Fatal("a stale address must not be reported as a sibling conflict")
	}
	if !reflect.DeepEqual(book.Manifest(), before) {
		t.Fatal("an invalid capture changed the manifest")
	}
}

func TestCaptureBlocksRejectsInvalidSelectionSizes(t *testing.T) {
	book, _ := newBlockFixture(t)
	_, err := book.CaptureBlocks(t.Context(), project.BlockSelection{})
	if err == nil {
		t.Fatal("accepted an empty selection")
	}
	addresses := make([][]int, 4097)
	for index := range addresses {
		addresses[index] = []int{0}
	}
	_, err = book.CaptureBlocks(t.Context(), project.BlockSelection{Addresses: addresses})
	if err == nil {
		t.Fatal("accepted an oversized selection")
	}
	if _, exists := project.CapturedSnapshotForTest(book); exists {
		t.Fatal("an invalid selection stored a snapshot")
	}
}

func TestCaptureBlocksPreservesPreviousSnapshotOnFailure(t *testing.T) {
	book, folder := newBlockFixture(t)
	addBlockForTest(t, book, project.BlockCreation{Type: project.GroupBlock, Title: partTitle}, []int{1})
	addBlockForTest(t, book, project.BlockCreation{
		Type: project.MarkdownBlock, Anchor: []int{1},
	}, []int{1, 0})
	addBlockForTest(t, book, project.BlockCreation{Type: project.MarkdownBlock}, []int{2})
	manifest := book.Manifest()
	childPath := manifest.Manuscript[1].Children[0].Path
	writeFixture(t, folder, childPath, "kept")
	writeFixture(t, folder, manifest.Manuscript[2].Path, "second")
	first, err := book.CaptureBlocks(t.Context(), project.BlockSelection{
		Addresses: [][]int{{1}},
	})
	if err != nil {
		t.Fatal(err)
	}

	_, err = book.CaptureBlocks(t.Context(), project.BlockSelection{
		Addresses: [][]int{{0}, {1, 0}},
	})
	if err == nil {
		t.Fatal("accepted an invalid sibling selection")
	}
	assertCapturedSnapshot(t, book, first)

	_, err = book.CaptureBlocks(t.Context(), project.BlockSelection{
		Addresses: [][]int{{1}, {1, 9}},
	})
	if err == nil {
		t.Fatal("accepted a stale address")
	}
	assertCapturedSnapshot(t, book, first)

	err = os.Remove(filepath.Join(folder, filepath.FromSlash(childPath)))
	if err != nil {
		t.Fatal(err)
	}
	_, err = book.CaptureBlocks(t.Context(), project.BlockSelection{
		Addresses: [][]int{{1}},
	})
	if err == nil {
		t.Fatal("accepted a selection with unreadable Markdown")
	}
	assertCapturedSnapshot(t, book, first)

	second, err := book.CaptureBlocks(t.Context(), project.BlockSelection{
		Addresses: [][]int{{2}},
	})
	if err != nil {
		t.Fatal(err)
	}
	assertCapturedSnapshot(t, book, second)
}

func assertCapturedSnapshot(t *testing.T, book *project.Project, expected project.BlockSnapshot) {
	t.Helper()

	stored, exists := project.CapturedSnapshotForTest(book)
	if !exists || !reflect.DeepEqual(stored.Blocks(), expected.Blocks()) ||
		!reflect.DeepEqual(stored.Contents(), expected.Contents()) {
		t.Fatalf("failed capture replaced the previous snapshot: %+v", stored)
	}
}

func TestBlockSnapshotIsDetachedFromCallersAndProjectChanges(t *testing.T) {
	book, folder := newBlockFixture(t)
	addBlockForTest(t, book, project.BlockCreation{Type: project.GroupBlock, Title: partTitle}, []int{1})
	addBlockForTest(t, book, project.BlockCreation{
		Type: project.MarkdownBlock, Anchor: []int{1},
	}, []int{1, 0})
	addBlockForTest(t, book, project.BlockCreation{Type: project.MarkdownBlock}, []int{2})
	manifest := book.Manifest()
	child := manifest.Manuscript[1].Children[0]
	writeFixture(t, folder, manifest.Manuscript[0].Path, "opening")
	writeFixture(t, folder, child.Path, nestedText)
	writeFixture(t, folder, manifest.Manuscript[2].Path, "closing")
	captured, err := book.CaptureBlocks(t.Context(), project.BlockSelection{
		Addresses: [][]int{{0}, {1}, {2}},
	})
	if err != nil {
		t.Fatal(err)
	}

	blocks := captured.Blocks()
	blocks[0].Title = changedText
	blocks[1].Title = changedText
	blocks[1].Children[0].Title = changedText
	*blocks[1].Children[0].Export = false
	contents := captured.Contents()
	contents[child.Path] = changedText
	if !reflect.DeepEqual(captured.Blocks(), manifest.Manuscript) ||
		captured.Contents()[child.Path] != nestedText {
		t.Fatal("snapshot accessors exposed internal state")
	}

	title := renamedAfterCopy
	renamed, err := book.RenameBlock(t.Context(), project.BlockRename{
		ID: child.ID, Title: &title,
	}, manifest.LastSaved)
	if err != nil {
		t.Fatal(err)
	}
	if renamed.Manuscript[1].Children[0].Title != renamedAfterCopy {
		t.Fatal("rename did not update the live manifest")
	}
	assertCapturedSnapshot(t, book, captured)
	if captured.Blocks()[1].Children[0].Title == renamedAfterCopy {
		t.Fatal("a later project change reached the captured snapshot")
	}
}

func TestSnapshotContentsRejectsExcessMarkdown(t *testing.T) {
	book, folder := newBlockFixture(t)
	manifest := book.Manifest()
	path := manifest.Manuscript[0].Path
	writeFixture(t, folder, path, "12345")
	contents, err := project.SnapshotContentsWithLimitForTest(
		t.Context(), book, manifest.Manuscript, 5,
	)
	if err != nil || contents[path] != "12345" {
		t.Fatalf("capture at the exact limit failed: %v, %+v", err, contents)
	}
	_, err = project.SnapshotContentsWithLimitForTest(t.Context(), book, manifest.Manuscript, 4)
	if err == nil || !strings.Contains(err.Error(), "manuscript snapshot is too large") {
		t.Fatalf("expected the aggregate Markdown limit, got %v", err)
	}
}

func TestSiblingSelectionErrorSeparatesConflictsFromStaleAddresses(t *testing.T) {
	book, _ := newBlockFixture(t)
	addBlockForTest(t, book, project.BlockCreation{Type: project.GroupBlock, Title: partTitle}, []int{1})
	addBlockForTest(t, book, project.BlockCreation{
		Type: project.MarkdownBlock, Anchor: []int{1},
	}, []int{1, 0})

	_, err := book.CaptureBlocks(t.Context(), project.BlockSelection{
		Addresses: [][]int{{1, 0}, {0}},
	})
	siblingError, isSibling := errors.AsType[project.SiblingSelectionError](err)
	if !isSibling || !siblingError.InvalidSibling {
		t.Fatalf("expected a sibling conflict, got %v", err)
	}
	_, err = book.CaptureBlocks(t.Context(), project.BlockSelection{
		Addresses: [][]int{{0, 0}},
	})
	if err == nil {
		t.Fatal("accepted a stale address")
	}
	if _, isSibling := errors.AsType[project.SiblingSelectionError](err); isSibling {
		t.Fatalf("expected a plain stale-address failure, got %v", err)
	}
}
