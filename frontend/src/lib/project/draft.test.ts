import { describe, expect, it } from "vitest";
import { chapterDraft, editDraft } from "./draft";

describe("chapter draft", () => {
  it("preserves Windows line endings when an edit adds a line", () => {
    const original = chapterDraft("content/Dummy.md", "# Heading\r\n");
    expect(editDraft(original, "# Heading\nA new line.\n")).toBe("# Heading\r\nA new line.\r\n");
  });

  it("preserves the exact original bytes when undo restores the document", () => {
    const original = chapterDraft("content/Dummy.md", "one\ntwo\r\nthree");
    expect(editDraft(original, "one\ntwo\nthree")).toBe(original.original);
  });
});
