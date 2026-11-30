import { describe, expect, it } from "vitest";
import {
  dragMoveSources,
  keyboardMove,
  remapBatchMovedAddress,
  remapDeletedAddress,
  remapMovedAddress,
} from "./manuscript-move";
import type { ManuscriptBlock } from "./manuscript";

describe("manuscript moves", () => {
  it("remaps surviving rows after deleting across levels and drops removed descendants", () => {
    const deleted = [[0], [0, 0], [2, 1]];
    expect(remapDeletedAddress([0, 0], deleted)).toBeUndefined();
    expect(remapDeletedAddress([2, 1, 0], deleted)).toBeUndefined();
    expect(remapDeletedAddress([2, 2, 0], deleted)).toEqual([1, 1, 0]);
    expect(remapDeletedAddress([3, 2], deleted)).toEqual([2, 2]);
  });

  it("uses sibling destinations for reordering and hierarchy changes", () => {
    const text: ManuscriptBlock = {
      type: "markdown",
      id: "11111111-1111-4111-8111-111111111111",
      path: "content/Text.md",
      export: true,
    };
    const blocks: ManuscriptBlock[] = [
      {
        type: "group",
        id: "22222222-2222-4222-8222-222222222222",
        title: "Group",
        children: [text],
      },
      text,
    ];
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

  it("orders dragged siblings and includes a selected descendant only through its group", () => {
    const selected = [[4], [1, 0], [1]];
    expect(dragMoveSources([1, 0], selected)).toEqual([[1], [4]]);
    expect(dragMoveSources([2], selected)).toEqual([[2]]);
    expect(dragMoveSources([4], [[1, 0], [4]])).toBeUndefined();
    expect(
      dragMoveSources(
        [1, 0],
        [
          [1, 0],
          [2, 0],
        ],
      ),
    ).toBeUndefined();
  });

  it("remaps a batch without losing selected descendants or shifting the destination twice", () => {
    const sources = [[1], [3]];
    const destinations = [
      [2, 1],
      [2, 2],
    ];
    expect(remapBatchMovedAddress([1, 0], sources, destinations)).toEqual([2, 1, 0]);
    expect(remapBatchMovedAddress([3], sources, destinations)).toEqual([2, 2]);
    expect(remapBatchMovedAddress([2], sources, destinations)).toEqual([1]);
    expect(remapBatchMovedAddress([4, 1], sources, destinations)).toEqual([2, 3]);
  });
});
