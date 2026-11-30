package project_test

import (
	"fluowrite/backend/internal/project"
	"reflect"
	"slices"
	"testing"
	"time"
)

func TestGroupBlocksPersistsNestedSelectionInReadingOrder(t *testing.T) {
	book, folder := newBlockFixture(t)
	addBlockForTest(t, book, project.BlockCreation{Type: project.GroupBlock, Title: "Outer"}, []int{1})
	inner := project.BlockCreation{Type: project.GroupBlock, Title: "Inner", Anchor: []int{1}}
	addBlockForTest(t, book, inner, []int{1, 0})
	addBlockForTest(t, book, project.BlockCreation{Type: project.MarkdownBlock, Anchor: []int{1, 0}}, []int{1, 0, 0})
	addBlockForTest(t, book, project.BlockCreation{Type: project.MarkdownBlock, Anchor: []int{1}}, []int{1, 1})
	children := book.Manifest().Manuscript[1].Children

	request := project.BlockGrouping{Title: " Wrapper ", Addresses: [][]int{{1, 1}, {1, 0, 0}, {1, 0}}}
	result, err := book.GroupBlocks(t.Context(), request, time.Now())
	if err != nil || !slices.Equal(result.Address, []int{1, 0}) {
		t.Fatalf("expected wrapper at [1 0], got %v, %v", result.Address, err)
	}
	reopened := openFixture(t, folder)
	wrapped := reopened.Manifest().Manuscript[1].Children
	if len(wrapped) != 1 || wrapped[0].Title != wrapperTitle || !reflect.DeepEqual(wrapped[0].Children, children) {
		t.Fatalf("unexpected persisted wrapper: %+v", wrapped)
	}
}

func TestGroupBlocksRejectsInvalidSelection(t *testing.T) {
	book, _ := newBlockFixture(t)
	addBlockForTest(t, book, project.BlockCreation{Type: project.GroupBlock, Title: "Existing"}, []int{1})
	addBlockForTest(t, book, project.BlockCreation{Type: project.MarkdownBlock, Anchor: []int{1}}, []int{1, 0})
	addBlockForTest(t, book, project.BlockCreation{Type: project.MarkdownBlock}, []int{2})
	before := book.Manifest()
	for _, addresses := range [][][]int{nil, {{0}, {1, 0}}, {{0}, {0, 0}}} {
		request := project.BlockGrouping{Title: "Invalid", Addresses: addresses}
		_, err := book.GroupBlocks(t.Context(), request, time.Now())
		if err == nil || !reflect.DeepEqual(before, book.Manifest()) {
			t.Fatalf("expected rejection without mutation for %v, got %v", addresses, err)
		}
	}
}

func TestGroupBlocksKeepsUnselectedSiblingsOutside(t *testing.T) {
	book, folder := newBlockFixture(t)
	addBlockForTest(t, book, project.BlockCreation{Type: project.GroupBlock, Title: "Between"}, []int{1})
	addBlockForTest(t, book, project.BlockCreation{Type: project.GroupBlock, Title: "Last"}, []int{2})
	before := book.Manifest().Manuscript
	request := project.BlockGrouping{Title: wrapperTitle, Addresses: [][]int{{2}, {0}}}
	result, err := book.GroupBlocks(t.Context(), request, time.Now())
	if err != nil || !slices.Equal(result.Address, []int{0}) {
		t.Fatalf("expected wrapper at [0], got %v, %v", result.Address, err)
	}
	wrapped := openFixture(t, folder).Manifest().Manuscript
	expected := []project.Block{
		{
			ID: result.Manifest.Manuscript[0].ID, Type: project.GroupBlock, Title: request.Title,
			Children: []project.Block{before[0], before[2]},
		},
		before[1],
	}
	if !reflect.DeepEqual(wrapped, expected) {
		t.Fatalf("unexpected persisted outline: %+v", wrapped)
	}
}

func TestGroupBlocksWrapsSingleBlockAtRoot(t *testing.T) {
	book, _ := newBlockFixture(t)
	addBlockForTest(t, book, project.BlockCreation{Type: project.MarkdownBlock}, []int{1})
	before := book.Manifest()
	request := project.BlockGrouping{Title: "New", Addresses: [][]int{{0}}}
	result, err := book.GroupBlocks(t.Context(), request, time.Now())
	if err != nil || !slices.Equal(result.Address, []int{0}) {
		t.Fatalf("expected wrapper at [0], got %v, %v", result.Address, err)
	}
	wrapped := result.Manifest.Manuscript
	if len(wrapped) != 2 || !reflect.DeepEqual(wrapped[0].Children, before.Manuscript[:1]) {
		t.Fatalf("unexpected root grouping: %+v", wrapped)
	}
}

func TestUnnamedGroupsShareDefaultNumbering(t *testing.T) {
	book, folder := newBlockFixture(t)
	addBlockForTest(t, book, project.BlockCreation{Type: project.GroupBlock}, []int{1})
	addBlockForTest(t, book, project.BlockCreation{Type: project.GroupBlock, Anchor: []int{1}}, []int{1, 0})
	request := project.BlockGrouping{Title: "  ", Addresses: [][]int{{0}}}
	_, err := book.GroupBlocks(t.Context(), request, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	blocks := openFixture(t, folder).Manifest().Manuscript
	titles := []string{blocks[1].Title, blocks[1].Children[0].Title, blocks[0].Title}
	if !slices.Equal(titles, []string{"Group 1", "Group 2", "Group 3"}) {
		t.Fatalf("unexpected default names: %v", titles)
	}
}
