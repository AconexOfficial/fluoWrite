// Package project manages fluoWrite project folders and manifests.
package project

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strings"
	"time"
)

const (
	manifestVersion = 2
	maxTreeDepth    = 32
	maxBlocks       = 4096
)

var (
	errInvalidManifest    = errors.New("invalid project manifest")
	errUnsupportedVersion = errors.New("unsupported project manifest version")
)

const (
	// GroupBlock contains an ordered list of manuscript blocks.
	GroupBlock = "group"
	// MarkdownBlock references a Markdown file and records its export setting.
	MarkdownBlock = "markdown"
)

// Block is a group or a Markdown entry, distinguished by Type.
type Block struct {
	ID       string  `json:"id"                 yaml:"id"`
	Type     string  `json:"type"               yaml:"type"`
	Title    string  `json:"title,omitempty"    yaml:"title,omitempty"`
	Children []Block `json:"children,omitempty" yaml:"children,omitempty"`
	Path     string  `json:"path,omitempty"     yaml:"path,omitempty"`
	Export   *bool   `json:"export,omitempty"   yaml:"export,omitempty"`
}

// Manifest describes the project and the order of its manuscript blocks.
type Manifest struct {
	Version    int       `json:"version"    yaml:"version"`
	LastSaved  time.Time `json:"lastSaved"  yaml:"lastSaved"`
	Title      string    `json:"title"      yaml:"title"`
	Manuscript []Block   `json:"manuscript" yaml:"manuscript"`
}

func (manifest Manifest) validate() error {
	switch {
	case manifest.Version != manifestVersion:
		return fmt.Errorf("%w: %d", errUnsupportedVersion, manifest.Version)
	case manifest.LastSaved.IsZero():
		return fmt.Errorf("%w: lastSaved timestamp is required", errInvalidManifest)
	case strings.TrimSpace(manifest.Title) == "":
		return fmt.Errorf("%w: title is required", errInvalidManifest)
	}

	validation := treeValidation{
		ids:   make(map[string]struct{}),
		paths: make(map[string]struct{}),
	}

	return validation.check(manifest.Manuscript, 1)
}

type treeValidation struct {
	count int
	ids   map[string]struct{}
	paths map[string]struct{}
}

func (validation *treeValidation) check(blocks []Block, depth int) error {
	if len(blocks) == 0 {
		return nil
	}
	if depth > maxTreeDepth || len(blocks) > maxBlocks-validation.count {
		return fmt.Errorf("%w: manuscript exceeds the maximum block count or nesting depth", errInvalidManifest)
	}

	validation.count += len(blocks)
	for index, block := range blocks {
		err := validation.checkBlock(block, depth)
		if err != nil {
			return fmt.Errorf("manuscript block %d at depth %d: %w", index+1, depth, err)
		}
	}

	return nil
}

func (validation *treeValidation) checkBlock(block Block, depth int) error {
	err := validation.addID(block.ID)
	if err != nil {
		return err
	}
	switch block.Type {
	case GroupBlock:
		return validation.checkGroup(block, depth)
	case MarkdownBlock:
		return validation.checkMarkdown(block)
	default:
		return fmt.Errorf("%w: unsupported manuscript block type %q", errInvalidManifest, block.Type)
	}
}

func (validation *treeValidation) checkGroup(block Block, depth int) error {
	if block.Path != "" || block.Export != nil {
		return fmt.Errorf("%w: group cannot have a path or export flag", errInvalidManifest)
	}
	if block.Title == "" {
		return fmt.Errorf("%w: group name is required", errInvalidManifest)
	}
	err := validateBlockName(block.Title)
	if err != nil {
		return err
	}

	return validation.check(block.Children, depth+1)
}

func (validation *treeValidation) checkMarkdown(block Block) error {
	if block.Children != nil || block.Export == nil {
		return fmt.Errorf("%w: markdown needs export and cannot have children", errInvalidManifest)
	}
	err := validateBlockName(block.Title)
	if err != nil {
		return err
	}

	return validation.addPath(block.Path)
}

func (validation *treeValidation) addID(id string) error {
	if !validBlockID(id) {
		return fmt.Errorf("%w: invalid block ID %q", errInvalidManifest, id)
	}
	if _, exists := validation.ids[id]; exists {
		return fmt.Errorf("%w: duplicate block ID %q", errInvalidManifest, id)
	}
	validation.ids[id] = struct{}{}

	return nil
}

func (validation *treeValidation) addPath(filePath string) error {
	isMarkdown := strings.EqualFold(path.Ext(filePath), ".md")
	if !fs.ValidPath(filePath) || strings.ContainsAny(filePath, "\\:\x00") || !isMarkdown {
		return fmt.Errorf("%w: invalid project-relative Markdown path %q", errInvalidManifest, filePath)
	}

	key := strings.ToLower(filePath)
	if _, exists := validation.paths[key]; exists {
		return fmt.Errorf("%w: duplicate Markdown path %q", errInvalidManifest, filePath)
	}
	validation.paths[key] = struct{}{}

	return nil
}
