package project

import (
	"bytes"
	"errors"
	"fmt"
	"io"

	"go.yaml.in/yaml/v3"
)

const maxManifestBytes = 1 << 20

// DecodeManifest reads and validates one versioned YAML manifest.
func DecodeManifest(data []byte) (Manifest, error) {
	var manifest Manifest
	if len(data) > maxManifestBytes {
		return manifest, fmt.Errorf("%w: exceeds the maximum size", errInvalidManifest)
	}

	// Read the version first so a newer format fails with a version error.
	var header struct {
		Version int `yaml:"version"`
	}
	err := yaml.Unmarshal(data, &header)
	if err != nil {
		return manifest, fmt.Errorf("read project manifest version: %w", err)
	}
	if header.Version != manifestVersion {
		return manifest, fmt.Errorf("%w: %d", errUnsupportedVersion, header.Version)
	}

	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	err = decoder.Decode(&manifest)
	if err != nil {
		return Manifest{}, fmt.Errorf("decode project manifest: %w", err)
	}
	var extra yaml.Node
	err = decoder.Decode(&extra)
	if !errors.Is(err, io.EOF) {
		return Manifest{}, fmt.Errorf("%w: expected exactly one YAML document", errInvalidManifest)
	}
	err = manifest.validate()
	if err != nil {
		return Manifest{}, err
	}

	return manifest, nil
}

// EncodeManifest validates and encodes a versioned YAML manifest with a UTC timestamp.
func EncodeManifest(manifest Manifest) ([]byte, error) {
	err := manifest.validate()
	if err != nil {
		return nil, err
	}
	manifest.LastSaved = manifest.LastSaved.UTC()
	data, err := yaml.Marshal(manifest)
	if err != nil {
		return nil, fmt.Errorf("encode project manifest: %w", err)
	}
	if len(data) > maxManifestBytes {
		return nil, fmt.Errorf("%w: exceeds the maximum size", errInvalidManifest)
	}

	return data, nil
}
