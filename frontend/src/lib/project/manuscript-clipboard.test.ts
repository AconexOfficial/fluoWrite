import { describe, expect, it, vi } from "vitest";
import {
  classifyPasteFailure,
  isInvalidSiblingSelection,
  isNoCopiedBlocks,
  isPasteOutcomeUncertain,
  isPasteRequestHistoryFull,
  planPaste,
  samePasteDestination,
  saveBeforePaste,
  type PendingPaste,
} from "./manuscript-clipboard";

describe("structured failure detection", () => {
  it("recognizes the mixed-parent cause", () => {
    expect(
      isInvalidSiblingSelection(new Error("copy failed", { cause: { invalidSibling: true } })),
    ).toBe(true);
    expect(isInvalidSiblingSelection(new Error("copy failed"))).toBe(false);
  });

  it("recognizes the uncertain-outcome cause", () => {
    expect(
      isPasteOutcomeUncertain(
        new Error("paste failed", { cause: { pasteOutcomeUncertain: true } }),
      ),
    ).toBe(true);
    expect(isPasteOutcomeUncertain(new Error("paste could not be verified"))).toBe(false);
  });

  it("recognizes the request-history-full cause", () => {
    expect(
      isPasteRequestHistoryFull(
        new Error("paste failed", { cause: { pasteRequestHistoryFull: true } }),
      ),
    ).toBe(true);
    expect(isPasteRequestHistoryFull(new Error("paste history is full"))).toBe(false);
  });

  it("recognizes the definitive no-copy failure", () => {
    expect(isNoCopiedBlocks(new Error("no manuscript blocks have been copied"))).toBe(true);
    expect(isNoCopiedBlocks(new Error("paste failed"))).toBe(false);
  });
});

describe("planPaste", () => {
  const pending: PendingPaste = {
    requestId: "request-1",
    addresses: [[1]],
  };

  it("starts a new request without an unsettled attempt", () => {
    expect(planPaste(undefined, undefined, [[2]], () => "request-new")).toEqual({
      kind: "request",
      requestId: "request-new",
    });
  });

  it("replays only the original destination", () => {
    expect(planPaste(pending, undefined, [[1]], () => "unused")).toEqual({
      kind: "request",
      requestId: "request-1",
    });
    expect(planPaste(pending, undefined, [[2]], () => "unused")).toEqual({
      kind: "destinationConflict",
    });
  });

  it("requires reopen for an uncertain or full-history fence", () => {
    expect(planPaste(pending, "uncertain", [[1]], () => "unused")).toEqual({
      kind: "reopen",
      fence: "uncertain",
    });
    expect(planPaste(undefined, "historyFull", [[1]], () => "unused")).toEqual({
      kind: "reopen",
      fence: "historyFull",
    });
  });
});

describe("classifyPasteFailure", () => {
  it.each([
    {
      name: "invalid selection",
      error: new Error("copy failed", { cause: { invalidSibling: true } }),
      expected: { kind: "invalid", retainPending: false },
    },
    {
      name: "history full",
      error: new Error("paste failed", { cause: { pasteRequestHistoryFull: true } }),
      expected: { kind: "historyFull", retainPending: false, fence: "historyFull" },
    },
    {
      name: "uncertain outcome",
      error: new Error("paste failed", { cause: { pasteOutcomeUncertain: true } }),
      expected: { kind: "uncertain", retainPending: false, fence: "uncertain" },
    },
    {
      name: "no copied blocks",
      error: new Error("no manuscript blocks have been copied"),
      expected: { kind: "definitive", retainPending: false },
    },
  ])("classifies $name as definitive", ({ error, expected }) => {
    expect(classifyPasteFailure(error)).toEqual(expected);
  });

  it("retains the request only for a possible transport loss", () => {
    expect(classifyPasteFailure(new Error("connection lost"))).toEqual({
      kind: "transport",
      retainPending: true,
    });
  });
});

describe("saveBeforePaste", () => {
  it("does not plan a paste when the preflight save fails", async () => {
    const plan = vi.fn(() => "planned");
    await expect(
      saveBeforePaste(() => Promise.reject(new Error("save failed")), plan),
    ).rejects.toThrow("save failed");
    expect(plan).not.toHaveBeenCalled();
  });

  it("plans the paste after a successful save", async () => {
    const plan = vi.fn(() => "planned");
    await expect(saveBeforePaste(() => Promise.resolve(), plan)).resolves.toBe("planned");
    expect(plan).toHaveBeenCalledOnce();
  });
});

describe("paste recovery", () => {
  it("replays the original request after a lost response", () => {
    const pending: PendingPaste = { requestId: "request-1", addresses: [[3]] };
    expect(classifyPasteFailure(new Error("response lost"))).toMatchObject({ retainPending: true });
    expect(planPaste(pending, undefined, [[3]], () => "new")).toEqual({
      kind: "request",
      requestId: "request-1",
    });
    expect(planPaste(pending, undefined, [[4]], () => "new")).toEqual({
      kind: "destinationConflict",
    });
  });

  it("fences after an uncertain outcome instead of replaying", () => {
    expect(
      classifyPasteFailure(new Error("paste failed", { cause: { pasteOutcomeUncertain: true } })),
    ).toMatchObject({ kind: "uncertain", retainPending: false, fence: "uncertain" });
    expect(planPaste(undefined, "uncertain", [[3]], () => "new")).toEqual({
      kind: "reopen",
      fence: "uncertain",
    });
  });
});

describe("samePasteDestination", () => {
  it("ignores selection and duplicate ordering", () => {
    expect(samePasteDestination([[1, 0], [2], [1, 0]], [[2], [1, 0]])).toBe(true);
  });

  it("distinguishes different destinations", () => {
    expect(samePasteDestination([[1]], [[0]])).toBe(false);
    expect(samePasteDestination([[1]], [[1, 0]])).toBe(false);
    expect(samePasteDestination([], [[0]])).toBe(false);
  });
});
