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
	manifestVersion = 1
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

	validation := treeValidation{paths: make(map[string]struct{})}

	return validation.check(manifest.Manuscript, 1)
}

type treeValidation struct {
	count int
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
	switch block.Type {
	case GroupBlock:
		if strings.TrimSpace(block.Title) == "" || block.Path != "" || block.Export != nil {
			return fmt.Errorf("%w: group requires a title and cannot have a path or export flag", errInvalidManifest)
		}

		return validation.check(block.Children, depth+1)
	case MarkdownBlock:
		if block.Title != "" || block.Children != nil || block.Export == nil {
			return fmt.Errorf("%w: markdown needs export and cannot have a title or children", errInvalidManifest)
		}

		return validation.addPath(block.Path)
	default:
		return fmt.Errorf("%w: unsupported manuscript block type %q", errInvalidManifest, block.Type)
	}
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
