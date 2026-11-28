import { describe, expect, it, vi } from "vitest";
import { confirmTransition, type SaveDecision } from "./unsaved";

describe("unsaved changes", () => {
  it("does not prompt or save when the project is clean", async () => {
    const ask = vi.fn<() => Promise<SaveDecision>>();
    const save = vi.fn<() => Promise<void>>();
    await expect(confirmTransition(false, ask, save)).resolves.toBe(true);
    expect(ask).not.toHaveBeenCalled();
    expect(save).not.toHaveBeenCalled();
  });

  it.each([
    { decision: "cancel", proceeds: false },
    { decision: "discard", proceeds: true },
  ] as const)("handles $decision without saving", async ({ decision, proceeds }) => {
    const save = vi.fn<() => Promise<void>>();
    await expect(confirmTransition(true, () => Promise.resolve(decision), save)).resolves.toBe(
      proceeds,
    );
    expect(save).not.toHaveBeenCalled();
  });

  it("only proceeds after the selected save succeeds", async () => {
    const ask = (): Promise<SaveDecision> => Promise.resolve("save");
    const save = vi.fn<() => Promise<void>>().mockRejectedValueOnce(new Error("Disk is full"));
    save.mockResolvedValueOnce(undefined);
    await expect(confirmTransition(true, ask, save)).rejects.toThrow("Disk is full");
    await expect(confirmTransition(true, ask, save)).resolves.toBe(true);
  });
});
