package project_test

import (
	"errors"
	"fluowrite/backend/internal/project"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCreateProject(t *testing.T) {
	parent := t.TempDir()
	now := time.Date(2026, 11, 28, 19, 20, 21, 123, time.FixedZone("CET", 3600))
	book, err := project.Create(t.Context(), parent, " The Glass Harbor ", now)
	if err != nil {
		t.Fatal(err)
	}
	err = book.Close()
	if err != nil {
		t.Fatal(err)
	}
	folder := filepath.Join(parent, "The Glass Harbor")
	reopened := openFixture(t, folder)
	manifest := reopened.Manifest()
	assertStarterManifest(t, manifest, now)

	content, err := reopened.ReadMarkdown(t.Context(), "content/Dummy.md")
	if err != nil || content != "" {
		t.Fatalf("starter chapter must be empty; got %q, %v", content, err)
	}

	children, err := os.ReadDir(filepath.Join(folder, "content"))
	if err != nil || len(children) != 1 || children[0].Name() != "Dummy.md" {
		t.Fatalf("unexpected starter files: %v, %v", children, err)
	}
}

func assertStarterManifest(t *testing.T, manifest project.Manifest, now time.Time) {
	t.Helper()
	if manifest.Version != 2 || manifest.Title != "The Glass Harbor" || manifest.LastSaved != now.UTC() {
		t.Fatalf("unexpected starter manifest: %+v", manifest)
	}
	if len(manifest.Manuscript) != 1 || manifest.Manuscript[0].Type != project.MarkdownBlock ||
		manifest.Manuscript[0].Path != "content/Dummy.md" || !*manifest.Manuscript[0].Export ||
		!project.ValidBlockIDForTest(manifest.Manuscript[0].ID) {
		t.Fatalf("unexpected starter outline: %+v", manifest.Manuscript)
	}
}

func TestCreateDoesNotReplaceExistingProject(t *testing.T) {
	parent := t.TempDir()
	folder := filepath.Join(parent, "Existing")
	err := os.Mkdir(folder, 0o750)
	if err != nil {
		t.Fatal(err)
	}
	writeFixture(t, folder, "keep.md", "keep me")

	_, err = project.Create(t.Context(), parent, "Existing", time.Now())
	if !errors.Is(err, os.ErrExist) {
		t.Fatalf("expected project already exists, got %v", err)
	}
	files, err := os.ReadDir(folder)
	if err != nil || len(files) != 1 || files[0].Name() != "keep.md" {
		t.Fatalf("existing project was changed: %v, %v", files, err)
	}
}

func TestCreateRejectsInvalidFolderName(t *testing.T) {
	parent := t.TempDir()
	for _, title := range []string{
		" ", "../other", `C:\Draft`, "CON.txt", "name.", "two/names", "foo\nbar", strings.Repeat("é", 128),
	} {
		_, err := project.Create(t.Context(), parent, title, time.Now())
		if err == nil || !strings.Contains(err.Error(), "valid folder name") {
			t.Errorf("invalid title %q: %v", title, err)
		}
	}
}
