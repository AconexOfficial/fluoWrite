package project_test

import (
	"fluowrite/backend/internal/project"
	"reflect"
	"strings"
	"testing"
	"time"
)

const manifestHeader = `version: 1
lastSaved: 2026-11-28T18:30:00Z
title: The Glass Harbor
`

const nestedManifest = manifestHeader + `manuscript:
  - type: markdown
    path: content/authors-note.md
    export: true
  - type: group
    title: Book One
    children:
      - type: group
        title: Arrival
        children:
          - type: markdown
            path: content/arrival/first-sighting.md
            export: true
          - type: markdown
            path: content/arrival/revision-notes.md
            export: false
`

func TestManifestRoundTrip(t *testing.T) {
	manifest, err := project.DecodeManifest([]byte(nestedManifest))
	if err != nil {
		t.Fatal(err)
	}
	if len(manifest.Manuscript) != 2 || manifest.Manuscript[0].Path != "content/authors-note.md" {
		t.Fatalf("unexpected top-level blocks: %+v", manifest.Manuscript)
	}
	scenes := manifest.Manuscript[1].Children[0].Children
	if !reflect.DeepEqual(scenes, []project.Block{
		{Type: project.MarkdownBlock, Path: "content/arrival/first-sighting.md", Export: new(true)},
		{Type: project.MarkdownBlock, Path: "content/arrival/revision-notes.md", Export: new(false)},
	}) {
		t.Fatalf("unexpected scenes: %+v", scenes)
	}

	data, err := project.EncodeManifest(manifest)
	if err != nil {
		t.Fatal(err)
	}
	roundTrip, err := project.DecodeManifest(data)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(manifest, roundTrip) {
		t.Fatalf("manifest changed after round trip: %s", data)
	}
}

func TestDecodeInvalidManifest(t *testing.T) {
	markdown := "  - type: markdown\n    path: content/Dummy.md\n    export: false\n"
	noExport := strings.Replace(markdown, "    export: false\n", "", 1)
	cases := map[string]string{
		"unsupported version": "version: 2\nunknownFutureField: true\n",
		"unknown field":       manifestHeader + "desc: unknown\n",
		"second document":     nestedManifest + "---\nversion: 1\n",
		"missing timestamp":   "version: 1\ntitle: Untimed\n",
		"unknown block":       manifestHeader + "manuscript:\n  - type: image\n",
		"invalid group":       manifestHeader + "manuscript:\n  - type: group\n    title: Part I\n    export: false\n",
		"missing export":      manifestHeader + "manuscript:\n" + noExport,
		"path traversal":      manifestHeader + "manuscript:\n" + strings.Replace(markdown, "content/", "../", 1),
		"duplicate files":     manifestHeader + "manuscript:\n" + markdown + markdown,
	}
	for name, data := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := project.DecodeManifest([]byte(data))
			if err == nil {
				t.Fatalf("accepted invalid manifest: %s", data)
			}
		})
	}
}

func TestManifestEncodeBounds(t *testing.T) {
	block := project.Block{Type: project.GroupBlock, Title: "Chapter"}
	for range 100 {
		block = project.Block{Type: project.GroupBlock, Title: "Part", Children: []project.Block{block}}
	}
	manifest := project.Manifest{
		Version:    1,
		LastSaved:  time.Now(),
		Title:      "Too Deep",
		Manuscript: []project.Block{block},
	}
	_, err := project.EncodeManifest(manifest)
	if err == nil {
		t.Fatal("encoded a tree beyond the nesting limit")
	}
}

func FuzzDecodeManifest(f *testing.F) {
	f.Add([]byte(nestedManifest))
	f.Add([]byte("version: 1\nmanuscript: ["))
	f.Fuzz(func(t *testing.T, input []byte) {
		manifest, err := project.DecodeManifest(input)
		if err != nil {
			return
		}
		data, err := project.EncodeManifest(manifest)
		if err != nil {
			// The normalized encoding may be larger than a compact input.
			return
		}
		_, err = project.DecodeManifest(data)
		if err != nil {
			t.Fatalf("canonical encoding failed to decode: %v", err)
		}
	})
}
