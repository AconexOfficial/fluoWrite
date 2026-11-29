package project_test

import (
	"encoding/json"
	"fluowrite/backend/internal/project"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
	"time"
)

func TestDeleteBlocksArchivesDraftAndPlacement(t *testing.T) {
	book, folder := newBlockFixture(t)
	addBlockForTest(t, book, project.BlockCreation{Type: project.GroupBlock}, []int{1})
	addBlockForTest(t, book, project.BlockCreation{Type: project.MarkdownBlock, Anchor: []int{1}}, []int{1, 0})
	addBlockForTest(t, book, project.BlockCreation{Type: project.MarkdownBlock}, []int{2})
	before := book.Manifest().Manuscript
	name := before[1].Children[0].Path
	original, err := book.ReadMarkdown(t.Context(), name)
	if err != nil {
		t.Fatal(err)
	}
	var session project.CacheSession
	checkCache(t, &session, book)
	deleted, err := book.DeleteBlocks(t.Context(), project.BlockDeletion{
		Addresses: [][]int{{1, 0}, {2}, {1}},
		Changes: project.SaveChanges{
			Chapter: &project.ChapterEdit{Path: name, Original: original, Text: "Unsaved draft"},
			Export:  map[string]bool{name: !*before[1].Children[0].Export},
		},
	}, time.Now())
	if err != nil || deleted.Warning != "" {
		t.Fatalf("delete: %v %s", err, deleted.Warning)
	}
	reopened := openFixture(t, folder)
	if !reflect.DeepEqual(reopened.Manifest().Manuscript, before[:1]) {
		t.Fatal("deletion did not persist")
	}
	_, err = os.Stat(filepath.Join(folder, name))
	if !os.IsNotExist(err) {
		t.Fatalf("original still exists: %v", err)
	}
	checkCache(t, &session, reopened)
	trash := filepath.Join(folder, ".fluowrite-cache", "trash")
	entries, err := os.ReadDir(trash)
	if err != nil || len(entries) != 1 {
		t.Fatalf("same-session reopen must preserve the trash entry: %v %v", entries, err)
	}
	expected := before[1].Children[0]
	expected.Export = new(!*expected.Export)
	assertTrashEntry(t, filepath.Join(trash, entries[0].Name()), expected)
	assertNextSessionCleanup(t, trash, reopened)
}

func assertNextSessionCleanup(t *testing.T, trash string, reopened *project.Project) {
	t.Helper()
	pending := filepath.Join(trash, "pending-interrupted")
	err := os.Mkdir(pending, 0o700)
	if err != nil {
		t.Fatal(err)
	}
	checkCache(t, &project.CacheSession{}, reopened)
	entries, err := os.ReadDir(trash)
	if err != nil || len(entries) != 1 || entries[0].Name() != "pending-interrupted" {
		t.Fatalf("new session must clear completed entries only: %v %v", entries, err)
	}
}

type archivedBlock struct {
	Address []int         `json:"address"`
	Block   project.Block `json:"block"`
}

type archivedFile struct {
	Path string `json:"path"`
	File string `json:"file"`
}

func assertTrashEntry(t *testing.T, entry string, expected project.Block) {
	t.Helper()
	var metadata struct {
		Blocks []archivedBlock `json:"blocks"`
		Files  []archivedFile  `json:"files"`
	}
	err := json.Unmarshal(readTrashFile(t, filepath.Join(entry, "entry.json")), &metadata)
	if err != nil {
		t.Fatal(err)
	}
	if len(metadata.Blocks) != len(metadata.Files) || len(metadata.Blocks) != 2 {
		t.Fatalf("invalid trash metadata: %+v %v", metadata, err)
	}
	group := metadata.Blocks[0]
	if !reflect.DeepEqual(group.Address, []int{1}) || !reflect.DeepEqual(group.Block.Children[0], expected) {
		t.Fatalf("original placement or pending export value was lost: %+v", group)
	}
	index := slices.IndexFunc(metadata.Files, func(file archivedFile) bool { return file.Path == expected.Path })
	if index < 0 {
		t.Fatal("missing archived draft")
	}
	actual := string(readTrashFile(t, filepath.Join(entry, metadata.Files[index].File)))
	if actual != "Unsaved draft" {
		t.Fatalf("unexpected archived draft: %q", actual)
	}
}

func readTrashFile(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func checkCache(t *testing.T, session *project.CacheSession, book *project.Project) {
	t.Helper()
	err := session.ClearOnFirstAccess(book)
	if err != nil {
		t.Fatal(err)
	}
}

func TestDeleteBlocksKeepsLiveDataWhenArchiveFails(t *testing.T) {
	book, folder := newBlockFixture(t)
	before := book.Manifest()
	path := before.Manuscript[0].Path
	request := project.BlockDeletion{
		Addresses: [][]int{{0}},
		Changes: project.SaveChanges{
			Chapter: &project.ChapterEdit{Path: path, Original: "stale content", Text: "draft"},
		},
	}
	_, err := book.DeleteBlocks(t.Context(), request, time.Now())
	if err == nil || !reflect.DeepEqual(openFixture(t, folder).Manifest(), before) {
		t.Fatal("failed archive must leave the original manuscript intact")
	}
	current, err := book.ReadMarkdown(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	request.Changes.Chapter.Original = current
	_, err = book.DeleteBlocks(t.Context(), request, time.Now())
	if err != nil {
		t.Fatalf("retry deletion: %v", err)
	}
}
