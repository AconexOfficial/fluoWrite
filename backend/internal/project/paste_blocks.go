package project

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// ErrNoCopiedBlocks indicates a paste without a preceding copy capture.
var ErrNoCopiedBlocks = errors.New("no manuscript blocks have been copied")

// ErrPasteOutcomeUncertain means the project must be reopened before retrying.
var ErrPasteOutcomeUncertain = errors.New("paste could not be verified; reopen the project before retrying")

// BlockPaste requests copies of the captured blocks above the topmost selected
// sibling. Addresses may arrive in any order; covered descendants are ignored.
type BlockPaste struct {
	Addresses [][]int `json:"addresses"`
}

// BlockPasteResult contains the updated manifest and inserted addresses in
// snapshot order.
type BlockPasteResult struct {
	Manifest  Manifest `json:"manifest"`
	Addresses [][]int  `json:"addresses"`
}

// PasteBlocks inserts copies of the latest captured snapshot above the topmost
// selected sibling. Source blocks and the captured snapshot remain untouched.
func (project *Project) PasteBlocks(
	ctx context.Context, request BlockPaste, now time.Time,
) (BlockPasteResult, error) {
	return project.pasteWithWriter(ctx, request, now, atomicWrite)
}

func (project *Project) pasteWithWriter(
	ctx context.Context, request BlockPaste, now time.Time, write replaceFile,
) (BlockPasteResult, error) {
	project.mutex.Lock()
	defer project.mutex.Unlock()

	created := make([]string, 0)
	result, err := project.pasteBlocksLocked(ctx, request, now, &created, write)
	if err != nil && !errors.Is(err, ErrPasteOutcomeUncertain) {
		cleanupErr := project.removePastedFiles(created)
		if cleanupErr != nil {
			return BlockPasteResult{}, errors.Join(err, fmt.Errorf("remove pasted files: %w", cleanupErr))
		}
		return BlockPasteResult{}, err
	}

	return result, err
}

func (project *Project) pasteBlocksLocked(
	ctx context.Context, request BlockPaste, now time.Time, created *[]string, write replaceFile,
) (BlockPasteResult, error) {
	err := ctx.Err()
	if err != nil {
		return BlockPasteResult{}, fmt.Errorf("paste manuscript blocks: %w", err)
	}
	snapshot, err := project.currentCopySnapshot()
	if err != nil {
		return BlockPasteResult{}, err
	}
	target, err := project.preparePasteTarget(request.Addresses)
	if err != nil {
		return BlockPasteResult{}, err
	}
	err = checkPasteBounds(target.manifest.Manuscript, snapshot.blocks, len(target.parent))
	if err != nil {
		return BlockPasteResult{}, err
	}
	copies, err := project.createPastedCopies(ctx, snapshot, *target.manifest, created)
	if err != nil {
		return BlockPasteResult{}, err
	}

	return project.commitPaste(ctx, target, copies, now, write)
}

func (project *Project) currentCopySnapshot() (*BlockSnapshot, error) {
	snapshot := project.copySnapshot
	if snapshot == nil || len(snapshot.blocks) == 0 {
		return nil, ErrNoCopiedBlocks
	}

	return snapshot, nil
}

type pasteTarget struct {
	manifest *Manifest
	siblings *[]Block
	parent   []int
	index    int
}

func (project *Project) preparePasteTarget(addresses [][]int) (pasteTarget, error) {
	next := project.manifest
	next.Manuscript = cloneBlocks(next.Manuscript)
	destination, err := selectSiblings(&next.Manuscript, addresses)
	if err != nil {
		return pasteTarget{}, err
	}
	top := normalizedTopRoot(addresses)
	target := pasteTarget{
		manifest: &next,
		siblings: destination.siblings,
		parent:   slices.Clone(top[:len(top)-1]),
		index:    top[len(top)-1],
	}

	return target, nil
}

func (project *Project) createPastedCopies(
	ctx context.Context, snapshot *BlockSnapshot, next Manifest, created *[]string,
) ([]Block, error) {
	paths, err := newPastePathAllocator(project)
	if err != nil {
		return nil, err
	}
	usedIDs := make(map[string]struct{})
	collectBlockIDs(next.Manuscript, usedIDs)
	collectBlockIDs(snapshot.blocks, usedIDs)

	return project.copyPastedBlocks(
		ctx, snapshot.blocks, snapshot.contents, paths, usedIDs, created,
	)
}

func (project *Project) commitPaste(
	ctx context.Context, target pasteTarget, copies []Block, now time.Time, write replaceFile,
) (BlockPasteResult, error) {
	next := target.manifest
	*target.siblings = slices.Insert(*target.siblings, target.index, copies...)
	next.LastSaved = now.UTC()
	err := next.validate()
	if err != nil {
		return BlockPasteResult{}, err
	}
	err = project.saveOutline(ctx, *next, project.reconcilePasteWrite(ctx, write))
	if err != nil {
		return BlockPasteResult{}, err
	}
	for _, block := range copies {
		addPastedChapters(block, project.chapters)
	}
	next.Manuscript = cloneBlocks(next.Manuscript)

	return BlockPasteResult{
		Manifest:  *next,
		Addresses: pasteAddresses(target.parent, target.index, len(copies)),
	}, nil
}

// Reconcile a failed replacement before allowing its chapter files to be removed.
func (project *Project) reconcilePasteWrite(ctx context.Context, write replaceFile) replaceFile {
	return func(root *os.Root, name string, data []byte, mode fs.FileMode) error {
		err := write(root, name, data, mode)
		if err == nil {
			return nil
		}
		actual, readErr := readProjectFile(context.WithoutCancel(ctx), root, name, maxManifestBytes)
		if readErr != nil {
			return errors.Join(ErrPasteOutcomeUncertain, err, readErr)
		}
		switch sha256.Sum256(actual) {
		case sha256.Sum256(data):
			return nil
		case project.manifestHash:
			return err
		default:
			return errors.Join(ErrPasteOutcomeUncertain, err)
		}
	}
}

func normalizedTopRoot(addresses [][]int) []int {
	ordered := slices.Clone(addresses)
	slices.SortFunc(ordered, slices.Compare[[]int, int])

	return uncoveredRoots(ordered)[0]
}

func checkPasteBounds(blocks, copies []Block, parentDepth int) error {
	if manuscriptBlockCount(blocks)+manuscriptBlockCount(copies) > maxBlocks {
		return fmt.Errorf("%w: pasted blocks exceed the maximum block count", errInvalidManifest)
	}
	if parentDepth+manuscriptHeight(copies) > maxTreeDepth {
		return fmt.Errorf("%w: pasted blocks exceed the maximum nesting depth", errInvalidManifest)
	}

	return nil
}

func manuscriptBlockCount(blocks []Block) int {
	count := 0
	for _, block := range blocks {
		count += 1 + manuscriptBlockCount(block.Children)
	}

	return count
}

func manuscriptHeight(blocks []Block) int {
	height := 0
	for _, block := range blocks {
		height = max(height, 1+manuscriptHeight(block.Children))
	}

	return height
}

func collectBlockIDs(blocks []Block, ids map[string]struct{}) {
	for _, block := range blocks {
		ids[block.ID] = struct{}{}
		collectBlockIDs(block.Children, ids)
	}
}

func newPastedBlockID(used map[string]struct{}) (string, error) {
	for range maxBlocks {
		id, err := newBlockID()
		if err != nil {
			return "", err
		}
		if _, exists := used[id]; exists {
			continue
		}
		used[id] = struct{}{}

		return id, nil
	}

	return "", fmt.Errorf("%w: could not allocate a unique block ID", errInvalidManifest)
}

func (project *Project) copyPastedBlocks(
	ctx context.Context,
	blocks []Block,
	contents map[string]string,
	paths *pastePathAllocator,
	usedIDs map[string]struct{},
	created *[]string,
) ([]Block, error) {
	if blocks == nil {
		return nil, nil
	}
	copies := make([]Block, len(blocks))
	for index, source := range blocks {
		copied, err := project.copyPastedBlock(ctx, source, contents, paths, usedIDs, created)
		if err != nil {
			return nil, err
		}
		copies[index] = copied
	}

	return copies, nil
}

func (project *Project) copyPastedBlock(
	ctx context.Context,
	source Block,
	contents map[string]string,
	paths *pastePathAllocator,
	usedIDs map[string]struct{},
	created *[]string,
) (Block, error) {
	id, err := newPastedBlockID(usedIDs)
	if err != nil {
		return Block{}, err
	}
	copied := source
	copied.ID = id
	switch source.Type {
	case MarkdownBlock:
		err = project.copyPastedText(ctx, &copied, contents, paths, created)
	case GroupBlock:
		copied.Path = ""
		copied.Export = nil
		copied.Children, err = project.copyPastedBlocks(
			ctx, source.Children, contents, paths, usedIDs, created,
		)
	default:
		err = fmt.Errorf("%w: unsupported captured block type %q", errInvalidManifest, source.Type)
	}
	if err != nil {
		return Block{}, err
	}

	return copied, nil
}

func (project *Project) copyPastedText(
	ctx context.Context,
	copied *Block,
	contents map[string]string,
	paths *pastePathAllocator,
	created *[]string,
) error {
	content, exists := contents[copied.Path]
	if !exists {
		return fmt.Errorf("%w: captured Markdown for %q is missing", errInvalidManifest, copied.Path)
	}
	if copied.Export == nil {
		return fmt.Errorf("%w: captured Markdown for %q has no export flag", errInvalidManifest, copied.Path)
	}
	name, err := paths.create(ctx)
	if err != nil {
		return err
	}
	*created = append(*created, name)
	err = writeKeepingMode(project.root, name, []byte(content), atomicWrite)
	if err != nil {
		return err
	}
	exported := *copied.Export
	copied.Children = nil
	copied.Path = name
	copied.Export = &exported

	return nil
}

type pastePathAllocator struct {
	project  *Project
	occupied map[string]struct{}
	next     int
}

func newPastePathAllocator(project *Project) (*pastePathAllocator, error) {
	err := project.ensureContentDirectory()
	if err != nil {
		return nil, err
	}
	occupied := make(map[string]struct{}, len(project.chapters))
	for name := range project.chapters {
		occupied[strings.ToLower(name)] = struct{}{}
	}

	return &pastePathAllocator{project: project, occupied: occupied, next: 1}, nil
}

func (allocator *pastePathAllocator) create(ctx context.Context) (string, error) {
	for number := allocator.next; number <= maxBlocks+1; number++ {
		name, created, err := allocator.tryCreate(ctx, number)
		if created {
			allocator.next = number + 1

			return name, nil
		}
		if err != nil {
			return "", err
		}
	}

	return "", fmt.Errorf("%w: no available filename for pasted text", errInvalidProjectFile)
}

func (allocator *pastePathAllocator) tryCreate(
	ctx context.Context, number int,
) (string, bool, error) {
	err := ctx.Err()
	if err != nil {
		return "", false, fmt.Errorf("create pasted text: %w", err)
	}
	name := fmt.Sprintf("%s/Text %d.md", contentDirectory, number)
	key := strings.ToLower(name)
	if _, occupied := allocator.occupied[key]; occupied {
		return "", false, nil
	}
	err = atomicCreateEmpty(allocator.project.root, filepath.FromSlash(name), 0o600)
	if errors.Is(err, os.ErrExist) {
		allocator.occupied[key] = struct{}{}

		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("create pasted text: %w", err)
	}
	allocator.occupied[key] = struct{}{}

	return name, true, nil
}

func (project *Project) removePastedFiles(files []string) error {
	var err error
	for _, name := range slices.Backward(files) {
		removeErr := project.root.Remove(filepath.FromSlash(name))
		if errors.Is(removeErr, os.ErrNotExist) {
			continue
		}
		if removeErr != nil {
			removeErr = fmt.Errorf("remove pasted file %q: %w", name, removeErr)
		}
		err = errors.Join(err, removeErr)
	}

	return err
}

func addPastedChapters(block Block, chapters map[string]struct{}) {
	if block.Type == MarkdownBlock {
		chapters[block.Path] = struct{}{}

		return
	}
	for _, child := range block.Children {
		addPastedChapters(child, chapters)
	}
}

func pasteAddresses(parent []int, start, count int) [][]int {
	addresses := make([][]int, count)
	for offset := range addresses {
		addresses[offset] = append(slices.Clone(parent), start+offset)
	}

	return addresses
}
