import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { createTitleBarController } from "../titlebar-state.svelte";
import { FRAME_DEFAULTS } from "../types";

describe("createTitleBarController", () => {
  beforeEach(() => {
    vi.useFakeTimers();
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  it("starts hidden when autoHide is true and reveals across the full top trigger zone", () => {
    const controller = createTitleBarController({
      isAutoHide: () => true,
    });

    expect(controller.revealed).toBe(false);

    // Outside the 40px trigger zone stays hidden.
    controller.handlePointerMove(FRAME_DEFAULTS.titleBarTriggerZone + 10);
    expect(controller.revealed).toBe(false);

    // Entering anywhere inside the full 40px trigger zone reveals immediately.
    controller.handlePointerMove(FRAME_DEFAULTS.titleBarTriggerZone);
    expect(controller.revealed).toBe(true);

    // Moving below the bar retracts after the default 350ms grace delay.
    controller.handlePointerMove(FRAME_DEFAULTS.titleBarHeight + 20);
    vi.advanceTimersByTime(FRAME_DEFAULTS.titleBarHideDelayMs - 1);
    expect(controller.revealed).toBe(true);
    vi.advanceTimersByTime(1);
    expect(controller.revealed).toBe(false);

    controller.destroy();
  });

  it("retracts after delay once pointer moves below the bar and cancels retract on re-enter", () => {
    const controller = createTitleBarController({
      isAutoHide: () => true,
      barHeightPx: 40,
      triggerZonePx: 14,
      hideDelayMs: 250,
    });

    controller.handlePointerMove(6);
    expect(controller.revealed).toBe(true);

    // Move cursor down into main stage; still revealed until delay elapses.
    controller.handlePointerMove(120);
    vi.advanceTimersByTime(150);
    expect(controller.revealed).toBe(true);

    // Re-entering bar cancels pending retract.
    controller.handleBarPointerEnter();
    vi.advanceTimersByTime(300);
    expect(controller.revealed).toBe(true);

    // Leaving bar schedules retract and hides after full delay.
    controller.handleBarPointerLeave();
    vi.advanceTimersByTime(249);
    expect(controller.revealed).toBe(true);
    vi.advanceTimersByTime(1);
    expect(controller.revealed).toBe(false);

    controller.destroy();
  });

  it("stays revealed while focus is inside or interaction is locked", () => {
    const controller = createTitleBarController({
      isAutoHide: () => true,
      hideDelayMs: 200,
    });

    controller.handleFocusIn();
    expect(controller.revealed).toBe(true);

    // Focus moving between buttons inside bar keeps it revealed.
    controller.handleFocusOut(true);
    vi.advanceTimersByTime(500);
    expect(controller.revealed).toBe(true);

    // Focus leaving bar triggers delayed retract (hovered was never true, so revealed drops immediately).
    controller.handleFocusOut(false);
    expect(controller.revealed).toBe(false);

    controller.setInteractionLock(true);
    expect(controller.revealed).toBe(true);
    controller.setInteractionLock(false);
    expect(controller.revealed).toBe(false);

    controller.destroy();
  });

  it("remains always revealed when autoHide setting is disabled", () => {
    let autoHide = false;
    const controller = createTitleBarController({
      isAutoHide: () => autoHide,
    });

    expect(controller.revealed).toBe(true);
    controller.handlePointerMove(300);
    vi.advanceTimersByTime(1000);
    expect(controller.revealed).toBe(true);

    autoHide = true;
    expect(controller.revealed).toBe(false);

    controller.destroy();
  });

  it("clears pending hide timers on destroy", () => {
    const controller = createTitleBarController({
      isAutoHide: () => true,
      hideDelayMs: 200,
    });

    controller.handleBarPointerEnter();
    controller.handleWindowPointerLeave();
    controller.destroy();

    vi.advanceTimersByTime(500);
    expect(controller.hovered).toBe(true);
  });
});
