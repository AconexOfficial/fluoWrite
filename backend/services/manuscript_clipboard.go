package services

import (
	"context"
	"errors"
	"fluowrite/backend/internal/project"
	"fmt"
	"slices"
	"time"
)

const (
	maxPasteReplayEntries  = 8
	maxPasteReplayIDs      = 4096 // Request identities live for the active project session.
	maxPasteRequestIDBytes = 128
	pasteReplayTTL         = 5 * time.Minute
)

var (
	errPasteRequestIDMissing = errors.New("paste request ID is required")
	errPasteRequestIDTooLong = errors.New("paste request ID is too long")
	errPasteOutcomeUncertain = errors.New("paste outcome is uncertain; reopen the project before making changes")
	errPasteHistoryFull      = errors.New("paste request history is full; reopen the project before pasting again")
)

// Wails includes exported fields on returned errors in the runtime error's cause.
type invalidSiblingError struct {
	error

	InvalidSibling bool `json:"invalidSibling"`
}

func (err invalidSiblingError) Unwrap() error {
	return err.error
}

// Wails includes exported fields on returned errors in the runtime error's cause.
type pasteOutcomeUncertainError struct {
	error

	PasteOutcomeUncertain bool `json:"pasteOutcomeUncertain"`
}

func (err pasteOutcomeUncertainError) Unwrap() error {
	return err.error
}

// Wails includes exported fields on returned errors in the runtime error's cause.
type pasteHistoryFullError struct {
	error

	PasteRequestHistoryFull bool `json:"pasteRequestHistoryFull"`
}

func (err pasteHistoryFullError) Unwrap() error {
	return err.error
}

// ManuscriptPasteRequest identifies one paste action and its destination selection.
// Retries of the same action must reuse RequestID with the same Addresses.
type ManuscriptPasteRequest struct {
	RequestID string  `json:"requestId"`
	Addresses [][]int `json:"addresses"`
}

// ManuscriptPasteResult reports a committed paste. Replayed is true when a
// retry with the same RequestID reused an already completed action.
type ManuscriptPasteResult struct {
	RequestID string           `json:"requestId"`
	Manifest  project.Manifest `json:"manifest"`
	Addresses [][]int          `json:"addresses"`
	Replayed  bool             `json:"replayed"`
}

type pasteReplayCache struct {
	entries map[string]pasteReplayEntry
	order   []string
}

type pasteReplayEntry struct {
	addresses   [][]int
	result      *ManuscriptPasteResult
	completedAt time.Time
	revision    uint64
	expired     bool
}

// CopyManuscriptBlocks captures the selected sibling blocks for a later paste.
// A mixed-parent selection returns the typed invalid-sibling cause while leaving
// the previous snapshot intact.
func (service *ProjectService) CopyManuscriptBlocks(
	ctx context.Context, selection project.BlockSelection,
) error {
	service.mutex.Lock()
	defer service.mutex.Unlock()

	if service.active == nil {
		return errNoProject
	}
	err := service.checkPasteFence()
	if err != nil {
		return err
	}
	_, err = service.active.CaptureBlocks(ctx, selection)
	if err != nil {
		if _, invalid := errors.AsType[project.SiblingSelectionError](err); invalid {
			return invalidSiblingError{error: err, InvalidSibling: true}
		}
		return fmt.Errorf("copy manuscript blocks: %w", err)
	}

	return nil
}

// PasteManuscriptBlocks inserts the active project's captured snapshot above
// the destination selection. Completed actions are replayed by RequestID so a
// retry after an uncertain transport outcome cannot duplicate the paste.
func (service *ProjectService) PasteManuscriptBlocks(
	ctx context.Context, request ManuscriptPasteRequest,
) (ManuscriptPasteResult, error) {
	service.mutex.Lock()
	defer service.mutex.Unlock()

	if service.active == nil {
		return ManuscriptPasteResult{}, errNoProject
	}
	err := service.checkPasteFence()
	if err != nil {
		return ManuscriptPasteResult{}, err
	}
	addresses := canonicalPasteSelection(request.Addresses)
	service.expireReplayResults(service.nowTime())
	replayed, found, err := service.replayPasteRequest(request, addresses)
	if err != nil {
		return ManuscriptPasteResult{}, err
	}
	if found {
		return replayed, nil
	}
	err = service.ensurePasteHistoryCapacity(request.RequestID)
	if err != nil {
		return ManuscriptPasteResult{}, err
	}
	pasted, err := service.pasteRequestedBlocks(ctx, request)
	if err != nil {
		return ManuscriptPasteResult{}, err
	}
	service.noteProjectMutation()
	result := ManuscriptPasteResult{
		RequestID: request.RequestID,
		Manifest:  pasted.Manifest,
		Addresses: pasted.Addresses,
	}
	service.rememberPaste(request.RequestID, addresses, result)

	return result, nil
}

func (service *ProjectService) pasteRequestedBlocks(
	ctx context.Context, request ManuscriptPasteRequest,
) (project.BlockPasteResult, error) {
	pasteRequest := project.BlockPaste{Addresses: request.Addresses}
	now := service.nowTime()
	var pasted project.BlockPasteResult
	var err error
	if service.pasteBlocksFn != nil {
		pasted, err = service.pasteBlocksFn(ctx, pasteRequest, now)
	} else {
		pasted, err = service.active.PasteBlocks(ctx, pasteRequest, now)
	}
	if err != nil {
		if errors.Is(err, project.ErrPasteOutcomeUncertain) {
			service.markPasteUncertain()

			return project.BlockPasteResult{}, pasteUncertaintyError()
		}
		if _, invalid := errors.AsType[project.SiblingSelectionError](err); invalid {
			return project.BlockPasteResult{}, invalidSiblingError{error: err, InvalidSibling: true}
		}
		return project.BlockPasteResult{}, fmt.Errorf("paste manuscript blocks: %w", err)
	}

	return pasted, nil
}

func validatePasteRequestID(id string) error {
	if id == "" {
		return errPasteRequestIDMissing
	}
	if len(id) > maxPasteRequestIDBytes {
		return fmt.Errorf("%w: maximum %d bytes", errPasteRequestIDTooLong, maxPasteRequestIDBytes)
	}

	return nil
}

func (service *ProjectService) replayPasteRequest(
	request ManuscriptPasteRequest, addresses [][]int,
) (ManuscriptPasteResult, bool, error) {
	err := validatePasteRequestID(request.RequestID)
	if err != nil {
		return ManuscriptPasteResult{}, false, fmt.Errorf("validate paste request: %w", err)
	}

	return service.replayPaste(request.RequestID, addresses)
}

func (service *ProjectService) replayPaste(
	requestID string, addresses [][]int,
) (ManuscriptPasteResult, bool, error) {
	cache := service.pasteReplay
	if cache == nil {
		return ManuscriptPasteResult{}, false, nil
	}
	entry, exists := cache.entries[requestID]
	if !exists {
		return ManuscriptPasteResult{}, false, nil
	}
	if entry.expired || entry.completedAt.Add(pasteReplayTTL).Before(service.nowTime()) {
		service.markPasteUncertain()

		return ManuscriptPasteResult{}, false, pasteUncertaintyError()
	}
	if entry.revision != service.projectRevision {
		service.markPasteUncertain()

		return ManuscriptPasteResult{}, false, pasteUncertaintyError()
	}
	if !samePasteSelection(entry.addresses, addresses) {
		service.markPasteUncertain()

		return ManuscriptPasteResult{}, false, pasteUncertaintyError()
	}
	if entry.result == nil {
		service.markPasteUncertain()

		return ManuscriptPasteResult{}, false, pasteUncertaintyError()
	}
	result := *entry.result
	result.Replayed = true

	return result, true, nil
}

func (service *ProjectService) rememberPaste(
	requestID string, addresses [][]int, result ManuscriptPasteResult,
) {
	now := service.nowTime()
	service.expireReplayResults(now)
	if service.pasteReplay == nil {
		service.pasteReplay = &pasteReplayCache{entries: make(map[string]pasteReplayEntry)}
	}
	cache := service.pasteReplay
	if _, exists := cache.entries[requestID]; !exists {
		cache.order = append(cache.order, requestID)
	}
	stored := result
	cache.entries[requestID] = pasteReplayEntry{
		addresses:   clonePasteSelection(addresses),
		result:      &stored,
		completedAt: now,
		revision:    service.projectRevision,
	}
	service.prunePasteResults()
}

func (service *ProjectService) prunePasteResults() {
	cache := service.pasteReplay
	if cache == nil {
		return
	}
	results := countPasteResults(cache)
	for _, requestID := range cache.order {
		if results <= maxPasteReplayEntries {
			return
		}
		if clearPasteResult(cache, requestID) {
			results--
		}
	}
}

func countPasteResults(cache *pasteReplayCache) int {
	results := 0
	for _, entry := range cache.entries {
		if entry.result != nil {
			results++
		}
	}

	return results
}

func clearPasteResult(cache *pasteReplayCache, requestID string) bool {
	entry, exists := cache.entries[requestID]
	if !exists || entry.result == nil {
		return false
	}
	entry.result = nil
	entry.addresses = nil
	cache.entries[requestID] = entry

	return true
}

func (service *ProjectService) expireReplayResults(now time.Time) {
	cache := service.pasteReplay
	if cache == nil {
		return
	}
	for requestID, entry := range cache.entries {
		if entry.expired || !entry.completedAt.Add(pasteReplayTTL).Before(now) {
			continue
		}
		entry.expired = true
		entry.result = nil
		entry.addresses = nil
		cache.entries[requestID] = entry
	}
}

func (service *ProjectService) ensurePasteHistoryCapacity(requestID string) error {
	cache := service.pasteReplay
	if cache == nil {
		return nil
	}
	if _, exists := cache.entries[requestID]; exists {
		return nil
	}
	if len(cache.entries) >= maxPasteReplayIDs {
		return pasteHistoryFullError{
			error:                   errPasteHistoryFull,
			PasteRequestHistoryFull: true,
		}
	}

	return nil
}

func (service *ProjectService) checkPasteFence() error {
	if !service.pasteUncertain {
		return nil
	}

	return pasteUncertaintyError()
}

func pasteUncertaintyError() error {
	return pasteOutcomeUncertainError{
		error:                 errPasteOutcomeUncertain,
		PasteOutcomeUncertain: true,
	}
}

func (service *ProjectService) markPasteUncertain() {
	service.pasteUncertain = true
	service.pasteReplay = nil
}

func (service *ProjectService) resetPasteState() {
	service.pasteReplay = nil
	service.pasteUncertain = false
	service.projectRevision = 0
}

func (service *ProjectService) noteProjectMutation() {
	service.projectRevision++
}

func (service *ProjectService) nowTime() time.Time {
	if service.now != nil {
		return service.now()
	}

	return time.Now()
}

func canonicalPasteSelection(addresses [][]int) [][]int {
	canonical := clonePasteSelection(addresses)
	slices.SortFunc(canonical, slices.Compare[[]int, int])

	return slices.CompactFunc(canonical, slices.Equal[[]int, int])
}

func clonePasteSelection(addresses [][]int) [][]int {
	cloned := make([][]int, len(addresses))
	for index, address := range addresses {
		cloned[index] = slices.Clone(address)
	}

	return cloned
}

func samePasteSelection(left, right [][]int) bool {
	return slices.EqualFunc(left, right, slices.Equal[[]int, int])
}
