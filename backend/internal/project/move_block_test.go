package project_test

import (
	"fluowrite/backend/internal/project"
	"reflect"
	"slices"
	"testing"
	"time"
)

const moveInside = "inside"

func TestMoveBlockPersistsSubtree(t *testing.T) {
	book, folder := newBlockFixture(t)
	addBlockForTest(t, book, project.BlockCreation{Type: project.GroupBlock, Title: "Source"}, []int{1})
	addBlockForTest(t, book, project.BlockCreation{Type: project.MarkdownBlock, Anchor: []int{1}}, []int{1, 0})
	addBlockForTest(t, book, project.BlockCreation{Type: project.GroupBlock, Title: "Target"}, []int{2})
	before := book.Manifest().Manuscript

	invalid := project.BlockMove{Source: []int{1}, Target: []int{1, 0}, Position: "after"}
	_, err := book.MoveBlock(t.Context(), invalid, time.Now())
	if err == nil || !reflect.DeepEqual(book.Manifest().Manuscript, before) {
		t.Fatal("moving into the source subtree must leave the outline intact")
	}

	request := project.BlockMove{Source: []int{1}, Target: []int{2}, Position: moveInside}
	result, err := book.MoveBlock(t.Context(), request, time.Now())
	if err != nil || !slices.Equal(result.Address, []int{1, 0}) {
		t.Fatalf("expected moved address [1 0], got %v, %v", result.Address, err)
	}
	blocks := openFixture(t, folder).Manifest().Manuscript
	if len(blocks) != 2 || !reflect.DeepEqual(blocks[1].Children, []project.Block{before[1]}) {
		t.Fatalf("unexpected persisted outline: %+v", blocks)
	}
}

func TestMoveBlocksPersistsNonadjacentSiblings(t *testing.T) {
	book, folder := newBlockFixture(t)
	addBlockForTest(t, book, project.BlockCreation{Type: project.GroupBlock, Title: "Source"}, []int{1})
	addBlockForTest(t, book, project.BlockCreation{Type: project.MarkdownBlock, Anchor: []int{1}}, []int{1, 0})
	addBlockForTest(t, book, project.BlockCreation{Type: project.MarkdownBlock}, []int{2})
	addBlockForTest(t, book, project.BlockCreation{Type: project.GroupBlock, Title: "Target"}, []int{3})
	before := book.Manifest().Manuscript
	result, err := book.MoveBlocks(t.Context(), project.BlockBatchMove{
		Sources: [][]int{{2}, {0}}, Target: []int{3}, Position: moveInside,
	}, time.Now())
	if err != nil || !reflect.DeepEqual(result.Addresses, [][]int{{1, 0}, {1, 1}}) {
		t.Fatalf("unexpected moved addresses %v, %v", result.Addresses, err)
	}
	blocks := openFixture(t, folder).Manifest().Manuscript
	if len(blocks) != 2 || !reflect.DeepEqual(blocks[0], before[1]) ||
		!reflect.DeepEqual(blocks[1].Children, []project.Block{before[0], before[2]}) {
		t.Fatalf("unexpected persisted outline: %+v", blocks)
	}
}

func TestMoveBlocksRejectsInvalidSources(t *testing.T) {
	book, _ := newBlockFixture(t)
	addBlockForTest(t, book, project.BlockCreation{Type: project.GroupBlock, Title: "Group"}, []int{1})
	addBlockForTest(t, book, project.BlockCreation{Type: project.MarkdownBlock, Anchor: []int{1}}, []int{1, 0})
	before := book.Manifest().Manuscript
	for _, sources := range [][][]int{{{0}, {1, 0}}, {{0}, {0}}, {{0}, {1}}} {
		_, err := book.MoveBlocks(t.Context(), project.BlockBatchMove{
			Sources: sources, Target: []int{1}, Position: moveInside,
		}, time.Now())
		if err == nil || !reflect.DeepEqual(book.Manifest().Manuscript, before) {
			t.Fatalf("invalid sources %v must leave the outline intact", sources)
		}
	}
}
