package project

import (
	"fmt"
	"slices"
)

// BlockSelection identifies manuscript addresses selected for a batch operation.
// Addresses may arrive in any order; capture and paste use manuscript order.
type BlockSelection struct {
	Addresses [][]int `json:"addresses"`
}

// SiblingSelectionError marks a selection whose uncovered roots do not share a
// parent. InvalidSibling is exported so the Wails runtime can expose it in the
// error cause for the frontend's invalid-copy notification.
type SiblingSelectionError struct {
	error

	InvalidSibling bool `json:"invalidSibling"`
}

// Unwrap returns the underlying selection validation failure.
func (err SiblingSelectionError) Unwrap() error {
	return err.error
}

type siblingSelection struct {
	siblings *[]Block
	indices  []int
}

// selectSiblings validates addresses, drops duplicates and descendants covered
// by a selected ancestor, then requires the remaining roots to share a parent.
// The returned indices are in manuscript order.
func selectSiblings(blocks *[]Block, addresses [][]int) (siblingSelection, error) {
	if len(addresses) == 0 || len(addresses) > maxBlocks {
		return siblingSelection{}, fmt.Errorf("%w: invalid selection size", errInvalidManifest)
	}
	ordered := slices.Clone(addresses)
	slices.SortFunc(ordered, slices.Compare[[]int, int])
	// Validate every address first so a stale covered descendant cannot be
	// silently hidden behind a valid selected ancestor.
	for _, address := range ordered {
		_, err := siblingsAt(blocks, address)
		if err != nil {
			return siblingSelection{}, err
		}
	}
	roots := uncoveredRoots(ordered)
	err := checkSharedParent(roots)
	if err != nil {
		return siblingSelection{}, err
	}
	siblings, err := siblingsAt(blocks, roots[0])
	if err != nil {
		return siblingSelection{}, err
	}

	return siblingSelection{siblings: siblings, indices: siblingIndices(roots)}, nil
}

func checkSharedParent(roots [][]int) error {
	parent := roots[0][:len(roots[0])-1]
	for _, address := range roots[1:] {
		if len(address) != len(roots[0]) || !slices.Equal(address[:len(parent)], parent) {
			return SiblingSelectionError{
				error:          fmt.Errorf("%w: selected blocks must share a parent", errInvalidManifest),
				InvalidSibling: true,
			}
		}
	}

	return nil
}

func siblingIndices(roots [][]int) []int {
	indices := make([]int, len(roots))
	for index, address := range roots {
		indices[index] = address[len(address)-1]
	}

	return indices
}

func uncoveredRoots(ordered [][]int) [][]int {
	roots := make([][]int, 0, len(ordered))
	for _, address := range ordered {
		if len(roots) > 0 {
			previous := roots[len(roots)-1]
			if len(address) >= len(previous) && slices.Equal(address[:len(previous)], previous) {
				continue
			}
		}
		roots = append(roots, address)
	}

	return roots
}
