package project_test

import (
	"errors"
	"fluowrite/backend/internal/project"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

const chapterOneTitle = "Chapter One"

func TestRenameBlockByIDPreservesContentOrderAndReopens(t *testing.T) {
	book, folder := newBlockFixture(t)
	addBlockForTest(t, book, project.BlockCreation{Type: project.GroupBlock, Title: partTitle}, []int{1})
	added := addBlockForTest(t, book, project.BlockCreation{
		Type: project.MarkdownBlock, Anchor: []int{1},
	}, []int{1, 0})
	textPath := added.Manifest.Manuscript[1].Children[0].Path
	writeFixture(t, folder, textPath, "prose")
	addBlockForTest(t, book, project.BlockCreation{Type: project.MarkdownBlock}, []int{2})

	before := book.Manifest()
	textID := before.Manuscript[1].Children[0].ID
	expected := book.Manifest()
	textTitle := "  " + chapterOneTitle + "  "
	renamed, err := book.RenameBlock(t.Context(), project.BlockRename{
		ID: textID, Title: &textTitle,
	}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	expected.Manuscript[1].Children[0].Title = chapterOneTitle
	assertManuscript(t, renamed.Manuscript, expected.Manuscript)

	// Duplicate display names are allowed.
	secondTitle := chapterOneTitle
	_, err = book.RenameBlock(t.Context(), project.BlockRename{
		ID: before.Manuscript[2].ID, Title: &secondTitle,
	}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	expected.Manuscript[2].Title = chapterOneTitle

	reopened := openFixture(t, folder)
	assertManuscript(t, reopened.Manifest().Manuscript, expected.Manuscript)
	text, err := reopened.ReadMarkdown(t.Context(), textPath)
	if err != nil || text != "prose" {
		t.Fatalf("rename changed chapter contents: %q, %v", text, err)
	}
}

func TestRenameBlockBlankAndFallbackNames(t *testing.T) {
	book, folder := newBlockFixture(t)
	addBlockForTest(t, book, project.BlockCreation{Type: project.GroupBlock, Title: partTitle}, []int{1})
	added := addBlockForTest(t, book, project.BlockCreation{
		Type: project.MarkdownBlock, Anchor: []int{1},
	}, []int{1, 0})
	textID := added.Manifest.Manuscript[1].Children[0].ID
	before := book.Manifest()

	blankGroup := "   "
	_, err := book.RenameBlock(t.Context(), project.BlockRename{
		ID: before.Manuscript[1].ID, Title: &blankGroup,
	}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	_, err = book.RenameBlock(t.Context(), project.BlockRename{ID: textID}, time.Now())
	if err != nil {
		t.Fatal(err)
	}

	emptyText := ""
	renamed, err := book.RenameBlock(t.Context(), project.BlockRename{
		ID: textID, Title: &emptyText,
	}, time.Now())
	if err != nil {
		t.Fatal(err)
	}

	expected := before
	expected.Manuscript[1].Title = " "
	expected.Manuscript[1].Children[0].Title = " "
	assertManuscript(t, renamed.Manuscript, expected.Manuscript)
	reopenedManuscript := openFixture(t, folder).Manifest().Manuscript
	assertManuscript(t, reopenedManuscript, expected.Manuscript)
}

func TestRenameBlockSkipsUnchangedNames(t *testing.T) {
	book, _ := newBlockFixture(t)
	before := book.Manifest()
	renamed, err := book.RenameBlock(t.Context(), project.BlockRename{
		ID: before.Manuscript[0].ID,
	}, time.Now().Add(time.Hour))
	if err != nil || renamed.LastSaved != before.LastSaved {
		t.Fatalf("unchanged name wrote the outline: %+v, %v", renamed.LastSaved, err)
	}
}

func TestRenameBlockRejectsInvalidNamesWithoutMutation(t *testing.T) {
	book, _ := newBlockFixture(t)
	addBlockForTest(t, book, project.BlockCreation{Type: project.GroupBlock, Title: partTitle}, []int{1})
	before := book.Manifest()
	groupID := before.Manuscript[1].ID
	longName := strings.Repeat("é", 256)
	controlName := "Bad\tName"
	invalid := map[string]project.BlockRename{
		"missing group name": {ID: groupID},
		"control character":  {ID: groupID, Title: &controlName},
		"too long":           {ID: groupID, Title: &longName},
	}
	for name, request := range invalid {
		t.Run(name, func(t *testing.T) {
			_, err := book.RenameBlock(t.Context(), request, time.Now())
			if err == nil {
				t.Fatal("accepted an invalid display name")
			}
			assertManuscript(t, book.Manifest().Manuscript, before.Manuscript)
		})
	}
}

func TestRenameBlockAcceptsMaximumName(t *testing.T) {
	book, _ := newBlockFixture(t)
	addBlockForTest(t, book, project.BlockCreation{Type: project.GroupBlock, Title: partTitle}, []int{1})
	groupID := book.Manifest().Manuscript[1].ID
	maximumName := strings.Repeat("é", 255)
	renamed, err := book.RenameBlock(t.Context(), project.BlockRename{
		ID: groupID, Title: &maximumName,
	}, time.Now())
	if err != nil || renamed.Manuscript[1].Title != maximumName {
		t.Fatalf("rejected a 255 code point name: %v", err)
	}
}

func TestRenameBlockRejectsUnknownRequests(t *testing.T) {
	book, _ := newBlockFixture(t)
	title := "Renamed"
	unknown := map[string]string{
		"unknown block": "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
		"invalid ID":    "not-a-uuid",
	}
	for name, id := range unknown {
		t.Run(name, func(t *testing.T) {
			_, err := book.RenameBlock(t.Context(), project.BlockRename{ID: id, Title: &title}, time.Now())
			if err == nil || !strings.Contains(err.Error(), "not in the manuscript") {
				t.Fatalf("expected an unknown block error, got %v", err)
			}
		})
	}
}

func TestRenameBlockRejectsExternalManifestEdit(t *testing.T) {
	book, folder := newBlockFixture(t)
	before := book.Manifest()
	appendExternalEdit(t, filepath.Join(folder, "project.yaml"))
	title := "Renamed"
	_, err := book.RenameBlock(t.Context(), project.BlockRename{
		ID: before.Manuscript[0].ID, Title: &title,
	}, time.Now())
	if err == nil || !strings.Contains(err.Error(), "changed outside") {
		t.Fatalf("expected an external edit error, got %v", err)
	}
	assertManuscript(t, book.Manifest().Manuscript, before.Manuscript)
}

func appendExternalEdit(t *testing.T, name string) {
	t.Helper()
	file, err := os.OpenFile(name, os.O_WRONLY|os.O_APPEND, 0)
	if err != nil {
		t.Fatal(err)
	}
	_, err = file.WriteString("# External edit\n")
	err = errors.Join(err, file.Close())
	if err != nil {
		t.Fatal(err)
	}
}

func TestRenameBlockWriteFailureRetries(t *testing.T) {
	book, _ := newBlockFixture(t)
	before := book.Manifest()
	title := chapterOneTitle
	request := project.BlockRename{ID: before.Manuscript[0].ID, Title: &title}
	rejectWrite := func(*os.Root, string, []byte, fs.FileMode) error { return fs.ErrPermission }
	_, err := project.RenameBlockWithWriterForTest(t.Context(), book, request, time.Now(), rejectWrite)
	if !errors.Is(err, fs.ErrPermission) {
		t.Fatalf("expected a manifest write failure, got %v", err)
	}
	assertManuscript(t, book.Manifest().Manuscript, before.Manuscript)

	renamed, err := book.RenameBlock(t.Context(), request, time.Now())
	if err != nil || renamed.Manuscript[0].Title != title {
		t.Fatalf("retry did not persist the rename: %+v, %v", renamed.Manuscript, err)
	}
}

func TestRenameBlockPreservesPendingChapterSave(t *testing.T) {
	book := openSaveFixture(t)
	original := book.Manifest()
	now := original.LastSaved.Add(time.Minute)
	changes := chapterEdit("draft", "revised")
	_, err := project.SaveWithWriterForTest(t.Context(), book, changes, now, failManifestWrite)
	if err == nil || !strings.Contains(err.Error(), "chapter was written but project manifest was not saved") {
		t.Fatalf("expected a partial chapter save, got %v", err)
	}

	title := "Retitled"
	renamed, err := book.RenameBlock(t.Context(), project.BlockRename{
		ID: original.Manuscript[0].ID, Title: &title,
	}, now.Add(time.Minute))
	if err != nil || renamed.Manuscript[0].Title != title {
		t.Fatalf("rename after a partial save failed: %+v, %v", renamed.Manuscript, err)
	}
	assertChapterText(t, book, "revised")

	saved, err := book.Save(t.Context(), changes, now.Add(2*time.Minute))
	if err != nil || saved.Manuscript[0].Title != title {
		t.Fatalf("chapter-save retry after rename failed: %+v, %v", saved.Manuscript, err)
	}
	assertChapterText(t, book, "revised")
}

func assertManuscript(t *testing.T, actual, expected []project.Block) {
	t.Helper()
	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("manuscript changed:\n got: %+v\nwant: %+v", actual, expected)
	}
}
