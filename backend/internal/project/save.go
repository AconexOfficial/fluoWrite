package project

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"
	"unicode/utf8"
)

var (
	errExternalEdit = errors.New("file has changed outside fluoWrite")
	errPartialSave  = errors.New("chapter was written but project manifest was not saved")
)

// ChapterEdit is a proposed replacement for the chapter text returned by ReadMarkdown.
type ChapterEdit struct {
	Path     string `json:"path"`
	Original string `json:"original"`
	Text     string `json:"text"`
}

// SaveChanges contains the optional chapter replacement and new export values keyed by Markdown path.
type SaveChanges struct {
	Chapter *ChapterEdit    `json:"chapter,omitempty"`
	Export  map[string]bool `json:"export,omitempty"`
}

type replaceFile func(*os.Root, string, []byte, fs.FileMode) error

// Save persists a chapter edit and outline export changes. It only updates
// lastSaved after all requested writes finish; a partial save can be retried.
func (project *Project) Save(ctx context.Context, changes SaveChanges, now time.Time) (Manifest, error) {
	return project.saveWithWriter(ctx, changes, now, atomicWrite)
}

func (project *Project) saveWithWriter(
	ctx context.Context, changes SaveChanges, now time.Time, write replaceFile,
) (Manifest, error) {
	project.mutex.Lock()
	defer project.mutex.Unlock()

	next, updated, err := project.prepareSave(changes)
	if err != nil {
		return Manifest{}, err
	}
	if !updated {
		return next, nil
	}
	next.LastSaved = now.UTC()
	data, err := EncodeManifest(next)
	if err != nil {
		return Manifest{}, err
	}
	err = project.checkManifestVersion(ctx)
	if err != nil {
		return Manifest{}, err
	}
	err = project.writeChapter(ctx, changes.Chapter, write)
	if err != nil {
		return Manifest{}, err
	}
	err = writeKeepingMode(project.root, manifestFilename, data, write)
	if err != nil {
		return Manifest{}, project.manifestWriteError(err)
	}
	project.manifest = next
	project.manifestHash = sha256.Sum256(data)
	project.pending = nil

	next.Manuscript = cloneBlocks(next.Manuscript)

	return next, nil
}

func (project *Project) prepareSave(changes SaveChanges) (Manifest, bool, error) {
	err := project.validateExportPaths(changes.Export)
	if err != nil {
		return Manifest{}, false, err
	}
	if edit := changes.Chapter; edit != nil {
		err = project.validateEdit(edit)
		if err != nil {
			return Manifest{}, false, err
		}
	}

	next := project.manifest
	next.Manuscript = cloneBlocks(next.Manuscript)
	exportChanged := applyExportChanges(next.Manuscript, changes.Export)
	chapterChanged := changes.Chapter != nil && changes.Chapter.Original != changes.Chapter.Text

	return next, exportChanged || chapterChanged || project.pending != nil, nil
}

func (project *Project) validateExportPaths(updates map[string]bool) error {
	for name := range updates {
		if _, listed := project.chapters[name]; !listed {
			return fmt.Errorf("%w: %q", errUnknownChapter, name)
		}
	}

	return nil
}

func (project *Project) validateEdit(edit *ChapterEdit) error {
	if _, listed := project.chapters[edit.Path]; !listed {
		return fmt.Errorf("%w: %q", errUnknownChapter, edit.Path)
	}
	if len(edit.Text) > maxMarkdownBytes || len(edit.Original) > maxMarkdownBytes || !utf8.ValidString(edit.Text) {
		return fmt.Errorf("%w: %q must be UTF-8 and within the maximum size", errInvalidProjectFile, edit.Path)
	}

	return nil
}

func applyExportChanges(blocks []Block, updates map[string]bool) bool {
	var changed bool
	for index := range blocks {
		block := &blocks[index]
		if block.Type == GroupBlock {
			changed = applyExportChanges(block.Children, updates) || changed
			continue
		}
		if value, exists := updates[block.Path]; exists && value != *block.Export {
			block.Export = new(value)
			changed = true
		}
	}

	return changed
}

func (project *Project) checkManifestVersion(ctx context.Context) error {
	data, err := readProjectFile(ctx, project.root, manifestFilename, maxManifestBytes)
	if err != nil {
		return err
	}
	if sha256.Sum256(data) != project.manifestHash {
		return fmt.Errorf("%w: %q", errExternalEdit, manifestFilename)
	}

	return nil
}

func (project *Project) writeChapter(ctx context.Context, edit *ChapterEdit, write replaceFile) error {
	if edit == nil || !project.needsChapterWrite(edit) {
		return nil
	}
	current, err := project.readListedChapter(ctx, edit.Path)
	if err != nil {
		return err
	}
	if current != edit.Original && !project.matchesPending(edit.Path, current) {
		return fmt.Errorf("%w: %q", errExternalEdit, edit.Path)
	}
	if current == edit.Text {
		return nil
	}

	err = writeKeepingMode(project.root, edit.Path, []byte(edit.Text), write)
	if err != nil {
		return err
	}
	project.pending = &chapterWrite{path: edit.Path, hash: sha256.Sum256([]byte(edit.Text))}

	return nil
}

func (project *Project) needsChapterWrite(edit *ChapterEdit) bool {
	return edit.Original != edit.Text || (project.pending != nil && project.pending.path == edit.Path)
}

func (project *Project) matchesPending(name, current string) bool {
	pending := project.pending

	return pending != nil && pending.path == name && sha256.Sum256([]byte(current)) == pending.hash
}

func (project *Project) manifestWriteError(err error) error {
	if project.pending != nil {
		return errors.Join(errPartialSave, err)
	}

	return err
}

func writeKeepingMode(root *os.Root, filePath string, data []byte, write replaceFile) error {
	name := filepath.FromSlash(filePath)
	info, err := root.Lstat(name)
	if err != nil {
		return fmt.Errorf("inspect project file %q: %w", filePath, err)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("%w: %q is not a regular file", errInvalidProjectFile, filePath)
	}
	err = write(root, name, data, info.Mode().Perm())
	if err != nil {
		return fmt.Errorf("write project file %q: %w", filePath, err)
	}

	return nil
}
