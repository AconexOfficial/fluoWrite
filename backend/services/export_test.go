package services

import (
	"errors"
	"fluowrite/backend/internal/project"
)

// ActivateForTest binds opened to the service as the active project.
func ActivateForTest(service *ProjectService, opened *project.Project) (*project.Manifest, error) {
	return service.activate(opened)
}

// CloseProjectWithReleaseErrorForTest runs the interactive close path with a
// controllable folder handle release failure.
func CloseProjectWithReleaseErrorForTest(
	service *ProjectService, releaseErr error,
) (ProjectCloseResult, error) {
	return service.closeWithRelease(func(*project.Project) error { return releaseErr })
}

// HasActiveProjectForTest reports whether the service still holds a project.
func HasActiveProjectForTest(service *ProjectService) bool {
	service.mutex.Lock()
	defer service.mutex.Unlock()

	return service.active != nil
}

// IsNoProjectErrorForTest reports whether err is the no-project sentinel.
func IsNoProjectErrorForTest(err error) bool {
	return errors.Is(err, errNoProject)
}
