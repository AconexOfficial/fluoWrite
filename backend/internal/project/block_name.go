package project

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

const maxBlockNameRunes = 255

// normalizeBlockName validates and trims a display name. Blank names become
// one space so an explicitly blank name stays distinct from an omitted Text title.
func normalizeBlockName(name string) (string, error) {
	// Check controls before trimming so whitespace controls are rejected rather
	// than silently collapsed into a blank name.
	if strings.ContainsFunc(name, unicode.IsControl) {
		return "", fmt.Errorf("%w: block name contains control characters", errInvalidManifest)
	}
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return " ", nil
	}
	if utf8.RuneCountInString(trimmed) > maxBlockNameRunes {
		return "", fmt.Errorf("%w: block name exceeds %d characters", errInvalidManifest, maxBlockNameRunes)
	}

	return trimmed, nil
}

// validateBlockName accepts the canonical stored form: an omitted Text title,
// or the normalized value returned by normalizeBlockName.
func validateBlockName(name string) error {
	if name == "" {
		return nil
	}
	normalized, err := normalizeBlockName(name)
	if err != nil {
		return err
	}
	if normalized != name {
		return fmt.Errorf("%w: block name is not normalized", errInvalidManifest)
	}

	return nil
}
