import { describe, expect, it } from "vitest";
import { nextBlockAddress, type ManuscriptBlock } from "./manuscript";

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
});
