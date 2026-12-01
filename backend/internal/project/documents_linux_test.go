//go:build linux

package project_test

import (
	"fluowrite/backend/internal/project"
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultDirectoryRelativeXDGUsesHome(t *testing.T) {
	home := t.TempDir()
	working := t.TempDir()
	writeUserDirsFixture(t, filepath.Join(home, ".config"), `XDG_DOCUMENTS_DIR="$HOME/HomeDocuments"`+"\n")
	writeUserDirsFixture(t, filepath.Join(working, ".config"), `XDG_DOCUMENTS_DIR="$HOME/WorkingConfigDocuments"`+"\n")
	writeUserDirsFixture(t, filepath.Join(working, "relative-xdg"), `XDG_DOCUMENTS_DIR="$HOME/WorkingDocuments"`+"\n")
	t.Chdir(working)
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", "relative-xdg")

	got, err := project.DefaultDirectory()
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(home, "HomeDocuments", "fluoWrite", "Projects"); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func writeUserDirsFixture(t *testing.T, dir, body string) {
	t.Helper()
	err := os.MkdirAll(dir, 0o750)
	if err != nil {
		t.Fatal(err)
	}
	err = os.WriteFile(filepath.Join(dir, "user-dirs.dirs"), []byte(body), 0o600)
	if err != nil {
		t.Fatal(err)
	}
}
