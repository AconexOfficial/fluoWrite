import { describe, expect, it } from "vitest";
import {
  groupSpan,
  insertionAnchorFor,
  nextBlockAddress,
  type ManuscriptBlock,
} from "./manuscript";

describe("nextBlockAddress", () => {
  const manuscript: ManuscriptBlock[] = [
    { type: "markdown", path: "content/Opening.md", export: true },
    {
      type: "group",
      title: "Part One",
      children: [
        { type: "markdown", path: "content/Arrival.md", export: true },
        { type: "group", title: "Empty Group", children: [] },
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
