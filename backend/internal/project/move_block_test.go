package project_test

import (
	"fluowrite/backend/internal/project"
	"reflect"
	"slices"
	"testing"
	"time"
)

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

	request := project.BlockMove{Source: []int{1}, Target: []int{2}, Position: "inside"}
	result, err := book.MoveBlock(t.Context(), request, time.Now())
	if err != nil || !slices.Equal(result.Address, []int{1, 0}) {
		t.Fatalf("expected moved address [1 0], got %v, %v", result.Address, err)
	}
	blocks := openFixture(t, folder).Manifest().Manuscript
	if len(blocks) != 2 || !reflect.DeepEqual(blocks[1].Children, []project.Block{before[1]}) {
		t.Fatalf("unexpected persisted outline: %+v", blocks)
	}
}
