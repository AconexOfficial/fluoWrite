package project

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func configuredDocuments(home string) (string, error) {
	config := os.Getenv("XDG_CONFIG_HOME")
	if !filepath.IsAbs(config) {
		config = filepath.Join(home, ".config")
	}
	file, err := os.Open(filepath.Join(config, "user-dirs.dirs"))
	if errors.Is(err, os.ErrNotExist) {
		return filepath.Join(home, "Documents"), nil
	}
	if err != nil {
		return "", fmt.Errorf("open user directories: %w", err)
	}
	path, readErr := readDocuments(file, home)
	err = errors.Join(readErr, file.Close())
	if err != nil {
		return "", fmt.Errorf("read user directories: %w", err)
	}

	return path, nil
}

func readDocuments(file io.Reader, home string) (string, error) {
	lines := bufio.NewScanner(io.LimitReader(file, 64<<10))
	for lines.Scan() {
		value, found := strings.CutPrefix(strings.TrimSpace(lines.Text()), `XDG_DOCUMENTS_DIR="`)
		if !found || !strings.HasSuffix(value, `"`) {
			continue
		}
		value = strings.TrimSuffix(value, `"`)
		switch {
		case value == "$HOME" || strings.HasPrefix(value, "$HOME/"):
			return filepath.Join(home, strings.TrimPrefix(value, "$HOME")), nil
		case filepath.IsAbs(value):
			return filepath.Clean(value), nil
		}
	}
	err := lines.Err()
	if err != nil {
		return "", fmt.Errorf("scan user directories: %w", err)
	}

	return filepath.Join(home, "Documents"), nil
}
