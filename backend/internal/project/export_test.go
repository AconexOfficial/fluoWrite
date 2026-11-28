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
