package project

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode"
)

// BlockCreation requests a block at the root, inside the selected group, or after the selected text.
// Anchor is the zero-based address of the selected block; an empty anchor targets the root.
// After inserts a sibling even when the anchor is a Group. To set DisplayName,
// leave the legacy Title empty. DisplayName follows the block-name rules; an
// explicit blank value stores the blank display name.
type BlockCreation struct {
	Type        string  `json:"type"`
	Title       string  `json:"title,omitempty"`
	DisplayName *string `json:"displayName,omitempty"`
	Anchor      []int   `json:"anchor,omitempty"`
	After       bool    `json:"after,omitempty"`
}

// creationName is a block name resolved from the legacy Title or an explicit
// DisplayName. Explicit values are already normalized and may be blank.
type creationName struct {
	value    string
	explicit bool
}

// resolveCreationName rejects requests that set both name fields and normalizes
// an explicit DisplayName before any file or manifest write. A nil DisplayName
// keeps the legacy Title behavior for existing callers.
func resolveCreationName(displayName *string, legacyTitle string) (creationName, error) {
	if displayName == nil {
		return creationName{value: legacyTitle}, nil
	}
	if legacyTitle != "" {
		return creationName{}, fmt.Errorf(
			"%w: block creation cannot combine title with displayName", errInvalidManifest,
		)
	}
	name, err := normalizeBlockName(*displayName)
	if err != nil {
		return creationName{}, err
	}

	return creationName{value: name, explicit: true}, nil
}

// BlockAddition returns the saved manifest and the address of the new block.
type BlockAddition struct {
	Manifest Manifest `json:"manifest"`
	Address  []int    `json:"address"`
}

// AddBlock creates and saves one manuscript block, without replacing any existing Markdown file.
func (project *Project) AddBlock(ctx context.Context, request BlockCreation, now time.Time) (BlockAddition, error) {
	return project.addBlockWithWriter(ctx, request, now, atomicWrite)
}

func (project *Project) addBlockWithWriter(
	ctx context.Context, request BlockCreation, now time.Time, writeManifest replaceFile,
) (BlockAddition, error) {
	project.mutex.Lock()
	defer project.mutex.Unlock()

	name, err := resolveCreationName(request.DisplayName, request.Title)
	if err != nil {
		return BlockAddition{}, err
	}
	next := project.manifest
	next.Manuscript = cloneBlocks(next.Manuscript)
	siblings, address, err := request.insertionPoint(&next.Manuscript)
	if err != nil {
		return BlockAddition{}, err
	}
	err = project.checkManifestVersion(ctx)
	if err != nil {
		return BlockAddition{}, err
	}

	block, err := project.createBlock(ctx, request.Type, name)
	if err != nil {
		return BlockAddition{}, err
	}
	*siblings = slices.Insert(*siblings, address[len(address)-1], block)
	next.LastSaved = now.UTC()
	err = project.saveOutline(ctx, next, writeManifest)
	if err != nil {
		return BlockAddition{}, project.rollbackNewBlock(block, err)
	}

	if block.Path != "" {
		project.chapters[block.Path] = struct{}{}
	}
	next.Manuscript = cloneBlocks(next.Manuscript)

	return BlockAddition{Manifest: next, Address: address}, nil
}

// rollbackNewBlock removes a Text file created before a failed manifest write.
func (project *Project) rollbackNewBlock(block Block, writeErr error) error {
	if block.Path == "" {
		return writeErr
	}

	return errors.Join(writeErr, project.root.Remove(filepath.FromSlash(block.Path)))
}

func (project *Project) createBlock(
	ctx context.Context, blockType string, name creationName,
) (Block, error) {
	id, err := newBlockID()
	if err != nil {
		return Block{}, err
	}
	switch blockType {
	case GroupBlock:
		return project.createGroupBlock(id, name)
	case MarkdownBlock:
		return project.createTextBlock(ctx, id, name)
	default:
		return Block{}, fmt.Errorf("%w: invalid new manuscript block", errInvalidManifest)
	}
}

func (project *Project) createGroupBlock(id string, name creationName) (Block, error) {
	title := name.value
	if !name.explicit {
		// Legacy Title keeps auto-numbering for blank names and rejects control
		// characters before trimming can hide them.
		if strings.ContainsFunc(title, unicode.IsControl) {
			return Block{}, fmt.Errorf("%w: block name contains control characters", errInvalidManifest)
		}
		title = strings.TrimSpace(title)
		if title == "" {
			title = defaultGroupTitle(project.manifest.Manuscript)
		}
	}
	title, err := normalizeBlockName(title)
	if err != nil {
		return Block{}, err
	}

	return Block{ID: id, Type: GroupBlock, Title: title}, nil
}

func (project *Project) createTextBlock(ctx context.Context, id string, name creationName) (Block, error) {
	title := ""
	if name.explicit {
		title = name.value
	} else {
		if strings.ContainsFunc(name.value, unicode.IsControl) {
			return Block{}, fmt.Errorf("%w: block name contains control characters", errInvalidManifest)
		}
		if strings.TrimSpace(name.value) != "" {
			return Block{}, fmt.Errorf("%w: invalid new manuscript block", errInvalidManifest)
		}
	}
	filename, err := project.createText(ctx)
	if err != nil {
		return Block{}, err
	}

	return Block{ID: id, Type: MarkdownBlock, Title: title, Path: filename, Export: new(true)}, nil
}

func defaultGroupTitle(blocks []Block) string {
	titles := make(map[string]struct{})
	collectGroupTitles(blocks, titles, maxTreeDepth)
	for number := 1; number <= len(titles); number++ {
		title := fmt.Sprintf("Group %d", number)
		if _, used := titles[title]; !used {
			return title
		}
	}

	return fmt.Sprintf("Group %d", len(titles)+1)
}

func collectGroupTitles(blocks []Block, titles map[string]struct{}, remainingDepth int) {
	if remainingDepth == 0 {
		return
	}
	for _, block := range blocks {
		if block.Type == GroupBlock {
			titles[block.Title] = struct{}{}
			collectGroupTitles(block.Children, titles, remainingDepth-1)
		}
	}
}

func (request BlockCreation) insertionPoint(blocks *[]Block) (*[]Block, []int, error) {
	if !request.After {
		return insertionPoint(blocks, request.Anchor)
	}
	siblings, err := siblingsAt(blocks, request.Anchor)
	if err != nil {
		return nil, nil, err
	}
	address := slices.Clone(request.Anchor)
	address[len(address)-1]++

	return siblings, address, nil
}

func insertionPoint(siblings *[]Block, anchor []int) (*[]Block, []int, error) {
	if len(anchor) > maxTreeDepth {
		return nil, nil, fmt.Errorf("%w: manuscript address is too deep", errInvalidManifest)
	}
	if len(anchor) == 0 {
		return siblings, []int{len(*siblings)}, nil
	}
	index := anchor[0]
	if index < 0 || index >= len(*siblings) {
		return nil, nil, fmt.Errorf("%w: manuscript address no longer exists", errInvalidManifest)
	}
	block := &(*siblings)[index]
	if block.Type == GroupBlock {
		children, address, err := insertionPoint(&block.Children, anchor[1:])
		return children, append([]int{index}, address...), err
	}
	if len(anchor) != 1 {
		return nil, nil, fmt.Errorf("%w: text cannot contain manuscript blocks", errInvalidManifest)
	}

	return siblings, []int{index + 1}, nil
}

func (project *Project) createText(ctx context.Context) (string, error) {
	err := project.ensureContentDirectory()
	if err != nil {
		return "", err
	}
	occupied := make(map[string]struct{}, len(project.chapters))
	for name := range project.chapters {
		occupied[strings.ToLower(name)] = struct{}{}
	}
	for number := 1; number <= maxBlocks+1; number++ {
		err = ctx.Err()
		if err != nil {
			return "", fmt.Errorf("create text: %w", err)
		}
		name, createErr := project.tryCreateText(number, occupied)
		if !errors.Is(createErr, os.ErrExist) {
			return name, createErr
		}
	}

	return "", fmt.Errorf("%w: no available filename for new text", errInvalidProjectFile)
}

func (project *Project) tryCreateText(number int, occupied map[string]struct{}) (string, error) {
	name := fmt.Sprintf("%s/Text %d.md", contentDirectory, number)
	if _, exists := occupied[strings.ToLower(name)]; exists {
		return "", fmt.Errorf("create text %q: %w", name, os.ErrExist)
	}
	err := atomicCreateEmpty(project.root, filepath.FromSlash(name), 0o600)
	if err != nil {
		return "", fmt.Errorf("create text: %w", err)
	}

	return name, nil
}

func (project *Project) ensureContentDirectory() error {
	err := project.root.Mkdir(contentDirectory, 0o750)
	if err != nil && !errors.Is(err, os.ErrExist) {
		return fmt.Errorf("create content directory: %w", err)
	}
	info, err := project.root.Lstat(contentDirectory)
	if err != nil {
		return fmt.Errorf("inspect content directory: %w", err)
	}
	if !info.IsDir() {
		return fmt.Errorf("%w: %q is not a project directory", errInvalidProjectFile, contentDirectory)
	}

	return nil
}

func (project *Project) saveOutline(ctx context.Context, next Manifest, writeManifest replaceFile) error {
	data, err := EncodeManifest(next)
	if err != nil {
		return err
	}
	err = project.checkManifestVersion(ctx)
	if err != nil {
		return err
	}
	err = writeKeepingMode(project.root, manifestFilename, data, writeManifest)
	if err != nil {
		return err
	}
	project.manifest = next
	project.manifestHash = sha256.Sum256(data)

	return nil
}
