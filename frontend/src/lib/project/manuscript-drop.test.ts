import { describe, expect, it } from "vitest";
import { boundaryMove, outsideSource } from "./manuscript-drop";

describe("manuscript drop boundaries", () => {
  it("distinguishes a nested insertion from one after the enclosing group", () => {
    const source = [2];
    expect(boundaryMove(source, [0, 0], [1], 2)).toEqual({
      source,
      target: [0, 0],
      position: "after",
    });
    expect(boundaryMove(source, [0, 0], [1], 1)).toEqual({
      source,
      target: [1],
      position: "before",
    });
    expect(boundaryMove(source, [0], [0, 0], 1)?.target).toEqual([0, 0]);
  });

  it("rejects an anchor in the dragged subtree", () => {
    expect(outsideSource({ source: [0], target: [0, 1], position: "before" })).toBe(false);
    expect(outsideSource({ source: [0, 0], target: [0], position: "after" })).toBe(true);
  });
});
