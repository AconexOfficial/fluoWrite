package services_test

import (
	"context"
	"encoding/json"
	"errors"
	"fluowrite/backend/internal/project"
	"fluowrite/backend/services"
	"fmt"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

const (
	clipboardGroupTitle         = "Clipboard Group"
	clipboardProjectTitle       = "Clipboard Test"
	clipboardSecondProjectTitle = "Clipboard Second Test"
)

func TestCopyManuscriptBlocksReportsInvalidSiblingAsTypedResult(t *testing.T) {
	service := newClipboardService(t)
	addClipboardGroup(t, service)

	err := service.CopyManuscriptBlocks(t.Context(), project.BlockSelection{
		Addresses: [][]int{{0}},
	})
	if err != nil {
		t.Fatalf("valid copy: %v", err)
	}
	err = service.CopyManuscriptBlocks(t.Context(), project.BlockSelection{
		Addresses: [][]int{{0}, {1, 0}},
	})
	assertInvalidSiblingError(t, err)

	pasted, err := service.PasteManuscriptBlocks(t.Context(), services.ManuscriptPasteRequest{
		RequestID: "preserved-copy",
		Addresses: [][]int{{1}},
	})
	if err != nil {
		t.Fatalf("paste preserved snapshot: %v", err)
	}
	if len(pasted.Manifest.Manuscript) != 3 {
		t.Fatalf("unexpected paste result: %+v", pasted.Manifest.Manuscript)
	}
}

func TestPasteManuscriptBlocksReportsInvalidSiblingAsTypedResult(t *testing.T) {
	service := newClipboardService(t)
	addClipboardGroup(t, service)
	captureClipboardRoot(t, service)

	_, err := service.PasteManuscriptBlocks(t.Context(), services.ManuscriptPasteRequest{
		RequestID: "invalid-destination",
		Addresses: [][]int{{0}, {1, 0}},
	})
	assertInvalidSiblingError(t, err)
	valid, err := service.PasteManuscriptBlocks(t.Context(), services.ManuscriptPasteRequest{
		RequestID: "valid-destination",
		Addresses: [][]int{{1}},
	})
	if err != nil || len(valid.Manifest.Manuscript) != 3 {
		t.Fatalf("valid destination: result %+v, error %v", valid, err)
	}
}

func TestPasteManuscriptBlocksReplaysCompletedRequest(t *testing.T) {
	service := newClipboardService(t)
	captureClipboardRoot(t, service)
	request := services.ManuscriptPasteRequest{
		RequestID: "paste-once",
		Addresses: [][]int{{0}},
	}
	first, err := service.PasteManuscriptBlocks(t.Context(), request)
	if err != nil || first.Replayed {
		t.Fatalf("first paste: result %+v, error %v", first, err)
	}
	replayed, err := service.PasteManuscriptBlocks(t.Context(), request)
	if err != nil || !replayed.Replayed {
		t.Fatalf("replayed paste: result %+v, error %v", replayed, err)
	}
	if !reflect.DeepEqual(replayed.Manifest, first.Manifest) ||
		!reflect.DeepEqual(replayed.Addresses, first.Addresses) ||
		replayed.RequestID != request.RequestID {
		t.Fatal("replay did not return the committed result")
	}
}

func TestPasteManuscriptBlocksChangedReplaySelectionFencesProject(t *testing.T) {
	service := newClipboardService(t)
	captureClipboardRoot(t, service)
	request := services.ManuscriptPasteRequest{
		RequestID: "paste-once",
		Addresses: [][]int{{0}},
	}
	_, err := service.PasteManuscriptBlocks(t.Context(), request)
	if err != nil {
		t.Fatal(err)
	}
	wrongSelection := request
	wrongSelection.Addresses = [][]int{{1}}
	_, err = service.PasteManuscriptBlocks(t.Context(), wrongSelection)
	assertPasteOutcomeUncertain(t, err)
	assertReplayCleared(t, service)
}

func TestExpiredPasteRequestFencesMutationsUntilReopen(t *testing.T) {
	library := t.TempDir()
	service := &services.ProjectService{}
	created := createTestProject(t, library, clipboardProjectTitle)
	defer closeTestProject(t, created)
	activateClipboardProject(t, service, created)
	captureClipboardRoot(t, service)
	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	services.SetClockForTest(service, func() time.Time { return now })
	request := services.ManuscriptPasteRequest{
		RequestID: "expired-paste",
		Addresses: [][]int{{0}},
	}
	_, err := service.PasteManuscriptBlocks(t.Context(), request)
	if err != nil {
		t.Fatal(err)
	}
	now = now.Add(time.Hour)

	_, err = service.PasteManuscriptBlocks(t.Context(), request)
	assertPasteOutcomeUncertain(t, err)
	assertReplayCleared(t, service)
	assertProjectMutationFence(t, service)
	_, err = service.ReadChapter(t.Context(), "content/Dummy.md")
	if err != nil {
		t.Fatalf("read-only access should stay available: %v", err)
	}

	_, err = service.CloseProject()
	if err != nil {
		t.Fatalf("close fenced project: %v", err)
	}
	reopened, err := project.Open(t.Context(), filepath.Join(library, clipboardProjectTitle))
	if err != nil {
		t.Fatalf("reopen fenced project: %v", err)
	}
	defer closeTestProject(t, reopened)
	activateClipboardProject(t, service, reopened)
	_, err = service.AddManuscriptBlock(t.Context(), project.BlockCreation{
		Type: project.GroupBlock, Title: clipboardGroupTitle,
	})
	if err != nil {
		t.Fatalf("mutation after reopen: %v", err)
	}
}

func TestPasteOutcomeUncertainFromProjectFencesUntilReopen(t *testing.T) {
	library := t.TempDir()
	service := &services.ProjectService{}
	created := createTestProject(t, library, clipboardProjectTitle)
	defer closeTestProject(t, created)
	activateClipboardProject(t, service, created)
	captureClipboardRoot(t, service)
	calls := 0
	services.SetPasteBlocksForTest(service,
		func(context.Context, project.BlockPaste, time.Time) (project.BlockPasteResult, error) {
			calls++

			return project.BlockPasteResult{}, errors.Join(
				project.ErrPasteOutcomeUncertain, context.Canceled,
			)
		},
	)
	request := services.ManuscriptPasteRequest{
		RequestID: "project-uncertain",
		Addresses: [][]int{{0}},
	}
	_, err := service.PasteManuscriptBlocks(t.Context(), request)
	assertPasteOutcomeUncertain(t, err)
	if calls != 1 {
		t.Fatalf("unexpected project paste calls: %d", calls)
	}
	assertReplayCleared(t, service)

	_, err = service.PasteManuscriptBlocks(t.Context(), request)
	assertPasteOutcomeUncertain(t, err)
	if calls != 1 {
		t.Fatalf("retry bypassed the fence: %d project paste calls", calls)
	}
	assertProjectMutationFence(t, service)

	services.SetPasteBlocksForTest(service, nil)
	_, err = service.CloseProject()
	if err != nil {
		t.Fatalf("close fenced project: %v", err)
	}
	reopened, err := project.Open(t.Context(), filepath.Join(library, clipboardProjectTitle))
	if err != nil {
		t.Fatalf("reopen fenced project: %v", err)
	}
	defer closeTestProject(t, reopened)
	activateClipboardProject(t, service, reopened)
	_, err = service.AddManuscriptBlock(t.Context(), project.BlockCreation{
		Type: project.GroupBlock, Title: clipboardGroupTitle,
	})
	if err != nil {
		t.Fatalf("mutation after reopen: %v", err)
	}
	captureClipboardRoot(t, service)
	pasted, err := service.PasteManuscriptBlocks(t.Context(), request)
	if err != nil || pasted.Replayed {
		t.Fatalf("paste retry after reopen: result %+v, error %v", pasted, err)
	}
}

func TestStalePasteReplayFencesProject(t *testing.T) {
	service := newClipboardService(t)
	captureClipboardRoot(t, service)
	request := services.ManuscriptPasteRequest{
		RequestID: "stale-paste",
		Addresses: [][]int{{0}},
	}
	_, err := service.PasteManuscriptBlocks(t.Context(), request)
	if err != nil {
		t.Fatal(err)
	}
	_, err = service.AddManuscriptBlock(t.Context(), project.BlockCreation{
		Type: project.GroupBlock, Title: clipboardGroupTitle,
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = service.PasteManuscriptBlocks(t.Context(), request)
	assertPasteOutcomeUncertain(t, err)
	assertReplayCleared(t, service)
}

func TestPasteReplayResultsStayBounded(t *testing.T) {
	service := newClipboardService(t)
	captureClipboardRoot(t, service)
	for index := range services.PasteReplayCapacityForTest + 2 {
		_, err := service.PasteManuscriptBlocks(t.Context(), services.ManuscriptPasteRequest{
			RequestID: fmt.Sprintf("bounded-%d", index),
			Addresses: [][]int{{0}},
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	stats := services.PasteReplayStats(service)
	if stats.Entries != services.PasteReplayCapacityForTest+2 ||
		stats.Entries > services.PasteReplayIDCapacityForTest ||
		stats.Results != services.PasteReplayCapacityForTest || stats.Uncertain {
		t.Fatalf(
			"unbounded replay state: entries %d, results %d, uncertain %v",
			stats.Entries, stats.Results, stats.Uncertain,
		)
	}
}

func TestPasteReplayRetainsIDsBeyondFormerCapacity(t *testing.T) {
	service := newClipboardService(t)
	captureClipboardRoot(t, service)
	for index := range 66 {
		_, err := service.PasteManuscriptBlocks(t.Context(), services.ManuscriptPasteRequest{
			RequestID: fmt.Sprintf("history-%d", index),
			Addresses: [][]int{{0}},
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	stats := services.PasteReplayStats(service)
	if stats.Entries != 66 || stats.Results != services.PasteReplayCapacityForTest ||
		stats.Uncertain {
		t.Fatalf(
			"unexpected replay history: entries %d, results %d, uncertain %v",
			stats.Entries, stats.Results, stats.Uncertain,
		)
	}
	_, err := service.PasteManuscriptBlocks(t.Context(), services.ManuscriptPasteRequest{
		RequestID: "history-0",
		Addresses: [][]int{{0}},
	})
	assertPasteOutcomeUncertain(t, err)
}

func TestPasteHistoryFullKeepsKnownIDsAndRejectsFreshIDs(t *testing.T) {
	service := newClipboardService(t)
	captureClipboardRoot(t, service)
	request := services.ManuscriptPasteRequest{
		RequestID: "known-at-capacity",
		Addresses: [][]int{{0}},
	}
	_, err := service.PasteManuscriptBlocks(t.Context(), request)
	if err != nil {
		t.Fatal(err)
	}
	services.SeedPasteReplayForTest(service, services.PasteReplayIDCapacityForTest-1)
	replayed, err := service.PasteManuscriptBlocks(t.Context(), request)
	if err != nil || !replayed.Replayed {
		t.Fatalf("known request at capacity: result %+v, error %v", replayed, err)
	}
	_, err = service.PasteManuscriptBlocks(t.Context(), services.ManuscriptPasteRequest{
		RequestID: "fresh-after-full",
		Addresses: [][]int{{0}},
	})
	assertPasteHistoryFull(t, err)
	stats := services.PasteReplayStats(service)
	if stats.Entries != services.PasteReplayIDCapacityForTest || stats.Uncertain {
		t.Fatalf("replay history changed when full: entries %d, uncertain %v", stats.Entries, stats.Uncertain)
	}
}

func TestPasteManuscriptBlocksRequiresRequestID(t *testing.T) {
	service := newClipboardService(t)
	captureClipboardRoot(t, service)
	_, err := service.PasteManuscriptBlocks(t.Context(), services.ManuscriptPasteRequest{
		Addresses: [][]int{{0}},
	})
	if err == nil {
		t.Fatal("accepted a paste without request identity")
	}
}

func TestPasteReplayIsScopedToActiveProject(t *testing.T) {
	service := &services.ProjectService{}
	first := createTestProject(t, t.TempDir(), clipboardProjectTitle)
	defer closeTestProject(t, first)
	activateClipboardProject(t, service, first)
	captureClipboardRoot(t, service)
	request := services.ManuscriptPasteRequest{
		RequestID: "project-scoped",
		Addresses: [][]int{{0}},
	}
	_, err := service.PasteManuscriptBlocks(t.Context(), request)
	if err != nil {
		t.Fatal(err)
	}

	second := createTestProject(t, t.TempDir(), clipboardSecondProjectTitle)
	defer closeTestProject(t, second)
	activateClipboardProject(t, service, second)
	_, err = service.PasteManuscriptBlocks(t.Context(), request)
	if !errors.Is(err, project.ErrNoCopiedBlocks) {
		t.Fatalf("old project replay survived activation: %v", err)
	}
}

func newClipboardService(t *testing.T) *services.ProjectService {
	t.Helper()

	service := &services.ProjectService{}
	created := createTestProject(t, t.TempDir(), clipboardProjectTitle)
	t.Cleanup(func() {
		closeTestProject(t, created)
	})
	activateClipboardProject(t, service, created)

	return service
}

func activateClipboardProject(
	t *testing.T, service *services.ProjectService, opened *project.Project,
) {
	t.Helper()

	manifest, err := services.ActivateForTest(service, opened)
	if err != nil {
		t.Fatalf("activate project: %v", err)
	}
	if manifest.Title == "" {
		t.Fatal("active project has no title")
	}
}

func assertPasteOutcomeUncertain(t *testing.T, err error) {
	t.Helper()

	if err == nil {
		t.Fatal("expected a paste-outcome-uncertain error")
	}
	data, marshalErr := json.Marshal(err)
	if marshalErr != nil || string(data) != `{"pasteOutcomeUncertain":true}` {
		t.Fatalf("unexpected Wails diagnostic: %s, %v", data, marshalErr)
	}
}

func assertPasteHistoryFull(t *testing.T, err error) {
	t.Helper()

	if err == nil {
		t.Fatal("expected a paste-history-full error")
	}
	data, marshalErr := json.Marshal(err)
	if marshalErr != nil || string(data) != `{"pasteRequestHistoryFull":true}` {
		t.Fatalf("unexpected Wails diagnostic: %s, %v", data, marshalErr)
	}
}

func assertReplayCleared(t *testing.T, service *services.ProjectService) {
	t.Helper()

	stats := services.PasteReplayStats(service)
	if stats.Entries != 0 || stats.Results != 0 || !stats.Uncertain {
		t.Fatalf(
			"uncertain replay state not cleared: entries %d, results %d, uncertain %v",
			stats.Entries, stats.Results, stats.Uncertain,
		)
	}
}

//nolint:wrapcheck // Tests must inspect the original structured service errors.
func assertProjectMutationFence(t *testing.T, service *services.ProjectService) {
	t.Helper()

	ctx := t.Context()
	checks := []struct {
		name string
		run  func() error
	}{
		{"copy", func() error {
			return service.CopyManuscriptBlocks(ctx, project.BlockSelection{})
		}},
		{"paste", func() error {
			_, err := service.PasteManuscriptBlocks(ctx, services.ManuscriptPasteRequest{
				RequestID: "fenced", Addresses: [][]int{{0}},
			})
			return err
		}},
		{"save", func() error {
			_, err := service.SaveProject(ctx, project.SaveChanges{})
			return err
		}},
		{"add", func() error {
			_, err := service.AddManuscriptBlock(ctx, project.BlockCreation{})
			return err
		}},
		{"rename", func() error {
			_, err := service.RenameManuscriptBlock(ctx, project.BlockRename{})
			return err
		}},
		{"group", func() error {
			_, err := service.GroupManuscriptBlocks(ctx, project.BlockGrouping{})
			return err
		}},
		{"move", func() error {
			_, err := service.MoveManuscriptBlock(ctx, project.BlockMove{})
			return err
		}},
		{"move-batch", func() error {
			_, err := service.MoveManuscriptBlocks(ctx, project.BlockBatchMove{})
			return err
		}},
		{"delete", func() error {
			_, err := service.DeleteManuscriptBlocks(ctx, project.BlockDeletion{})
			return err
		}},
	}
	for _, check := range checks {
		t.Run(check.name, func(t *testing.T) {
			assertPasteOutcomeUncertain(t, check.run())
		})
	}
}

func assertInvalidSiblingError(t *testing.T, err error) {
	t.Helper()

	if _, invalid := errors.AsType[project.SiblingSelectionError](err); !invalid {
		t.Fatalf("expected an invalid sibling error, got %v", err)
	}
	data, marshalErr := json.Marshal(err)
	if marshalErr != nil || string(data) != `{"invalidSibling":true}` {
		t.Fatalf("unexpected Wails diagnostic: %s, %v", data, marshalErr)
	}
}

func captureClipboardRoot(t *testing.T, service *services.ProjectService) {
	t.Helper()

	err := service.CopyManuscriptBlocks(t.Context(), project.BlockSelection{
		Addresses: [][]int{{0}},
	})
	if err != nil {
		t.Fatal(err)
	}
}

func addClipboardGroup(t *testing.T, service *services.ProjectService) {
	t.Helper()

	_, err := service.AddManuscriptBlock(t.Context(), project.BlockCreation{
		Type: project.GroupBlock, Title: clipboardGroupTitle,
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = service.AddManuscriptBlock(t.Context(), project.BlockCreation{
		Type: project.MarkdownBlock, Anchor: []int{1},
	})
	if err != nil {
		t.Fatal(err)
	}
}
