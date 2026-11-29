package project

import (
	"context"
	"fmt"
	"slices"
	"time"
)

// BlockGrouping requests a named wrapper around the selected manuscript addresses.
type BlockGrouping struct {
	Title     string  `json:"title"`
	Addresses [][]int `json:"addresses"`
}

// GroupBlocks wraps adjacent selected siblings, counting selected subtrees only once.
func (project *Project) GroupBlocks(ctx context.Context, request BlockGrouping, now time.Time) (BlockAddition, error) {
	project.mutex.Lock()
	defer project.mutex.Unlock()

	next := project.manifest
	next.Manuscript = cloneBlocks(next.Manuscript)
	span, err := groupingSpan(&next.Manuscript, request.Addresses)
	if err != nil {
		return BlockAddition{}, err
	}
	group, err := project.createBlock(ctx, BlockCreation{Type: GroupBlock, Title: request.Title})
	if err != nil {
		return BlockAddition{}, err
	}
	group.Children = slices.Clone((*span.siblings)[span.start:span.end])
	*span.siblings = slices.Replace(*span.siblings, span.start, span.end, group)
	next.LastSaved = now.UTC()
	err = project.saveOutline(ctx, next, atomicWrite)
	if err != nil {
		return BlockAddition{}, err
	}

	next.Manuscript = cloneBlocks(next.Manuscript)

	return BlockAddition{Manifest: next, Address: slices.Clone(span.address)}, nil
}

type groupSpan struct {
	siblings   *[]Block
	address    []int
	start, end int
}

func groupingSpan(blocks *[]Block, addresses [][]int) (groupSpan, error) {
	if len(addresses) == 0 || len(addresses) > maxBlocks {
		return groupSpan{}, fmt.Errorf("%w: invalid grouping selection size", errInvalidManifest)
	}
	ordered := slices.Clone(addresses)
	slices.SortFunc(ordered, slices.Compare[[]int, int])
	first := ordered[0]
	siblings, err := siblingsAt(blocks, first)
	if err != nil {
		return groupSpan{}, err
	}
	start := first[len(first)-1]
	span := groupSpan{siblings: siblings, address: first, start: start, end: start + 1}
	previous := first
	for _, address := range ordered[1:] {
		previous, err = span.extend(blocks, previous, address)
		if err != nil {
			return groupSpan{}, err
		}
	}

	return span, nil
}

func (span *groupSpan) extend(blocks *[]Block, previous, address []int) ([]int, error) {
	siblings, err := siblingsAt(blocks, address)
	if err != nil {
		return nil, err
	}
	if slices.Equal(previous, address[:min(len(previous), len(address))]) {
		return previous, nil
	}
	if siblings != span.siblings || address[len(address)-1] != span.end {
		return nil, fmt.Errorf("%w: select adjacent blocks under the same parent", errInvalidManifest)
	}
	span.end++

	return address, nil
}

func siblingsAt(blocks *[]Block, address []int) (*[]Block, error) {
	if len(address) == 0 || len(address) > maxTreeDepth+1 {
		return nil, fmt.Errorf("%w: invalid grouping address depth", errInvalidManifest)
	}
	for _, index := range address[:len(address)-1] {
		if !validBlockIndex(*blocks, index) || (*blocks)[index].Type != GroupBlock {
			return nil, fmt.Errorf("%w: grouping parent no longer exists", errInvalidManifest)
		}
		blocks = &(*blocks)[index].Children
	}
	if !validBlockIndex(*blocks, address[len(address)-1]) {
		return nil, fmt.Errorf("%w: grouping address no longer exists", errInvalidManifest)
	}

	return blocks, nil
}

func validBlockIndex(blocks []Block, index int) bool {
	return index >= 0 && index < len(blocks)
}
