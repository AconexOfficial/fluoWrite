package project_test

import (
	"errors"
	"fluowrite/backend/internal/project"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

const (
	testLegacyName        = "Legacy"
	testExplicitName      = "Explicit"
	testControlNameError  = "control characters"
	testLongNameError     = "exceeds 255 characters"
	testConflictNameError = "cannot combine title with displayName"
)

func TestAddBlockStoresExplicitDisplayNames(t *testing.T) {
	book, folder := newBlockFixture(t)
	addBlockForTest(t, book, project.BlockCreation{
		Type: project.GroupBlock, DisplayName: new(" Chapter "),
	}, []int{1})
	addBlockForTest(t, book, project.BlockCreation{
		Type: project.MarkdownBlock, DisplayName: new(" Opening Scene "),
	}, []int{2})
	addBlockForTest(t, book, project.BlockCreation{
		Type: project.MarkdownBlock, DisplayName: new(""),
	}, []int{3})
	addBlockForTest(t, book, project.BlockCreation{
		Type: project.GroupBlock, DisplayName: new("   "),
	}, []int{4})

	reopened := openFixture(t, folder)
	blocks := reopened.Manifest().Manuscript
	want := []struct {
		title string
		path  string
	}{
		{chapterName, ""},
		{"Opening Scene", textOnePath},
		{" ", textTwoPath},
		{" ", ""},
	}
	if len(blocks) != len(want)+1 {
		t.Fatalf("unexpected root count after reopen: %+v", blocks)
	}
	for index, expected := range want {
		block := blocks[index+1]
		if block.Title != expected.title || block.Path != expected.path {
			t.Fatalf(
				"block %d: got name %q path %q, want %q and %q",
				index+1, block.Title, block.Path, expected.title, expected.path,
			)
		}
	}
	for _, filePath := range []string{textOnePath, textTwoPath} {
		assertEmptyMarkdown(t, reopened, filePath)
	}
}

func assertEmptyMarkdown(t *testing.T, book *project.Project, filePath string) {
	t.Helper()
	text, err := book.ReadMarkdown(t.Context(), filePath)
	if err != nil || text != "" {
		t.Fatalf("expected an empty persisted Text at %q, got %q, %v", filePath, text, err)
	}
}

func TestAddBlockKeepsLegacyNameDefaults(t *testing.T) {
	book, folder := newBlockFixture(t)
	addBlockForTest(t, book, project.BlockCreation{Type: project.GroupBlock, Title: "   "}, []int{1})
	addBlockForTest(t, book, project.BlockCreation{Type: project.MarkdownBlock}, []int{2})

	blocks := openFixture(t, folder).Manifest().Manuscript
	if blocks[1].Title != "Group 1" {
		t.Fatalf("legacy blank Group name became %q", blocks[1].Title)
	}
	if blocks[2].Title != "" || blocks[2].Path != textOnePath {
		t.Fatalf("legacy Text defaults changed: %+v", blocks[2])
	}
}

func TestAddBlockRejectsInvalidExplicitNamesBeforeWriting(t *testing.T) {
	tooLong := strings.Repeat("x", 256)
	tests := []struct {
		name    string
		request project.BlockCreation
		want    string
	}{
		{
			name: "control in Group name",
			request: project.BlockCreation{
				Type: project.GroupBlock, DisplayName: new("Bad\nName"),
			},
			want: testControlNameError,
		},
		{
			name: "control in Text name",
			request: project.BlockCreation{
				Type: project.MarkdownBlock, DisplayName: new("Bad\tName"),
			},
			want: testControlNameError,
		},
		{
			name: "long Group name",
			request: project.BlockCreation{
				Type: project.GroupBlock, DisplayName: new(tooLong),
			},
			want: testLongNameError,
		},
		{
			name: "long Text name",
			request: project.BlockCreation{
				Type: project.MarkdownBlock, DisplayName: new(tooLong),
			},
			want: testLongNameError,
		},
		{
			name: "conflicting Group name",
			request: project.BlockCreation{
				Type: project.GroupBlock, Title: testLegacyName, DisplayName: new(testExplicitName),
			},
			want: testConflictNameError,
		},
		{
			name: "conflicting Text name",
			request: project.BlockCreation{
				Type: project.MarkdownBlock, Title: testLegacyName, DisplayName: new(testExplicitName),
			},
			want: testConflictNameError,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assertAddBlockRejected(t, test.request, test.want)
		})
	}
}

func assertAddBlockRejected(t *testing.T, request project.BlockCreation, want string) {
	t.Helper()
	book, folder := newBlockFixture(t)
	before := book.Manifest()
	_, err := book.AddBlock(t.Context(), request, time.Now())
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("expected %q, got %v", want, err)
	}
	if !reflect.DeepEqual(before, book.Manifest()) {
		t.Fatal("rejected creation changed the outline")
	}
	_, statErr := os.Stat(filepath.Join(folder, filepath.FromSlash(textOnePath)))
	if !errors.Is(statErr, fs.ErrNotExist) {
		t.Fatalf("rejected creation left a file behind: %v", statErr)
	}
}

func TestAddBlockRollsBackExplicitlyNamedTextWhenManifestWriteFails(t *testing.T) {
	book, folder := newBlockFixture(t)
	rejectWrite := func(*os.Root, string, []byte, fs.FileMode) error { return fs.ErrPermission }
	request := project.BlockCreation{
		Type: project.MarkdownBlock, DisplayName: new("Chapter One"),
	}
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

func TestGroupBlocksStoresExplicitDisplayName(t *testing.T) {
	book, folder := newBlockFixture(t)
	addBlockForTest(t, book, project.BlockCreation{Type: project.MarkdownBlock}, []int{1})
	addBlockForTest(t, book, project.BlockCreation{Type: project.MarkdownBlock}, []int{2})
	before := book.Manifest().Manuscript
	request := project.BlockGrouping{
		DisplayName: new(" Wrapper "), Addresses: [][]int{{1}, {2}},
	}
	result, err := book.GroupBlocks(t.Context(), request, time.Now())
	if err != nil || !slices.Equal(result.Address, []int{1}) {
		t.Fatalf("expected wrapper at [1], got %v, %v", result.Address, err)
	}

	wrapped := openFixture(t, folder).Manifest().Manuscript
	if len(wrapped) != 2 || wrapped[1].Title != "Wrapper" {
		t.Fatalf("unexpected persisted wrapper: %+v", wrapped)
	}
	if !reflect.DeepEqual(wrapped[1].Children, before[1:]) {
		t.Fatalf("grouped children changed: %+v", wrapped[1].Children)
	}
}

func TestGroupBlocksKeepsExplicitBlankName(t *testing.T) {
	book, folder := newBlockFixture(t)
	addBlockForTest(t, book, project.BlockCreation{Type: project.MarkdownBlock}, []int{1})
	addBlockForTest(t, book, project.BlockCreation{Type: project.MarkdownBlock}, []int{2})
	before := book.Manifest().Manuscript
	request := project.BlockGrouping{
		DisplayName: new("   "), Addresses: [][]int{{1}, {2}},
	}
	result, err := book.GroupBlocks(t.Context(), request, time.Now())
	if err != nil || !slices.Equal(result.Address, []int{1}) {
		t.Fatalf("expected wrapper at [1], got %v, %v", result.Address, err)
	}

	blocks := openFixture(t, folder).Manifest().Manuscript
	if blocks[1].Title != " " || !reflect.DeepEqual(blocks[1].Children, before[1:]) {
		t.Fatalf("explicit blank Group changed its name or children: %+v", blocks[1])
	}
}

func TestGroupBlocksRejectsInvalidExplicitNames(t *testing.T) {
	tooLong := strings.Repeat("x", 256)
	tests := []struct {
		name    string
		request project.BlockGrouping
		want    string
	}{
		{
			name: "conflicting name",
			request: project.BlockGrouping{
				Title: testLegacyName, DisplayName: new(testExplicitName),
			},
			want: testConflictNameError,
		},
		{
			name: "control in name",
			request: project.BlockGrouping{
				DisplayName: new("Bad\nName"),
			},
			want: testControlNameError,
		},
		{
			name: "long name",
			request: project.BlockGrouping{
				DisplayName: new(tooLong),
			},
			want: testLongNameError,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assertGroupBlocksRejected(t, test.request, test.want)
		})
	}
}

func assertGroupBlocksRejected(t *testing.T, request project.BlockGrouping, want string) {
	t.Helper()
	book, _ := newBlockFixture(t)
	addBlockForTest(t, book, project.BlockCreation{Type: project.MarkdownBlock}, []int{1})
	before := book.Manifest()
	request.Addresses = [][]int{{1}}
	_, err := book.GroupBlocks(t.Context(), request, time.Now())
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("expected %q, got %v", want, err)
	}
	if !reflect.DeepEqual(before, book.Manifest()) {
		t.Fatal("rejected grouping changed the outline")
	}
}
