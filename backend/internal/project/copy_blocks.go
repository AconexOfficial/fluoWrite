package project

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
)

const maxSnapshotBytes = 64 << 20 // Keeps one captured manuscript copy bounded in memory.

var errSnapshotTooLarge = errors.New("manuscript snapshot is too large")

// BlockSnapshot is a detached, immutable-by-contract copy of selected blocks
// and their Markdown. Accessors return detached copies, so callers cannot alter
// the project or the snapshot stored for a later paste.
type BlockSnapshot struct {
	blocks   []Block
	contents map[string]string
}

// Blocks returns a detached copy of the captured top-level blocks.
func (snapshot BlockSnapshot) Blocks() []Block {
	return cloneBlocks(snapshot.blocks)
}

// Contents returns a detached copy of the captured Markdown keyed by path.
func (snapshot BlockSnapshot) Contents() map[string]string {
	return maps.Clone(snapshot.contents)
}

// CaptureBlocks validates a sibling selection, captures its Markdown contents,
// and replaces the project's snapshot for a later paste. A failed capture leaves
// the previous snapshot intact.
func (project *Project) CaptureBlocks(
	ctx context.Context, selection BlockSelection,
) (BlockSnapshot, error) {
	project.mutex.Lock()
	defer project.mutex.Unlock()

	snapshot, err := project.captureSnapshot(ctx, selection.Addresses)
	if err != nil {
		return BlockSnapshot{}, err
	}
	project.copySnapshot = &snapshot

	return snapshot, nil
}

func (project *Project) captureSnapshot(ctx context.Context, addresses [][]int) (BlockSnapshot, error) {
	selection, err := selectSiblings(&project.manifest.Manuscript, addresses)
	if err != nil {
		return BlockSnapshot{}, err
	}
	blocks := make([]Block, len(selection.indices))
	for offset, index := range selection.indices {
		blocks[offset] = (*selection.siblings)[index]
	}
	blocks = cloneBlocks(blocks)
	contents, err := project.snapshotContents(ctx, blocks, maxSnapshotBytes)
	if err != nil {
		return BlockSnapshot{}, err
	}

	return BlockSnapshot{blocks: blocks, contents: contents}, nil
}

func (project *Project) snapshotContents(
	ctx context.Context, blocks []Block, maxBytes int,
) (map[string]string, error) {
	paths := make(map[string]struct{})
	listChapters(blocks, paths)
	names := make([]string, 0, len(paths))
	for name := range paths {
		names = append(names, name)
	}
	slices.Sort(names)
	contents := make(map[string]string, len(names))
	total := 0
	for _, name := range names {
		text, err := project.readListedChapter(ctx, name)
		if err != nil {
			return nil, err
		}
		total += len(text)
		if total > maxBytes {
			return nil, fmt.Errorf("%w: copy selection exceeds %d bytes", errSnapshotTooLarge, maxBytes)
		}
		contents[name] = text
	}

	return contents, nil
}
