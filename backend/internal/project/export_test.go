package project

import (
	"context"
	"time"
)

// SaveWithWriterForTest runs production save logic with controllable file-write failures.
func SaveWithWriterForTest(
	ctx context.Context, project *Project, changes SaveChanges, now time.Time, write replaceFile,
) (Manifest, error) {
	return project.saveWithWriter(ctx, changes, now, write)
}

// AddBlockWithWriterForTest runs block creation with a controllable manifest write.
func AddBlockWithWriterForTest(
	ctx context.Context, project *Project, request BlockCreation, now time.Time, write replaceFile,
) (BlockAddition, error) {
	return project.addBlockWithWriter(ctx, request, now, write)
}

// RenameBlockWithWriterForTest runs rename logic with a controllable manifest write.
func RenameBlockWithWriterForTest(
	ctx context.Context, project *Project, request BlockRename, now time.Time, write replaceFile,
) (Manifest, error) {
	return project.renameBlockWithWriter(ctx, request, now, write)
}

// ValidBlockIDForTest exposes canonical UUIDv4 validation to external tests.
func ValidBlockIDForTest(id string) bool {
	return validBlockID(id)
}

// CapturedSnapshotForTest returns the project's current copy snapshot and whether one exists.
func CapturedSnapshotForTest(project *Project) (BlockSnapshot, bool) {
	project.mutex.Lock()
	defer project.mutex.Unlock()

	if project.copySnapshot == nil {
		return BlockSnapshot{}, false
	}

	return *project.copySnapshot, true
}

// SnapshotContentsWithLimitForTest reads Markdown with a controllable aggregate limit.
func SnapshotContentsWithLimitForTest(
	ctx context.Context, project *Project, blocks []Block, maxBytes int,
) (map[string]string, error) {
	project.mutex.Lock()
	defer project.mutex.Unlock()

	return project.snapshotContents(ctx, blocks, maxBytes)
}
