import { describe, expect, it } from "vitest";
import { keyboardMove, remapMovedAddress } from "./manuscript-move";
import type { ManuscriptBlock } from "./manuscript";

describe("manuscript moves", () => {
  it("uses sibling destinations for reordering and hierarchy changes", () => {
    const text: ManuscriptBlock = { type: "markdown", path: "content/Text.md", export: true };
    const blocks: ManuscriptBlock[] = [{ type: "group", title: "Group", children: [text] }, text];
    expect(keyboardMove(blocks, [1], "ArrowRight")).toEqual({
      source: [1],
      target: [0],
      position: "inside",
    });
    expect(keyboardMove(blocks, [0, 0], "ArrowLeft")).toEqual({
      source: [0, 0],
      target: [0],
      position: "after",
    });
    expect(keyboardMove(blocks, [0, 0], "ArrowDown")).toBeUndefined();
  });

  it("remaps descendants and siblings when a branch changes depth", () => {
    expect(remapMovedAddress([0, 2], [0], [1, 0])).toEqual([1, 0, 2]);
    expect(remapMovedAddress([2, 0], [0], [1, 0])).toEqual([1, 1]);
    expect(remapMovedAddress([0, 1], [0, 0], [1])).toEqual([0, 0]);
  });
});
