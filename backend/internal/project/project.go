package project

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"slices"
	"sync"
)

const manifestFilename = "project.yaml"

var errUnknownChapter = errors.New("file is not in the manuscript")

// Project owns a directory handle and the currently loaded project manifest.
type Project struct {
	root         *os.Root
	mutex        sync.Mutex
	manifest     Manifest
	manifestHash [sha256.Size]byte
	chapters     map[string]struct{}
	pending      *chapterWrite
	copySnapshot *BlockSnapshot
}

type chapterWrite struct {
	path string
	hash [sha256.Size]byte
}

// Open loads a project manifest and verifies that all listed Markdown files exist.
// The caller owns the returned project and must close it.
func Open(ctx context.Context, folder string) (*Project, error) {
	root, err := os.OpenRoot(folder)
	if err != nil {
		return nil, fmt.Errorf("open project folder: %w", err)
	}

	return loadProject(ctx, root)
}

func loadProject(ctx context.Context, root *os.Root) (*Project, error) {
	current, err := openProject(ctx, root)
	if err != nil {
		return nil, errors.Join(err, root.Close())
	}

	return current, nil
}

func openProject(ctx context.Context, root *os.Root) (*Project, error) {
	data, err := readProjectFile(ctx, root, manifestFilename, maxManifestBytes)
	if err != nil {
		return nil, err
	}
	manifest, err := DecodeManifest(data)
	if err != nil {
		return nil, err
	}

	chapters := make(map[string]struct{})
	listChapters(manifest.Manuscript, chapters)
	err = checkChapters(ctx, root, chapters)
	if err != nil {
		return nil, err
	}

	return &Project{
		root: root, manifest: manifest, manifestHash: sha256.Sum256(data), chapters: chapters,
	}, nil
}

func listChapters(blocks []Block, chapters map[string]struct{}) {
	for _, block := range blocks {
		if block.Type == GroupBlock {
			listChapters(block.Children, chapters)
			continue
		}
		chapters[block.Path] = struct{}{}
	}
}

func checkChapters(ctx context.Context, root *os.Root, chapters map[string]struct{}) error {
	for chapter := range chapters {
		err := ctx.Err()
		if err != nil {
			return fmt.Errorf("open project manuscript: %w", err)
		}
		err = checkProjectFile(root, chapter)
		if err != nil {
			return err
		}
	}

	return nil
}

// Manifest returns a copy of the project's current manifest.
func (project *Project) Manifest() Manifest {
	project.mutex.Lock()
	defer project.mutex.Unlock()

	manifest := project.manifest
	manifest.Manuscript = cloneBlocks(manifest.Manuscript)

	return manifest
}

func cloneBlocks(blocks []Block) []Block {
	cloned := slices.Clone(blocks)
	for index := range cloned {
		block := &cloned[index]
		block.Children = cloneBlocks(block.Children)
		if block.Export != nil {
			block.Export = new(*block.Export)
		}
	}

	return cloned
}

// Close releases the project's directory handle.
func (project *Project) Close() error {
	project.mutex.Lock()
	defer project.mutex.Unlock()

	project.copySnapshot = nil
	err := project.root.Close()
	if err != nil {
		return fmt.Errorf("close project folder: %w", err)
	}

	return nil
}
