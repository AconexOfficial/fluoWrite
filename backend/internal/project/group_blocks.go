package project

import (
	"context"
	"fmt"
	"slices"
	"time"
)

// BlockGrouping requests a named wrapper around the selected manuscript addresses.
// To set DisplayName, leave the legacy Title empty. DisplayName may be blank.
type BlockGrouping struct {
	Title       string  `json:"title"`
	DisplayName *string `json:"displayName,omitempty"`
	Addresses   [][]int `json:"addresses"`
}

// GroupBlocks wraps selected siblings at the first selected position, counting subtrees only once.
func (project *Project) GroupBlocks(ctx context.Context, request BlockGrouping, now time.Time) (BlockAddition, error) {
	project.mutex.Lock()
	defer project.mutex.Unlock()

	name, err := resolveCreationName(request.DisplayName, request.Title)
	if err != nil {
		return BlockAddition{}, err
	}
	next := project.manifest
	next.Manuscript = cloneBlocks(next.Manuscript)
	span, err := groupingSpan(&next.Manuscript, request.Addresses)
	if err != nil {
		return BlockAddition{}, err
	}
	group, err := project.createBlock(ctx, GroupBlock, name)
	if err != nil {
		return BlockAddition{}, err
	}
	span.wrap(group)
	next.LastSaved = now.UTC()
	err = project.saveOutline(ctx, next, atomicWrite)
	if err != nil {
		return BlockAddition{}, err
	}

	next.Manuscript = cloneBlocks(next.Manuscript)

	return BlockAddition{Manifest: next, Address: slices.Clone(span.address)}, nil
}

type groupSpan struct {
	siblings *[]Block
	address  []int
	indices  []int
}

func (span *groupSpan) wrap(group Block) {
	siblings := *span.siblings
	group.Children = make([]Block, 0, len(span.indices))
	for _, index := range span.indices {
		group.Children = append(group.Children, siblings[index])
	}
	first := span.indices[0]
	siblings[first] = group
	// Retain the unselected runs between the original selected positions.
	end := len(siblings)
	remaining := make([]Block, 0, end-len(span.indices)+1)
	remaining = append(remaining, siblings[:first+1]...)
	for i, index := range span.indices {
		next := end
		if i+1 < len(span.indices) {
			next = span.indices[i+1]
		}
		remaining = append(remaining, siblings[index+1:next]...)
	}
	*span.siblings = remaining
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
	span := groupSpan{siblings: siblings, address: first, indices: []int{start}}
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
	if siblings != span.siblings {
		return nil, fmt.Errorf("%w: select blocks under the same parent", errInvalidManifest)
	}
	span.indices = append(span.indices, address[len(address)-1])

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
