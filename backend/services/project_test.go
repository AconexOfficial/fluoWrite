package services_test

import (
	"fluowrite/backend/internal/project"
	"fluowrite/backend/services"
	"os"
	"path/filepath"
	"testing"
	"time"
)

const closeTestTitle = "Close Test"

func TestCloseProjectWithoutActiveProjectIsIdempotent(t *testing.T) {
	service := &services.ProjectService{}

	for attempt := range 2 {
		result, err := service.CloseProject()
		if err != nil {
			t.Fatalf("close attempt %d: %v", attempt+1, err)
		}
		if result.Warning != "" {
			t.Fatalf("close attempt %d: unexpected warning %q", attempt+1, result.Warning)
		}
	}
	if services.HasActiveProjectForTest(service) {
		t.Fatal("closing without an active project created one")
	}
}

func TestCloseProjectClearsActiveProjectAndAllowsReopen(t *testing.T) {
	library := t.TempDir()
	service := &services.ProjectService{}
	created := createTestProject(t, library, closeTestTitle)
	defer closeTestProject(t, created)
	activateTestProject(t, service, created)

	assertCloseSucceeds(t, service)
	_, err := service.ReadChapter(t.Context(), "content/Dummy.md")
	if !services.IsNoProjectErrorForTest(err) {
		t.Fatalf("read after close: got %v, want a no-project error", err)
	}

	reopened, err := project.Open(t.Context(), filepath.Join(library, closeTestTitle))
	if err != nil {
		t.Fatalf("reopen closed project: %v", err)
	}
	defer closeTestProject(t, reopened)
	activateTestProject(t, service, reopened)
	assertCloseSucceeds(t, service)
}

func TestServiceShutdownClosesActiveProject(t *testing.T) {
	service := &services.ProjectService{}
	created := createTestProject(t, t.TempDir(), closeTestTitle)
	defer closeTestProject(t, created)
	activateTestProject(t, service, created)

	for attempt := range 2 {
		err := service.ServiceShutdown()
		if err != nil {
			t.Fatalf("shutdown attempt %d: %v", attempt+1, err)
		}
		if services.HasActiveProjectForTest(service) {
			t.Fatalf("shutdown attempt %d left an active project", attempt+1)
		}
	}
}

func TestCloseProjectClearsActiveProjectWhenReleaseFails(t *testing.T) {
	service := &services.ProjectService{}
	created := createTestProject(t, t.TempDir(), closeTestTitle)
	defer closeTestProject(t, created)
	activateTestProject(t, service, created)

	result, err := services.CloseProjectWithReleaseErrorForTest(service, os.ErrClosed)
	if err != nil {
		t.Fatalf("completed close returned an error: %v", err)
	}
	want := "release active project: " + os.ErrClosed.Error()
	if result.Warning != want {
		t.Fatalf("close warning: got %q, want %q", result.Warning, want)
	}
	if services.HasActiveProjectForTest(service) {
		t.Fatal("close with a release warning left an active project")
	}
}

func activateTestProject(t *testing.T, service *services.ProjectService, opened *project.Project) {
	t.Helper()
	manifest, err := services.ActivateForTest(service, opened)
	if err != nil {
		t.Fatalf("activate project: %v", err)
	}
	if manifest.Title != closeTestTitle {
		t.Fatalf("active project title: got %q", manifest.Title)
	}
}

func assertCloseSucceeds(t *testing.T, service *services.ProjectService) {
	t.Helper()
	result, err := service.CloseProject()
	if err != nil || result.Warning != "" {
		t.Fatalf("close active project: result %+v, error %v", result, err)
	}
	if services.HasActiveProjectForTest(service) {
		t.Fatal("completed close left an active project")
	}
}

func createTestProject(t *testing.T, library, title string) *project.Project {
	t.Helper()
	created, err := project.Create(t.Context(), library, title, time.Now())
	if err != nil {
		t.Fatalf("create test project: %v", err)
	}

	return created
}

func closeTestProject(t *testing.T, opened *project.Project) {
	t.Helper()
	err := opened.Close()
	if err != nil {
		t.Errorf("close test project: %v", err)
	}
}
