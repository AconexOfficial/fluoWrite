import { describe, expect, it } from "vitest";
import { stripDisallowedFolderCharacters } from "./folder-name";

describe("portable folder-name filtering", () => {
  it("removes separators, restricted punctuation, and control characters", () => {
    expect(stripDisallowedFolderCharacters('A<>:"/\\|?*\u0000\u0085B')).toBe("AB");
  });

  it("preserves Unicode, spaces, and periods for separate validation", () => {
    expect(stripDisallowedFolderCharacters("物語 Vol. 2.")).toBe("物語 Vol. 2.");
  });
});
