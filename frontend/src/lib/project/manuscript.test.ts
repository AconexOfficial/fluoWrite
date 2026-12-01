import { describe, expect, it } from "vitest";
import {
  blockName,
  blockNameForPath,
  deserializeManifest,
  groupSpan,
  insertionAnchorFor,
  nextBlockAddress,
  shiftCollapsedKeys,
  type ManuscriptBlock,
} from "./manuscript";
import type { Manifest } from "../../../bindings/fluowrite/backend/internal/project/models";

const groupID = "11111111-1111-4111-8111-111111111111";
const openingID = "22222222-2222-4222-8222-222222222222";
const arrivalID = "33333333-3333-4333-8333-333333333333";
const emptyGroupID = "44444444-4444-4444-8444-444444444444";

describe("nextBlockAddress", () => {
  const manuscript: ManuscriptBlock[] = [
    { type: "markdown", id: openingID, path: "content/Opening.md", export: true },
    {
      type: "group",
      id: groupID,
      title: "Part One",
      children: [
        { type: "markdown", id: arrivalID, path: "content/Arrival.md", export: true },
        { type: "group", id: emptyGroupID, title: "Empty Group", children: [] },
      ],
    },
  ];

  it.each([
    { selected: undefined, expected: [2] },
    { selected: [0], expected: [1] },
    { selected: [1], expected: [1, 2] },
    { selected: [1, 0], expected: [1, 1] },
    { selected: [1, 1], expected: [1, 1, 0] },
  ])("places the draft at $expected when selection is $selected", ({ selected, expected }) => {
    expect(nextBlockAddress(manuscript, selected)).toEqual(expected);
  });

  it("inserts after a Group when adding from a multi-selection", () => {
    expect(nextBlockAddress(manuscript, [1, 1], true)).toEqual([1, 2]);
  });
});

describe("groupSpan", () => {
  it.each([
    { selected: [], expected: undefined },
    { selected: [[1, 0]], expected: { address: [1, 0], indices: [0] } },
    { selected: [[2, 0, 1], [3], [2]], expected: { address: [2], indices: [2, 3] } },
    { selected: [[2, 0], [2]], expected: { address: [2], indices: [2] } },
    { selected: [[3], [1]], expected: { address: [1], indices: [1, 3] } },
    {
      selected: [
        [1, 0],
        [2, 1],
      ],
      expected: undefined,
    },
    { selected: [[1, 0], [2]], expected: undefined },
  ])("finds $expected for $selected", ({ selected, expected }) => {
    expect(groupSpan(selected)).toEqual(expected);
  });
});

describe("shiftCollapsedKeys", () => {
  it("moves collapsed branches at and below a root insertion", () => {
    expect(shiftCollapsedKeys(["0", "1", "1.0", "3.2"], [], 1, 2)).toEqual([
      "0",
      "3",
      "3.0",
      "5.2",
    ]);
  });

  it("only moves keys in the parent branch", () => {
    expect(shiftCollapsedKeys(["1.0", "1.0.2", "2.0", "1"], [1], 0, 1)).toEqual([
      "1.1",
      "1.1.2",
      "2.0",
      "1",
    ]);
  });

  it("leaves keys before the insertion and malformed keys untouched", () => {
    expect(shiftCollapsedKeys(["0", "1", "x"], [], 2, 3)).toEqual(["0", "1", "x"]);
  });
});

describe("insertionAnchorFor", () => {
  it.each([
    { selected: [], expected: undefined },
    { selected: [[3, 0], [1], [0]], expected: [1] },
    {
      selected: [
        [2, 0],
        [1, 9],
        [2, 2, 1],
        [2, 3],
      ],
      expected: [2, 3],
    },
  ])("uses the shallowest last selected row for $selected", ({ selected, expected }) => {
    expect(insertionAnchorFor(selected)).toEqual(expected);
  });
});

describe("deserializeManifest", () => {
  it("keeps version 2 IDs and optional Text titles", () => {
    const manifest: Manifest = {
      version: 2,
      lastSaved: "2026-11-30T00:00:00Z",
      title: "Lantern Test",
      manuscript: [
        {
          id: groupID,
          type: "group",
          title: "Part One",
          children: [
            {
              id: openingID,
              type: "markdown",
              title: "Opening Scene",
              path: "content/Text 1.md",
              export: true,
            },
            { id: arrivalID, type: "markdown", path: "content/Text 2.md", export: false },
            {
              id: emptyGroupID,
              type: "markdown",
              title: " ",
              path: "content/Text 3.md",
              export: true,
            },
          ],
        },
      ],
    };

    const project = deserializeManifest(manifest);
    const group = project.manuscript[0];
    expect(group).toMatchObject({ id: groupID, type: "group", title: "Part One" });
    if (group?.type !== "group") throw new Error("Missing group fixture");
    expect(group.children.map((block) => block.id)).toEqual([openingID, arrivalID, emptyGroupID]);
    expect(group.children.map(blockName)).toEqual(["Opening Scene", "Text 2", " "]);
    expect(blockNameForPath(project.manuscript, "content/Text 1.md")).toBe("Opening Scene");
    expect(blockNameForPath(project.manuscript, "content/Text 2.md")).toBe("Text 2");
    expect(blockNameForPath(project.manuscript, "content/Missing.md")).toBeUndefined();
  });

  it("rejects version 2 blocks without IDs", () => {
    const manifest = {
      version: 2,
      lastSaved: "2026-11-30T00:00:00Z",
      title: "Lantern Test",
      manuscript: [{ type: "markdown", path: "content/Text.md", export: true }],
    } as unknown as Manifest;

    expect(() => deserializeManifest(manifest)).toThrow("Invalid manuscript block");
  });
});
