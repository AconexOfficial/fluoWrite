import { afterEach, describe, expect, it, vi } from "vitest";
import { createNamingInteraction } from "./naming.svelte";

afterEach(() => {
  vi.useRealTimers();
});

describe("naming interaction lifecycle", () => {
  it("keeps the live pointer sequence separate from click activation", () => {
    const naming = createNamingInteraction();

    naming.pointerSequence(true);
    expect(naming.pointerBlocked(false)).toBe(true);
    expect(naming.activationBlocked(false)).toBe(false);
  });

  it("suppresses a pointer-generated click even after the naming save settles", async () => {
    vi.useFakeTimers();
    const naming = createNamingInteraction();

    naming.pointerSequence(true);
    // The save may finish before the browser dispatches the pointer click.
    naming.beginClick(true, 1);
    expect(naming.pointerBlocked(false)).toBe(false);
    expect(naming.activationBlocked(false)).toBe(true);

    // Microtask-only delegated handlers must still observe suppression.
    await Promise.resolve();
    expect(naming.activationBlocked(false)).toBe(true);

    vi.runAllTimers();
    expect(naming.activationBlocked(false)).toBe(false);
  });

  it("does not let keyboard clicks consume or clear a live pointer sequence", () => {
    const naming = createNamingInteraction();

    naming.pointerSequence(true);
    naming.beginClick(true, 0);
    expect(naming.pointerPending).toBe(true);
    expect(naming.activationBlocked(false)).toBe(false);

    // The held mouse still produces a suppressed pointer click afterward.
    naming.beginClick(true, 1);
    expect(naming.activationDispatch).toBe(true);
  });

  it("ignores untrusted clicks and keeps the pointer sequence pending", () => {
    const naming = createNamingInteraction();

    naming.pointerSequence(true);
    naming.beginClick(false, 1);
    expect(naming.pointerPending).toBe(true);
    expect(naming.activationDispatch).toBe(false);
  });

  it("cancels both states on pointer cancellation", () => {
    const naming = createNamingInteraction();

    naming.pointerSequence(true);
    naming.pointerCancel();
    expect(naming.pointerBlocked(false)).toBe(false);
    expect(naming.activationBlocked(false)).toBe(false);
  });

  it("resets a stale sequence on the next pointer interaction", () => {
    const naming = createNamingInteraction();

    naming.pointerSequence(true);
    naming.pointerSequence(false);
    expect(naming.pointerBlocked(false)).toBe(false);
    expect(naming.activationBlocked(false)).toBe(false);
  });

  it("keeps unresolved naming independently blocking", () => {
    const naming = createNamingInteraction();

    naming.pointerSequence(false);
    expect(naming.pointerBlocked(true)).toBe(true);
    expect(naming.activationBlocked(true)).toBe(true);
  });
});
