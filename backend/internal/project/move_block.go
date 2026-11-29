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

// BlockBatchMove relocates distinct siblings together, in manuscript order.
type BlockBatchMove struct {
	Sources  [][]int `json:"sources"`
	Target   []int   `json:"target"`
	Position string  `json:"position"`
}

// BlockBatchMoveResult contains the updated manifest and final addresses in manuscript order.
type BlockBatchMoveResult struct {
	Manifest  Manifest `json:"manifest"`
	Addresses [][]int  `json:"addresses"`
}

// MoveBlock relocates one block with its subtree and returns its new address.
func (project *Project) MoveBlock(ctx context.Context, request BlockMove, now time.Time) (BlockAddition, error) {
	result, err := project.MoveBlocks(ctx, BlockBatchMove{
		Sources: [][]int{request.Source}, Target: request.Target, Position: request.Position,
	}, now)
	if err != nil {
		return BlockAddition{}, err
	}
	return BlockAddition{Manifest: result.Manifest, Address: result.Addresses[0]}, nil
}

// MoveBlocks saves the entire relocation atomically.
func (project *Project) MoveBlocks(
	ctx context.Context, request BlockBatchMove, now time.Time,
) (BlockBatchMoveResult, error) {
	project.mutex.Lock()
	defer project.mutex.Unlock()

	next := project.manifest
	next.Manuscript = cloneBlocks(next.Manuscript)
	addresses, err := request.relocate(&next.Manuscript)
	if err != nil {
		return BlockBatchMoveResult{}, err
	}
	next.LastSaved = now.UTC()
	err = project.saveOutline(ctx, next, atomicWrite)
	if err != nil {
		return BlockBatchMoveResult{}, err
	}
	next.Manuscript = cloneBlocks(next.Manuscript)

	return BlockBatchMoveResult{Manifest: next, Addresses: addresses}, nil
}

func (request BlockBatchMove) relocate(blocks *[]Block) ([][]int, error) {
	if len(request.Sources) == 0 {
		return nil, fmt.Errorf("%w: missing move sources", errInvalidManifest)
	}
	first := request.Sources[0]
	source, err := siblingsAt(blocks, first)
	if err != nil {
		return nil, err
	}
	parent := first[:len(first)-1]
	target := slices.Clone(request.Target)
	_, err = siblingsAt(blocks, target)
	if err != nil {
		return nil, err
	}
	indices, err := request.sourceIndices(parent, len(*source))
	if err != nil {
		return nil, err
	}
	if len(slices.Compact(indices)) != len(indices) {
		return nil, fmt.Errorf("%w: duplicate move source", errInvalidManifest)
	}
	err = shiftMoveTarget(target, parent, indices)
	if err != nil {
		return nil, err
	}
	moved := removeMovedBlocks(source, indices)
	destination, err := siblingsAt(blocks, target)
	if err != nil {
		return nil, err
	}
	return insertMovedBlocks(destination, target, request.Position, moved)
}

func (request BlockBatchMove) sourceIndices(parent []int, siblingCount int) ([]int, error) {
	depth := len(parent)
	indices := make([]int, 0, len(request.Sources))
	for _, address := range request.Sources {
		if len(address) != depth+1 || !slices.Equal(address[:depth], parent) {
			return nil, fmt.Errorf("%w: move sources must share a parent", errInvalidManifest)
		}
		index := address[depth]
		if index < 0 || index >= siblingCount {
			return nil, fmt.Errorf("%w: invalid move source", errInvalidManifest)
		}
		indices = append(indices, index)
	}
	slices.Sort(indices)
	return indices, nil
}

func shiftMoveTarget(target, parent, indices []int) error {
	depth := len(parent)
	if len(target) <= depth || !slices.Equal(parent, target[:depth]) {
		return nil
	}
	offset, moved := slices.BinarySearch(indices, target[depth])
	if moved {
		return fmt.Errorf("%w: cannot move a block relative to its own subtree", errInvalidManifest)
	}
	target[depth] -= offset
	return nil
}

func removeMovedBlocks(source *[]Block, indices []int) []Block {
	moved := make([]Block, len(indices))
	for offset, index := range slices.Backward(indices) {
		moved[offset] = (*source)[index]
		*source = slices.Delete(*source, index, index+1)
	}
	return moved
}

func insertMovedBlocks(destination *[]Block, address []int, position string, moved []Block) ([][]int, error) {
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
	*destination = slices.Insert(*destination, index, moved...)
	addresses := make([][]int, len(moved))
	for offset := range moved {
		addresses[offset] = append(slices.Clone(address[:len(address)-1]), index+offset)
	}

	return addresses, nil
}
