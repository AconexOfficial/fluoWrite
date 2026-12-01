import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import {
  createMenuHoverDismiss,
  isPointWithinHoverPath,
  isWindowPointerExit,
  MENU_HOVER_EXIT_DELAY_MS,
  type MenuHoverPointerExitEvent,
  type MenuHoverRect,
} from "../menu-hover";

const triggerRect: MenuHoverRect = { left: 100, top: 100, right: 280, bottom: 130 };
const contentRect: MenuHoverRect = { left: 100, top: 135, right: 280, bottom: 220 };
const narrowTriggerRect: MenuHoverRect = { left: 100, top: 100, right: 180, bottom: 130 };
const offsetWideContentRect: MenuHoverRect = { left: 220, top: 135, right: 460, bottom: 220 };

describe("isPointWithinHoverPath", () => {
  it("bridges the portaled gap and near-edge diagonal travel", () => {
    expect(isPointWithinHoverPath({ x: 150, y: 132.5 }, triggerRect, contentRect)).toBe(true);
    expect(isPointWithinHoverPath({ x: 281, y: 132.5 }, triggerRect, contentRect)).toBe(true);
    expect(isPointWithinHoverPath({ x: 150, y: 140 }, triggerRect, contentRect)).toBe(true);
  });

  it("bridges widened unequal rects beyond inflated per-rect edges", () => {
    // x=200 lies outside both rects plus the old 8 px inflation, but inside the
    // bridge spanning their actual horizontal union.
    expect(
      isPointWithinHoverPath({ x: 200, y: 132.5 }, narrowTriggerRect, offsetWideContentRect),
    ).toBe(true);
    expect(
      isPointWithinHoverPath({ x: 440, y: 132.5 }, narrowTriggerRect, offsetWideContentRect),
    ).toBe(true);
  });

  it("reports movement away from both regions as outside", () => {
    expect(isPointWithinHoverPath({ x: 320, y: 132 }, triggerRect, contentRect)).toBe(false);
    expect(isPointWithinHoverPath({ x: 150, y: 230 }, triggerRect, contentRect)).toBe(false);
  });
});

describe("isWindowPointerExit", () => {
  const viewport = { width: 1000, height: 700 };
  const elsewhere = new EventTarget();

  function exitEvent(
    overrides: Partial<MenuHoverPointerExitEvent> = {},
  ): MenuHoverPointerExitEvent {
    return {
      pointerType: "mouse",
      relatedTarget: null,
      clientX: 1000,
      clientY: 130,
      ...overrides,
    };
  }

  it("accepts real direct exits from the trigger or dropdown edge", () => {
    // The event target is not part of the check: both a trigger- and a
    // content-targeted exit report coordinates outside the viewport.
    expect(isWindowPointerExit(exitEvent(), viewport)).toBe(true);
    expect(isWindowPointerExit(exitEvent({ clientX: 130, clientY: 700 }), viewport)).toBe(true);
    expect(isWindowPointerExit(exitEvent({ clientX: -1, clientY: 130 }), viewport)).toBe(true);
    expect(isWindowPointerExit(exitEvent({ clientX: 130, clientY: -1 }), viewport)).toBe(true);
  });

  it("rejects the stationary synthetic body-lock boundary inside the viewport", () => {
    expect(isWindowPointerExit(exitEvent({ clientX: 130, clientY: 130 }), viewport)).toBe(false);
  });

  it("rejects movement between elements, touch, and in-viewport boundary events", () => {
    expect(
      isWindowPointerExit(exitEvent({ relatedTarget: elsewhere, clientX: 1000 }), viewport),
    ).toBe(false);
    expect(isWindowPointerExit(exitEvent({ pointerType: "touch" }), viewport)).toBe(false);
    expect(isWindowPointerExit(exitEvent({ clientX: 999, clientY: 699 }), viewport)).toBe(false);
  });
});

describe("createMenuHoverDismiss", () => {
  beforeEach(() => {
    vi.useFakeTimers();
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  it("closes a hover-opened menu after the departure grace", () => {
    const close = vi.fn();
    const dismiss = createMenuHoverDismiss({
      isActive: () => true,
      isInside: () => false,
      close,
    });

    dismiss.handlePointerMove({ x: 400, y: 400 });
    vi.advanceTimersByTime(MENU_HOVER_EXIT_DELAY_MS - 1);
    expect(close).not.toHaveBeenCalled();

    vi.advanceTimersByTime(1);
    expect(close).toHaveBeenCalledTimes(1);
  });

  it("does not close after hover ownership ends before the grace elapses", () => {
    let active = true;
    const close = vi.fn();
    const dismiss = createMenuHoverDismiss({
      isActive: () => active,
      isInside: () => false,
      close,
    });

    dismiss.handlePointerMove({ x: 400, y: 400 });
    active = false;
    vi.advanceTimersByTime(MENU_HOVER_EXIT_DELAY_MS * 2);

    expect(close).not.toHaveBeenCalled();
  });

  it("cancels the close when the pointer returns to the trigger or dropdown", () => {
    const close = vi.fn();
    const dismiss = createMenuHoverDismiss({
      isActive: () => true,
      isInside: (point) => isPointWithinHoverPath(point, triggerRect, contentRect),
      close,
    });

    dismiss.handlePointerMove({ x: 400, y: 400 });
    vi.advanceTimersByTime(MENU_HOVER_EXIT_DELAY_MS / 2);
    dismiss.handlePointerMove({ x: 150, y: 140 });
    vi.advanceTimersByTime(MENU_HOVER_EXIT_DELAY_MS * 2);

    expect(close).not.toHaveBeenCalled();
  });

  it("keeps a hover-opened menu open through a slow diagonal gap traversal", () => {
    const close = vi.fn();
    const dismiss = createMenuHoverDismiss({
      isActive: () => true,
      isInside: (point) => isPointWithinHoverPath(point, narrowTriggerRect, offsetWideContentRect),
      close,
    });

    // Travel slowly enough that the old exit timer would have fired between
    // points; the bridge across the unequal rects must keep the menu open.
    for (const point of [
      { x: 175, y: 129 },
      { x: 190, y: 131 },
      { x: 200, y: 132.5 },
      { x: 210, y: 134 },
      { x: 225, y: 136 },
    ]) {
      dismiss.handlePointerMove(point);
      vi.advanceTimersByTime(MENU_HOVER_EXIT_DELAY_MS * 2);
    }

    expect(close).not.toHaveBeenCalled();
  });

  it("closes immediately on a real top-level window exit", () => {
    const close = vi.fn();
    const dismiss = createMenuHoverDismiss({
      isActive: () => true,
      isInside: () => true,
      close,
    });

    dismiss.handlePointerExit();

    expect(close).toHaveBeenCalledTimes(1);
  });

  it("ignores pointer exit after hover ownership has ended", () => {
    const close = vi.fn();
    const dismiss = createMenuHoverDismiss({
      isActive: () => false,
      isInside: () => true,
      close,
    });

    dismiss.handlePointerExit();

    expect(close).not.toHaveBeenCalled();
  });

  it("does not close menus opened by click or keyboard", () => {
    const close = vi.fn();
    const dismiss = createMenuHoverDismiss({
      isActive: () => false,
      isInside: () => false,
      close,
    });

    dismiss.handlePointerMove({ x: 400, y: 400 });
    vi.advanceTimersByTime(MENU_HOVER_EXIT_DELAY_MS * 2);

    expect(close).not.toHaveBeenCalled();
  });

  it("cancels pending departure work on teardown", () => {
    const close = vi.fn();
    const dismiss = createMenuHoverDismiss({
      isActive: () => true,
      isInside: () => false,
      close,
    });

    dismiss.handlePointerMove({ x: 400, y: 400 });
    vi.advanceTimersByTime(MENU_HOVER_EXIT_DELAY_MS / 2);
    dismiss.destroy();
    vi.advanceTimersByTime(MENU_HOVER_EXIT_DELAY_MS * 2);

    expect(close).not.toHaveBeenCalled();
  });
});
