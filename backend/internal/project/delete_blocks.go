package project

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"
	"strconv"
	"time"
)

const trashBucket = "trash"

// BlockDeletion identifies selected outline addresses and the latest edits for affected Text.
type BlockDeletion struct {
	Addresses [][]int     `json:"addresses"`
	Changes   SaveChanges `json:"changes"`
}

// BlockDeletionResult includes the committed outline and any post-commit cleanup warning.
type BlockDeletionResult struct {
	Manifest Manifest `json:"manifest"`
	Warning  string   `json:"warning,omitempty"`
}

type deletedBlock struct {
	Address []int `json:"address"`
	Block   Block `json:"block"`
}

type trashFile struct {
	Path string `json:"path"`
	File string `json:"file"`
	hash [sha256.Size]byte
}

type trashMetadata struct {
	Blocks []deletedBlock `json:"blocks"`
	Files  []trashFile    `json:"files"`
}

// DeleteBlocks archives the selection before committing its removal from the outline.
func (project *Project) DeleteBlocks(
	ctx context.Context, request BlockDeletion, now time.Time,
) (BlockDeletionResult, error) {
	project.mutex.Lock()
	defer project.mutex.Unlock()

	if len(request.Addresses) == 0 || len(request.Addresses) > maxBlocks {
		return BlockDeletionResult{}, fmt.Errorf("%w: invalid deletion selection size", errInvalidManifest)
	}
	err := project.checkCachePaths(cacheDirectory)
	if err != nil {
		return BlockDeletionResult{}, err
	}
	next, _, err := project.prepareSave(request.Changes)
	if err != nil {
		return BlockDeletionResult{}, err
	}
	removed, err := extractDeletedBlocks(&next.Manuscript, request.Addresses)
	if err != nil {
		return BlockDeletionResult{}, err
	}
	err = removeDeletedBlocks(&next.Manuscript, removed)
	if err != nil {
		return BlockDeletionResult{}, err
	}
	return project.commitDeletion(ctx, next, removed, request.Changes.Chapter, now)
}

func extractDeletedBlocks(blocks *[]Block, addresses [][]int) ([]deletedBlock, error) {
	ordered := slices.Clone(addresses)
	slices.SortFunc(ordered, slices.Compare[[]int, int])
	var removed []deletedBlock
	var previous []int
	for _, address := range ordered {
		siblings, err := siblingsAt(blocks, address)
		if err != nil {
			return nil, err
		}
		if len(previous) > 0 && slices.Equal(previous, address[:min(len(previous), len(address))]) {
			continue
		}
		removed = append(removed, deletedBlock{Address: address, Block: (*siblings)[address[len(address)-1]]})
		previous = address
	}
	return removed, nil
}

func removeDeletedBlocks(blocks *[]Block, removed []deletedBlock) error {
	for _, item := range slices.Backward(removed) {
		siblings, err := siblingsAt(blocks, item.Address)
		if err != nil {
			return err
		}
		index := item.Address[len(item.Address)-1]
		*siblings = slices.Delete(*siblings, index, index+1)
	}
	return nil
}

func (project *Project) commitDeletion(
	ctx context.Context, next Manifest, removed []deletedBlock, edit *ChapterEdit, now time.Time,
) (BlockDeletionResult, error) {
	cache := projectCache{root: project.root}
	entry, err := cache.begin(trashBucket)
	if err != nil {
		return BlockDeletionResult{}, fmt.Errorf("create trash entry: %w", err)
	}
	files, err := project.archiveDeletion(ctx, entry, removed, edit)
	if err != nil {
		return BlockDeletionResult{}, fmt.Errorf("archive deletion: %w", err)
	}
	next.LastSaved = now.UTC()
	err = project.saveOutline(ctx, next, atomicWrite)
	if err != nil {
		return BlockDeletionResult{}, err
	}

	result := BlockDeletionResult{Manifest: next}
	result.Manifest.Manuscript = cloneBlocks(next.Manuscript)
	project.forgetDeletedChapters(files)
	err = project.finishDeletion(ctx, cache, entry, files)
	if err != nil {
		result.Warning = err.Error()
	}
	return result, nil
}

func (project *Project) forgetDeletedChapters(files []trashFile) {
	for _, file := range files {
		delete(project.chapters, file.Path)
		if project.pending != nil && project.pending.path == file.Path {
			project.pending = nil
		}
	}
}

func (project *Project) archiveDeletion(
	ctx context.Context, entry string, removed []deletedBlock, edit *ChapterEdit,
) ([]trashFile, error) {
	paths := make(map[string]struct{})
	for _, item := range removed {
		listChapters([]Block{item.Block}, paths)
	}
	if edit != nil && !containsChapter(paths, edit.Path) {
		return nil, fmt.Errorf("%w: draft is outside deletion selection", errInvalidManifest)
	}
	metadata := trashMetadata{Blocks: removed}
	for name := range paths {
		file, err := project.archiveTrashFile(ctx, entry, name, len(metadata.Files), edit)
		if err != nil {
			return nil, err
		}
		metadata.Files = append(metadata.Files, file)
	}
	data, err := json.MarshalIndent(metadata, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode trash metadata: %w", err)
	}
	return metadata.Files, atomicWrite(project.root, filepath.Join(entry, "entry.json"), data, 0o600)
}

func containsChapter(paths map[string]struct{}, name string) bool {
	_, exists := paths[name]
	return exists
}

func (project *Project) archiveTrashFile(
	ctx context.Context, entry, name string, index int, edit *ChapterEdit,
) (trashFile, error) {
	current, err := project.readListedChapter(ctx, name)
	if err != nil {
		return trashFile{}, err
	}
	file := trashFile{Path: name, File: strconv.Itoa(index) + ".md", hash: sha256.Sum256([]byte(current))}
	if edit != nil && edit.Path == name {
		if current != edit.Original && !project.matchesPending(name, current) {
			return trashFile{}, fmt.Errorf("%w: %q", errExternalEdit, name)
		}
		current = edit.Text
	}
	return file, atomicWrite(project.root, filepath.Join(entry, file.File), []byte(current), 0o600)
}

func (project *Project) finishDeletion(ctx context.Context, cache projectCache, entry string, files []trashFile) error {
	for _, file := range files {
		current, err := readProjectFile(ctx, project.root, file.Path, maxMarkdownBytes)
		if err != nil {
			return err
		}
		if sha256.Sum256(current) != file.hash {
			return fmt.Errorf("%w: %q", errExternalEdit, file.Path)
		}
		err = project.root.Remove(filepath.FromSlash(file.Path))
		if err != nil {
			return fmt.Errorf("remove archived manuscript file %q: %w", file.Path, err)
		}
	}
	return cache.complete(entry)
}
