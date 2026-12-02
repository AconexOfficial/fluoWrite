import { describe, expect, it } from "vitest";
import type { ManuscriptBlock } from "./manuscript";
import {
  deferredRenameCloseDecision,
  normalizeBlockName,
  renameBlurAction,
  renamePointerAction,
  renameTargets,
} from "./rename";

const groupID = "11111111-1111-4111-8111-111111111111";
const openingID = "22222222-2222-4222-8222-222222222222";
const arrivalID = "33333333-3333-4333-8333-333333333333";
const blankID = "44444444-4444-4444-8444-444444444444";

const manuscript: ManuscriptBlock[] = [
  { type: "markdown", id: openingID, path: "content/Opening.md", export: true },
  {
    type: "group",
    id: groupID,
    title: "Part One",
    children: [
      {
        type: "markdown",
        id: arrivalID,
        title: "Arrival",
        path: "content/Arrival.md",
        export: true,
      },
      { type: "markdown", id: blankID, title: " ", path: "content/Blank.md", export: true },
    ],
  },
];

describe("block name normalization", () => {
  it("trims names and normalizes blank or whitespace-only names to one space", () => {
    expect(normalizeBlockName("  Chapter One  ")).toEqual({ title: "Chapter One" });
    expect(normalizeBlockName("")).toEqual({ title: " " });
    expect(normalizeBlockName(" \u00a0 ")).toEqual({ title: " " });
  });

  it("rejects control characters before trimming can hide them", () => {
    expect(normalizeBlockName("\nChapter")).toEqual({ title: "\nChapter", problem: "control" });
    expect(normalizeBlockName("Chapter\u0000")).toEqual({
      title: "Chapter\u0000",
      problem: "control",
    });
  });

  it("counts Unicode code points after trimming", () => {
    expect(normalizeBlockName("é".repeat(255))).toEqual({ title: "é".repeat(255) });
    expect(normalizeBlockName(` ${"é".repeat(256)} `)).toEqual({
      title: "é".repeat(256),
      problem: "tooLong",
    });
    expect(normalizeBlockName("😀".repeat(255))).toEqual({ title: "😀".repeat(255) });
    expect(normalizeBlockName("😀".repeat(256))).toEqual({
      title: "😀".repeat(256),
      problem: "tooLong",
    });
  });

  it("reports controls before length", () => {
    expect(normalizeBlockName(`Bad\u0000${"é".repeat(256)}`)).toEqual({
      title: `Bad\u0000${"é".repeat(256)}`,
      problem: "control",
    });
  });
});

describe("rename targets", () => {
  it("orders selected blocks by manuscript preorder and removes duplicates", () => {
    expect(renameTargets(manuscript, [[1, 1], [0], [1], [0]])).toEqual([
      { address: [0], id: openingID, name: "Opening" },
      { address: [1], id: groupID, name: "Part One" },
      { address: [1, 1], id: blankID, name: " " },
    ]);
  });

  it("keeps explicit titles and filename fallbacks as the starting names", () => {
    expect(renameTargets(manuscript, [[1, 0], [0]])).toEqual([
      { address: [0], id: openingID, name: "Opening" },
      { address: [1, 0], id: arrivalID, name: "Arrival" },
    ]);
  });

  it("ignores empty and stale addresses", () => {
    expect(renameTargets(manuscript, [[], [9], [1, 0]])).toEqual([
      { address: [1, 0], id: arrivalID, name: "Arrival" },
    ]);
  });
});

describe("outside pointer policy", () => {
  it("ignores presses inside the field", () => {
    expect(renamePointerAction(true, false, false)).toBe("ignore");
    expect(renamePointerAction(true, true, false)).toBe("ignore");
    expect(renamePointerAction(true, false, true)).toBe("ignore");
  });

  it("submits a valid outside press when no save is in flight", () => {
    expect(renamePointerAction(false, false, false)).toBe("submit");
  });

  it("leaves an invalid idle field open", () => {
    expect(renamePointerAction(false, false, true)).toBe("ignore");
  });

  it("waits for an in-flight save and finishes only when it succeeds", () => {
    expect(renamePointerAction(false, true, false)).toBe("finishAfterSubmit");
  });
});

describe("rename blur policy", () => {
  it("cancels ordinary focus loss", () => {
    expect(renameBlurAction(false, false, false, false, false, false, false)).toBe("cancel");
  });

  it.each([
    {
      pointerInside: true,
      pointerOutside: false,
      submitting: false,
      invalid: false,
      failed: false,
      modal: false,
    },
    {
      pointerInside: false,
      pointerOutside: true,
      submitting: false,
      invalid: false,
      failed: false,
      modal: false,
    },
    {
      pointerInside: false,
      pointerOutside: false,
      submitting: true,
      invalid: false,
      failed: false,
      modal: false,
    },
    {
      pointerInside: false,
      pointerOutside: false,
      submitting: false,
      invalid: true,
      failed: false,
      modal: false,
    },
    {
      pointerInside: false,
      pointerOutside: false,
      submitting: false,
      invalid: false,
      failed: true,
      modal: false,
    },
    {
      pointerInside: false,
      pointerOutside: false,
      submitting: false,
      invalid: false,
      failed: false,
      modal: true,
    },
  ])(
    "keeps the draft open for $pointerInside/$pointerOutside/$submitting/$invalid/$failed/$modal",
    (state) => {
      expect(
        renameBlurAction(
          state.pointerInside,
          state.pointerOutside,
          state.submitting,
          false,
          state.invalid,
          state.failed,
          state.modal,
        ),
      ).toBe("ignore");
    },
  );

  it("ignores a blur while switching rename targets", () => {
    expect(renameBlurAction(false, false, false, true, false, false, false)).toBe("ignore");
  });
});

describe("deferred close decision", () => {
  it("continues the quit flow after a successful rename", () => {
    expect(deferredRenameCloseDecision(true)).toBe("continue");
  });

  it("keeps the draft and aborts the deferred close after a failed rename", () => {
    expect(deferredRenameCloseDecision(false)).toBe("keepDraft");
  });
});
