package project

import (
	"context"
	"errors"
	"fmt"
	"time"
)

var errUnknownBlock = errors.New("block is not in the manuscript")

// BlockRename identifies one block by its stable ID and supplies its new
// display name. A nil Title restores the filename fallback for Text; Groups
// require a title.
type BlockRename struct {
	ID    string  `json:"id"`
	Title *string `json:"title,omitempty"`
}

// RenameBlock updates one display name without moving the block or touching its
// Markdown file, so chapter contents, children, and outline order stay intact.
func (project *Project) RenameBlock(ctx context.Context, request BlockRename, now time.Time) (Manifest, error) {
	return project.renameBlockWithWriter(ctx, request, now, atomicWrite)
}

func (project *Project) renameBlockWithWriter(
	ctx context.Context, request BlockRename, now time.Time, writeManifest replaceFile,
) (Manifest, error) {
	project.mutex.Lock()
	defer project.mutex.Unlock()

	if !validBlockID(request.ID) {
		return Manifest{}, fmt.Errorf("%w: %q", errUnknownBlock, request.ID)
	}
	next := project.manifest
	next.Manuscript = cloneBlocks(next.Manuscript)
	block, err := findBlockByID(next.Manuscript, request.ID)
	if err != nil {
		return Manifest{}, err
	}
	title, err := request.normalizedTitle(block.Type)
	if err != nil {
		return Manifest{}, err
	}
	if block.Title == title {
		return next, nil
	}
	block.Title = title
	next.LastSaved = now.UTC()
	err = project.saveOutline(ctx, next, writeManifest)
	if err != nil {
		return Manifest{}, err
	}
	next.Manuscript = cloneBlocks(next.Manuscript)

	return next, nil
}

func (request BlockRename) normalizedTitle(blockType string) (string, error) {
	if request.Title == nil {
		if blockType == MarkdownBlock {
			return "", nil
		}

		return "", fmt.Errorf("%w: group name is required", errInvalidManifest)
	}

	return normalizeBlockName(*request.Title)
}

func findBlockByID(blocks []Block, id string) (*Block, error) {
	found := searchBlocksByID(blocks, id, 1)
	if found == nil {
		return nil, fmt.Errorf("%w: %q", errUnknownBlock, id)
	}

	return found, nil
}

func searchBlocksByID(blocks []Block, id string, depth int) *Block {
	if depth > maxTreeDepth {
		return nil
	}
	for index := range blocks {
		found := searchBlockByID(&blocks[index], id, depth)
		if found != nil {
			return found
		}
	}

	return nil
}

func searchBlockByID(block *Block, id string, depth int) *Block {
	if block.ID == id {
		return block
	}
	if block.Type != GroupBlock {
		return nil
	}

	return searchBlocksByID(block.Children, id, depth+1)
}
