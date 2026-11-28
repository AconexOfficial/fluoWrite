package project_test

import (
	"errors"
	"fluowrite/backend/internal/project"
	"fmt"
	"io/fs"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

const dummyPath = "content/Dummy.md"

func TestSaveOnlyUpdatesTimestampForChanges(t *testing.T) {
	book := openSaveFixture(t)
	original := book.Manifest().LastSaved
	now := original.Add(time.Minute)

	noChanges := project.SaveChanges{Export: map[string]bool{dummyPath: true}}
	unchanged, err := book.Save(t.Context(), noChanges, now)
	if err != nil || unchanged.LastSaved != original {
		t.Fatalf("unexpected no-op save: %v, %v", unchanged.LastSaved, err)
	}

	saved, err := book.Save(t.Context(), chapterEdit("draft", "revised"), now)
	if err != nil || saved.LastSaved != now {
		t.Fatalf("unexpected prose save: %v, %v", saved.LastSaved, err)
	}
	assertChapterText(t, book, "revised")

	flags := project.SaveChanges{Export: map[string]bool{dummyPath: false}}
	flagsSaved, err := book.Save(t.Context(), flags, now.Add(time.Minute))
	if err != nil || *flagsSaved.Manuscript[0].Export {
		t.Fatalf("failed to save export flag: %+v, %v", flagsSaved, err)
	}
}

func TestSaveRetainsPendingManifestAfterPartialWrite(t *testing.T) {
	book := openSaveFixture(t)
	original := book.Manifest().LastSaved
	now := original.Add(time.Minute)
	changes := chapterEdit("draft", "revised")
	changes.Export = map[string]bool{dummyPath: false}

	_, err := project.SaveWithWriterForTest(t.Context(), book, changes, now, failManifestWrite)
	if err == nil || !strings.Contains(err.Error(), "chapter was written but project manifest was not saved") {
		t.Fatalf("expected partial save, got %v", err)
	}
	assertChapterText(t, book, "revised")
	manifest := book.Manifest()
	if manifest.LastSaved != original || !*manifest.Manuscript[0].Export {
		t.Fatalf("failed manifest write changed state: %+v", manifest)
	}

	saved, err := book.Save(t.Context(), changes, now)
	if err != nil || saved.LastSaved != now || *saved.Manuscript[0].Export {
		t.Fatalf("retry did not finish partial save: %+v, %v", saved, err)
	}
}

func failManifestWrite(root *os.Root, name string, data []byte, mode fs.FileMode) error {
	if name == "project.yaml" {
		return fs.ErrPermission
	}

	err := root.WriteFile(name, data, mode)
	if err != nil {
		return fmt.Errorf("write chapter fixture: %w", err)
	}

	return nil
}

func TestSaveRejectsExternalEdits(t *testing.T) {
	folder := projectFixture(t)
	writeFixture(t, folder, dummyPath, "draft")
	book := openFixture(t, folder)
	writeFixture(t, folder, dummyPath, "cloud edit")
	_, err := book.Save(t.Context(), chapterEdit("draft", "in-app edit"), time.Now())
	if err == nil || !strings.Contains(err.Error(), "changed outside") {
		t.Fatalf("expected external edit error, got %v", err)
	}
	assertChapterText(t, book, "cloud edit")

	writeFixture(t, folder, "project.yaml", singleChapter+"# cloud edit\n")
	_, err = book.Save(t.Context(), chapterEdit("cloud edit", "in-app edit"), time.Now())
	if err == nil || !strings.Contains(err.Error(), "project.yaml") {
		t.Fatalf("expected manifest edit error, got %v", err)
	}
	assertChapterText(t, book, "cloud edit")
}

func TestConcurrentSavesDoNotOverwriteTheFirstWrite(t *testing.T) {
	book := openSaveFixture(t)
	var writers sync.WaitGroup
	results := make(chan error, 2)
	for _, text := range []string{"first revision", "second revision"} {
		writers.Go(func() {
			_, err := book.Save(t.Context(), chapterEdit("draft", text), time.Now())
			results <- err
		})
	}
	writers.Wait()
	close(results)

	first, second := <-results, <-results
	if (first == nil) == (second == nil) {
		t.Fatalf("expected exactly one successful save, got %v and %v", first, second)
	}
	if !strings.Contains(errors.Join(first, second).Error(), "changed outside") {
		t.Fatalf("expected stale revision error: %v and %v", first, second)
	}
}

func openSaveFixture(t *testing.T) *project.Project {
	t.Helper()
	folder := projectFixture(t)
	writeFixture(t, folder, dummyPath, "draft")

	return openFixture(t, folder)
}

func chapterEdit(original, text string) project.SaveChanges {
	return project.SaveChanges{Chapter: &project.ChapterEdit{Path: dummyPath, Original: original, Text: text}}
}

func assertChapterText(t *testing.T, book *project.Project, expected string) {
	t.Helper()
	text, err := book.ReadMarkdown(t.Context(), dummyPath)
	if err != nil || text != expected {
		t.Fatalf("chapter text is %q, %v; want %q", text, err, expected)
	}
}
