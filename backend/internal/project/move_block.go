package project

import (
	"context"
	"fmt"
	"slices"
	"time"
)

// BlockMove identifies a source and target in the current manuscript.
type BlockMove struct {
	Source   []int  `json:"source"`
	Target   []int  `json:"target"`
	Position string `json:"position"`
}

// MoveBlock relocates one block with its subtree and returns its new address.
func (project *Project) MoveBlock(ctx context.Context, request BlockMove, now time.Time) (BlockAddition, error) {
	project.mutex.Lock()
	defer project.mutex.Unlock()

	next := project.manifest
	next.Manuscript = cloneBlocks(next.Manuscript)
	address, err := request.relocate(&next.Manuscript)
	if err != nil {
		return BlockAddition{}, err
	}
	next.LastSaved = now.UTC()
	err = project.saveOutline(ctx, next, atomicWrite)
	if err != nil {
		return BlockAddition{}, err
	}
	next.Manuscript = cloneBlocks(next.Manuscript)

	return BlockAddition{Manifest: next, Address: address}, nil
}

func (request BlockMove) relocate(blocks *[]Block) ([]int, error) {
	source, err := siblingsAt(blocks, request.Source)
	if err != nil {
		return nil, err
	}
	if slices.Equal(request.Source, request.Target[:min(len(request.Source), len(request.Target))]) {
		return nil, fmt.Errorf("%w: cannot move a block relative to its own subtree", errInvalidManifest)
	}
	target := slices.Clone(request.Target)
	_, err = siblingsAt(blocks, target)
	if err != nil {
		return nil, err
	}

	depth := len(request.Source) - 1
	index := request.Source[depth]
	block := (*source)[index]
	*source = slices.Delete(*source, index, index+1)
	if len(target) > depth && slices.Equal(request.Source[:depth], target[:depth]) && target[depth] > index {
		target[depth]--
	}

	destination, err := siblingsAt(blocks, target)
	if err != nil {
		return nil, err
	}

	return insertMovedBlock(destination, target, request.Position, block)
}

func insertMovedBlock(destination *[]Block, address []int, position string, block Block) ([]int, error) {
	index := address[len(address)-1]
	switch position {
	case "before":
	case "after":
		index++
	case "inside":
		group := &(*destination)[index]
		if group.Type != GroupBlock {
			return nil, fmt.Errorf("%w: move destination is not a group", errInvalidManifest)
		}
		destination = &group.Children
		index = len(*destination)
		address = append(address, index)
	default:
		return nil, fmt.Errorf("%w: invalid move position %q", errInvalidManifest, position)
	}
	address[len(address)-1] = index
	*destination = slices.Insert(*destination, index, block)

	return address, nil
}
