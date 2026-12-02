package project_test

import (
	"fluowrite/backend/internal/project"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"
)

const (
	starterBlockID  = "11111111-1111-4111-8111-111111111111"
	authorsNoteID   = "22222222-2222-4222-8222-222222222222"
	bookOneID       = "33333333-3333-4333-8333-333333333333"
	arrivalID       = "44444444-4444-4444-8444-444444444444"
	firstSightingID = "55555555-5555-4555-8555-555555555555"
	revisionNoteID  = "66666666-6666-4666-8666-666666666666"
	namedGroupID    = "77777777-7777-4777-8777-777777777777"
	openingTextID   = "88888888-8888-4888-8888-888888888888"
	blankTextID     = "99999999-9999-4999-8999-999999999999"
)

const manifestHeader = `version: 2
lastSaved: 2026-11-28T18:30:00Z
title: The Glass Harbor
`

const nestedManifest = manifestHeader + `manuscript:
  - id: ` + authorsNoteID + `
    type: markdown
    path: content/authors-note.md
    export: true
  - id: ` + bookOneID + `
    type: group
    title: Book One
    children:
      - id: ` + arrivalID + `
        type: group
        title: Arrival
        children:
          - id: ` + firstSightingID + `
            type: markdown
            path: content/arrival/first-sighting.md
            export: true
          - id: ` + revisionNoteID + `
            type: markdown
            path: content/arrival/revision-notes.md
            export: false
`

const namedManifest = manifestHeader + `manuscript:
  - id: ` + namedGroupID + `
    type: group
    title: ' '
    children:
      - id: ` + openingTextID + `
        type: markdown
        title: Opening Scene
        path: content/opening.md
        export: true
      - id: ` + blankTextID + `
        type: markdown
        title: ' '
        path: content/blank.md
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
		{
			ID: firstSightingID, Type: project.MarkdownBlock,
			Path: "content/arrival/first-sighting.md", Export: new(true),
		},
		{
			ID: revisionNoteID, Type: project.MarkdownBlock,
			Path: "content/arrival/revision-notes.md", Export: new(false),
		},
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

func TestManifestKeepsOptionalAndBlankDisplayNames(t *testing.T) {
	manifest, err := project.DecodeManifest([]byte(namedManifest))
	if err != nil {
		t.Fatal(err)
	}
	children := manifest.Manuscript[0].Children
	if manifest.Manuscript[0].Title != " " || children[0].Title != "Opening Scene" ||
		children[1].Title != " " {
		t.Fatalf("display names were not preserved: %+v", manifest.Manuscript)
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
		t.Fatalf("display names changed after round trip: %s", data)
	}
}

func TestDecodeInvalidManifest(t *testing.T) {
	markdown := "  - id: " + starterBlockID +
		"\n    type: markdown\n    path: content/Dummy.md\n    export: false\n"
	noExport := strings.Replace(markdown, "    export: false\n", "", 1)
	oldVersion := strings.Replace(manifestHeader, "version: 2", "version: 1", 1) +
		"manuscript:\n" + markdown
	invalidGroup := manifestHeader + "manuscript:\n  - id: " + starterBlockID +
		"\n    type: group\n    title: Part I\n    export: false\n"
	duplicateFiles := manifestHeader + "manuscript:\n" + markdown +
		strings.Replace(markdown, starterBlockID, authorsNoteID, 1)
	missingBlockID := manifestHeader +
		"manuscript:\n  - type: markdown\n    path: content/Dummy.md\n    export: true\n"
	cases := map[string]string{
		"old version":         oldVersion,
		"unsupported version": "version: 3\nunknownFutureField: true\n",
		"unknown field":       manifestHeader + "desc: unknown\n",
		"second document":     nestedManifest + "---\nversion: 2\n",
		"missing timestamp":   "version: 2\ntitle: Untimed\n",
		"unknown block":       manifestHeader + "manuscript:\n  - type: image\n",
		"invalid group":       invalidGroup,
		"missing export":      manifestHeader + "manuscript:\n" + noExport,
		"path traversal":      manifestHeader + "manuscript:\n" + strings.Replace(markdown, "content/", "../", 1),
		"duplicate files":     duplicateFiles,
		"missing block ID":    missingBlockID,
		"uppercase block ID": manifestHeader + "manuscript:\n" +
			strings.Replace(
				markdown, starterBlockID,
				strings.ToUpper("a1b2c3d4-e5f6-4a7b-8c9d-0e1f2a3b4c5d"), 1,
			),
		"wrong UUID version": manifestHeader + "manuscript:\n" +
			strings.Replace(markdown, starterBlockID, "11111111-1111-1111-8111-111111111111", 1),
		"wrong UUID variant": manifestHeader + "manuscript:\n" +
			strings.Replace(markdown, starterBlockID, "11111111-1111-4111-1111-111111111111", 1),
		"duplicate block ID": manifestHeader + "manuscript:\n" +
			markdown + strings.Replace(markdown, "content/Dummy.md", "content/Other.md", 1),
		"blank group name": manifestHeader + "manuscript:\n  - id: " + starterBlockID +
			"\n    type: group\n    title: \"   \"\n",
		"control in group name": manifestHeader + "manuscript:\n  - id: " + starterBlockID +
			"\n    type: group\n    title: \"Bad\\tName\"\n",
		"long group name": manifestHeader + "manuscript:\n  - id: " + starterBlockID +
			"\n    type: group\n    title: " + strings.Repeat("é", 256) + "\n",
		"control in text name": manifestHeader + "manuscript:\n" + strings.Replace(
			markdown, "    path:", "    title: \"Bad\\nName\"\n    path:", 1,
		),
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
	block := project.Block{ID: testBlockID(0), Type: project.GroupBlock, Title: chapterName}
	for depth := 1; depth <= 100; depth++ {
		block = project.Block{
			ID: testBlockID(depth), Type: project.GroupBlock, Title: partTitle,
			Children: []project.Block{block},
		}
	}
	manifest := project.Manifest{
		Version:    2,
		LastSaved:  time.Now(),
		Title:      "Too Deep",
		Manuscript: []project.Block{block},
	}
	_, err := project.EncodeManifest(manifest)
	if err == nil {
		t.Fatal("encoded a tree beyond the nesting limit")
	}
}

func testBlockID(number int) string {
	return fmt.Sprintf("00000000-0000-4000-8000-%012d", number)
}

func FuzzDecodeManifest(f *testing.F) {
	f.Add([]byte(nestedManifest))
	f.Add([]byte(namedManifest))
	f.Add([]byte("version: 2\nmanuscript: ["))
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
