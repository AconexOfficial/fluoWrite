package windowstate

// MaxPlacementBytesForTest exposes the bounded-read limit to external tests.
const MaxPlacementBytesForTest = maxPlacementBytes

// WriteAtomicallyForTest runs the production atomic writer with a controllable
// publish step.
func WriteAtomicallyForTest(path string, data []byte, publish func(temp, target string) error) error {
	return writeAtomically(path, data, publish)
}

// WritePlacementFileForTest runs the production platform-specific replacement
// path used for window placement files.
func WritePlacementFileForTest(path string, data []byte) error {
	return writePlacementFile(path, data)
}

// SetPersistForTest replaces how a store writes encoded placements so tests can
// hold a write in progress or inject a failure.
func SetPersistForTest(store *Store, persist func(path string, data []byte) error) {
	store.persist = persist
}
