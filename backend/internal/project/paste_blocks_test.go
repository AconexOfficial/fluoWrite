package project_test

import (
	"errors"
	"fluowrite/backend/internal/project"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

const pastedText = "pasted text"

func TestPasteBlocksCopiesSiblingsAboveDestinationInOrder(t *testing.T) {
	book, folder := newBlockFixture(t)
	addBlockForTest(t, book, project.BlockCreation{Type: project.GroupBlock, Title: partTitle}, []int{1})
	addBlockForTest(t, book, project.BlockCreation{
		Type: project.MarkdownBlock, Anchor: []int{1},
	}, []int{1, 0})
	addBlockForTest(t, book, project.BlockCreation{
		Type: project.GroupBlock, Title: "Nested", Anchor: []int{1},
	}, []int{1, 1})
	addBlockForTest(t, book, project.BlockCreation{
		Type: project.MarkdownBlock, Anchor: []int{1, 1},
	}, []int{1, 1, 0})
	addBlockForTest(t, book, project.BlockCreation{Type: project.GroupBlock, Title: "Destination"}, []int{2})
	addBlockForTest(t, book, project.BlockCreation{
		Type: project.MarkdownBlock, Anchor: []int{2},
	}, []int{2, 0})
	before := book.Manifest()
	writeFixture(t, folder, before.Manuscript[0].Path, "opening")
	writeFixture(t, folder, before.Manuscript[1].Children[0].Path, "chapter")
	writeFixture(t, folder, before.Manuscript[1].Children[1].Children[0].Path, "nested")
	captured, err := book.CaptureBlocks(t.Context(), project.BlockSelection{
		Addresses: [][]int{{1}, {0}},
	})
	if err != nil {
		t.Fatal(err)
	}

	pasted, err := book.PasteBlocks(t.Context(), project.BlockPaste{
		Addresses: [][]int{{2, 0}, {2}},
	}, before.LastSaved)
	if err != nil {
		t.Fatal(err)
	}
	assertAddresses(t, pasted.Addresses, [][]int{{2}, {3}})
	if len(pasted.Manifest.Manuscript) != 5 {
		t.Fatalf("unexpected pasted manuscript: %+v", pasted.Manifest.Manuscript)
	}
	if !reflect.DeepEqual(pasted.Manifest.Manuscript[0], before.Manuscript[0]) ||
		!reflect.DeepEqual(pasted.Manifest.Manuscript[1], before.Manuscript[1]) ||
		!reflect.DeepEqual(pasted.Manifest.Manuscript[4], before.Manuscript[2]) {
		t.Fatal("paste changed the source blocks or destination position")
	}
	assertPastedCopy(t, book, before.Manuscript[0], pasted.Manifest.Manuscript[2])
	assertPastedCopy(t, book, before.Manuscript[1], pasted.Manifest.Manuscript[3])
	assertUniqueCanonicalIDs(t, pasted.Manifest.Manuscript)
	assertCapturedSnapshot(t, book, captured)

	reopened := openFixture(t, folder)
	if !reflect.DeepEqual(reopened.Manifest(), pasted.Manifest) {
		t.Fatal("pasted manuscript did not persist")
	}
}

func TestPasteBlocksRepeatsCapturedSnapshot(t *testing.T) {
	book, folder := newBlockFixture(t)
	sourcePath := book.Manifest().Manuscript[0].Path
	writeFixture(t, folder, sourcePath, pastedText)
	captured, err := book.CaptureBlocks(t.Context(), project.BlockSelection{
		Addresses: [][]int{{0}},
	})
	if err != nil {
		t.Fatal(err)
	}
	first, err := book.PasteBlocks(t.Context(), project.BlockPaste{
		Addresses: [][]int{{0}},
	}, book.Manifest().LastSaved)
	if err != nil {
		t.Fatal(err)
	}
	second, err := book.PasteBlocks(t.Context(), project.BlockPaste{
		Addresses: [][]int{{1}},
	}, first.Manifest.LastSaved)
	if err != nil {
		t.Fatal(err)
	}
	assertAddresses(t, first.Addresses, [][]int{{0}})
	assertAddresses(t, second.Addresses, [][]int{{1}})
	if len(second.Manifest.Manuscript) != 3 {
		t.Fatalf("unexpected repeat paste result: %+v", second.Manifest.Manuscript)
	}
	assertUniqueCanonicalIDs(t, second.Manifest.Manuscript)
	if second.Manifest.Manuscript[2].Path != sourcePath {
		t.Fatal("repeat paste moved the source block")
	}
	for index, block := range second.Manifest.Manuscript[:2] {
		assertCapturedTextFile(t, book, block, sourcePath, index)
	}
	assertCapturedSnapshot(t, book, captured)
}

func TestPasteBlocksAboveNestedDestination(t *testing.T) {
	book, folder := newBlockFixture(t)
	addBlockForTest(t, book, project.BlockCreation{
		Type: project.GroupBlock, Title: "Holder",
	}, []int{1})
	addBlockForTest(t, book, project.BlockCreation{
		Type: project.MarkdownBlock, Anchor: []int{1},
	}, []int{1, 0})
	before := book.Manifest()
	writeFixture(t, folder, before.Manuscript[0].Path, "source")
	captured, err := book.CaptureBlocks(t.Context(), project.BlockSelection{
		Addresses: [][]int{{0}},
	})
	if err != nil {
		t.Fatal(err)
	}
	pasted, err := book.PasteBlocks(t.Context(), project.BlockPaste{
		Addresses: [][]int{{1, 0}},
	}, before.LastSaved)
	if err != nil {
		t.Fatal(err)
	}
	assertAddresses(t, pasted.Addresses, [][]int{{1, 0}})
	holder := pasted.Manifest.Manuscript[1]
	if len(holder.Children) != 2 ||
		!reflect.DeepEqual(holder.Children[1], before.Manuscript[1].Children[0]) {
		t.Fatalf("nested paste changed the destination group: %+v", holder)
	}
	assertPastedCopy(t, book, before.Manuscript[0], holder.Children[0])
	assertCapturedSnapshot(t, book, captured)
}

func TestPasteBlocksUsesCapturedContentWithoutTouchingSource(t *testing.T) {
	book, folder := newBlockFixture(t)
	sourcePath := book.Manifest().Manuscript[0].Path
	writeFixture(t, folder, sourcePath, "copied")
	captured, err := book.CaptureBlocks(t.Context(), project.BlockSelection{
		Addresses: [][]int{{0}},
	})
	if err != nil {
		t.Fatal(err)
	}
	writeFixture(t, folder, sourcePath, "changed after capture")
	pasted, err := book.PasteBlocks(t.Context(), project.BlockPaste{
		Addresses: [][]int{{0}},
	}, book.Manifest().LastSaved)
	if err != nil {
		t.Fatal(err)
	}
	copied := pasted.Manifest.Manuscript[0]
	copiedText, err := book.ReadMarkdown(t.Context(), copied.Path)
	if err != nil || copiedText != "copied" {
		t.Fatalf("paste did not use captured contents: %q, %v", copiedText, err)
	}
	sourceText, err := book.ReadMarkdown(t.Context(), sourcePath)
	if err != nil || sourceText != "changed after capture" {
		t.Fatalf("paste changed the source contents: %q, %v", sourceText, err)
	}
	assertCapturedSnapshot(t, book, captured)
}

func TestPasteBlocksRequiresSnapshotAndSelection(t *testing.T) {
	book, folder := newBlockFixture(t)
	filesBefore := contentNames(t, folder)
	_, err := book.PasteBlocks(t.Context(), project.BlockPaste{Addresses: [][]int{{0}}}, book.Manifest().LastSaved)
	if !errors.Is(err, project.ErrNoCopiedBlocks) {
		t.Fatalf("expected no copied blocks, got %v", err)
	}
	_, err = book.CaptureBlocks(t.Context(), project.BlockSelection{Addresses: [][]int{{0}}})
	if err != nil {
		t.Fatal(err)
	}
	_, err = book.PasteBlocks(t.Context(), project.BlockPaste{}, book.Manifest().LastSaved)
	if err == nil {
		t.Fatal("accepted paste without a selected row")
	}
	if !slices.Equal(contentNames(t, folder), filesBefore) {
		t.Fatal("invalid paste created content files")
	}
}

func TestPasteBlocksRejectsNonSiblingDestination(t *testing.T) {
	book, folder := newBlockFixture(t)
	addBlockForTest(t, book, project.BlockCreation{Type: project.GroupBlock, Title: partTitle}, []int{1})
	addBlockForTest(t, book, project.BlockCreation{
		Type: project.MarkdownBlock, Anchor: []int{1},
	}, []int{1, 0})
	captured, err := book.CaptureBlocks(t.Context(), project.BlockSelection{
		Addresses: [][]int{{0}},
	})
	if err != nil {
		t.Fatal(err)
	}
	before := book.Manifest()
	filesBefore := contentNames(t, folder)
	_, err = book.PasteBlocks(t.Context(), project.BlockPaste{
		Addresses: [][]int{{0}, {1, 0}},
	}, before.LastSaved)
	siblingError, isSibling := errors.AsType[project.SiblingSelectionError](err)
	if !isSibling || !siblingError.InvalidSibling {
		t.Fatalf("expected a typed destination sibling error, got %v", err)
	}
	if reflect.TypeOf(err) != reflect.TypeFor[project.SiblingSelectionError]() {
		t.Fatalf("destination diagnostic must reach the Wails bridge directly: %v", err)
	}
	if !reflect.DeepEqual(book.Manifest(), before) {
		t.Fatal("invalid destination changed the manifest")
	}
	if !slices.Equal(contentNames(t, folder), filesBefore) {
		t.Fatal("invalid destination created content files")
	}
	assertCapturedSnapshot(t, book, captured)
}

func TestPasteBlocksCleansUpWhenManifestSaveFails(t *testing.T) {
	book, folder := newBlockFixture(t)
	sourcePath := book.Manifest().Manuscript[0].Path
	writeFixture(t, folder, sourcePath, pastedText)
	captured, err := book.CaptureBlocks(t.Context(), project.BlockSelection{
		Addresses: [][]int{{0}},
	})
	if err != nil {
		t.Fatal(err)
	}
	before := book.Manifest()
	filesBefore := contentNames(t, folder)
	manifestPath := filepath.Join(folder, "project.yaml")
	original, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	appendExternalEdit(t, manifestPath)

	_, err = book.PasteBlocks(t.Context(), project.BlockPaste{
		Addresses: [][]int{{0}},
	}, before.LastSaved)
	assertPasteFailureCleaned(t, book, folder, err, before, captured, filesBefore)

	restoreManifest(t, manifestPath, original)
	pasted, err := book.PasteBlocks(t.Context(), project.BlockPaste{
		Addresses: [][]int{{0}},
	}, before.LastSaved)
	assertPasteRetry(t, book, before, sourcePath, pasted, err)
}

func TestPasteBlocksRejectsExceedingNestingDepthBeforeWriting(t *testing.T) {
	book, folder := newBlockFixture(t)
	address := []int{1}
	addBlockForTest(t, book, project.BlockCreation{
		Type: project.GroupBlock, Title: "L1", Anchor: []int{0},
	}, address)
	for depth := 2; depth <= 31; depth++ {
		anchor := slices.Clone(address)
		address = append(address, 0)
		addBlockForTest(t, book, project.BlockCreation{
			Type: project.GroupBlock, Title: fmt.Sprintf("L%d", depth), Anchor: anchor,
		}, address)
	}
	textAddress := append(slices.Clone(address), 0)
	addBlockForTest(t, book, project.BlockCreation{
		Type: project.MarkdownBlock, Anchor: address,
	}, textAddress)
	before := book.Manifest()
	filesBefore := contentNames(t, folder)
	captured, err := book.CaptureBlocks(t.Context(), project.BlockSelection{
		Addresses: [][]int{{1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = book.PasteBlocks(t.Context(), project.BlockPaste{
		Addresses: [][]int{{1, 0}},
	}, before.LastSaved)
	if err == nil || !strings.Contains(err.Error(), "nesting depth") {
		t.Fatalf("expected a nesting depth failure, got %v", err)
	}
	if !reflect.DeepEqual(book.Manifest(), before) {
		t.Fatal("depth failure changed the manifest")
	}
	if !slices.Equal(contentNames(t, folder), filesBefore) {
		t.Fatal("depth failure created content files")
	}
	assertCapturedSnapshot(t, book, captured)
}

func assertPastedCopy(t *testing.T, book *project.Project, source, copied project.Block) {
	t.Helper()

	assertCopyMetadata(t, source, copied)
	if source.Type == project.GroupBlock {
		assertPastedGroup(t, book, source, copied)

		return
	}
	assertPastedText(t, book, source, copied)
}

func assertCopyMetadata(t *testing.T, source, copied project.Block) {
	t.Helper()

	if source.ID == copied.ID || source.Type != copied.Type || source.Title != copied.Title {
		t.Fatalf("unexpected copy metadata: %+v -> %+v", source, copied)
	}
}

func assertPastedGroup(t *testing.T, book *project.Project, source, copied project.Block) {
	t.Helper()

	if len(source.Children) != len(copied.Children) {
		t.Fatalf("copy lost children: %+v -> %+v", source, copied)
	}
	for index := range source.Children {
		assertPastedCopy(t, book, source.Children[index], copied.Children[index])
	}
}

func assertPastedText(t *testing.T, book *project.Project, source, copied project.Block) {
	t.Helper()

	if source.Path == copied.Path || source.Export == nil || copied.Export == nil ||
		*source.Export != *copied.Export {
		t.Fatalf("copy lost Text metadata: %+v -> %+v", source, copied)
	}
	sourceText, err := book.ReadMarkdown(t.Context(), source.Path)
	if err != nil {
		t.Fatal(err)
	}
	copiedText, err := book.ReadMarkdown(t.Context(), copied.Path)
	if err != nil || copiedText != sourceText {
		t.Fatalf("copy lost Text contents: %q -> %q, %v", sourceText, copiedText, err)
	}
}

func assertCapturedTextFile(
	t *testing.T, book *project.Project, block project.Block, sourcePath string, index int,
) {
	t.Helper()

	content, err := book.ReadMarkdown(t.Context(), block.Path)
	if err != nil || content != pastedText || block.Path == sourcePath {
		t.Fatalf("repeat paste %d lost captured contents: %q, %v", index, content, err)
	}
}

func assertPasteFailureCleaned(
	t *testing.T,
	book *project.Project,
	folder string,
	err error,
	before project.Manifest,
	captured project.BlockSnapshot,
	filesBefore []string,
) {
	t.Helper()

	if err == nil || !strings.Contains(err.Error(), "changed outside") {
		t.Fatalf("expected an external edit failure, got %v", err)
	}
	if !reflect.DeepEqual(book.Manifest(), before) {
		t.Fatal("failed paste changed the in-memory manifest")
	}
	if !slices.Equal(contentNames(t, folder), filesBefore) {
		t.Fatal("failed paste left created content files behind")
	}
	assertCapturedSnapshot(t, book, captured)
}

func restoreManifest(t *testing.T, manifestPath string, original []byte) {
	t.Helper()

	file, err := os.OpenFile(manifestPath, os.O_WRONLY|os.O_TRUNC, 0)
	if err != nil {
		t.Fatal(err)
	}
	_, err = file.Write(original)
	err = errors.Join(err, file.Close())
	if err != nil {
		t.Fatal(err)
	}
}

func assertPasteRetry(
	t *testing.T,
	book *project.Project,
	before project.Manifest,
	sourcePath string,
	pasted project.BlockPasteResult,
	err error,
) {
	t.Helper()

	if err != nil {
		t.Fatalf("retry paste: %v", err)
	}
	assertAddresses(t, pasted.Addresses, [][]int{{0}})
	copied := pasted.Manifest.Manuscript[0]
	if copied.ID == before.Manuscript[0].ID || copied.Path == sourcePath {
		t.Fatal("retry reused source metadata")
	}
	content, err := book.ReadMarkdown(t.Context(), copied.Path)
	if err != nil || content != pastedText {
		t.Fatalf("retry lost captured contents: %q, %v", content, err)
	}
}

func assertAddresses(t *testing.T, actual, expected [][]int) {
	t.Helper()

	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("unexpected addresses: got %v, want %v", actual, expected)
	}
}

func contentNames(t *testing.T, folder string) []string {
	t.Helper()

	entries, err := os.ReadDir(filepath.Join(folder, "content"))
	if err != nil {
		t.Fatal(err)
	}
	names := make([]string, len(entries))
	for index, entry := range entries {
		names[index] = entry.Name()
	}

	return names
}
