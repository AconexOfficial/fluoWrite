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
