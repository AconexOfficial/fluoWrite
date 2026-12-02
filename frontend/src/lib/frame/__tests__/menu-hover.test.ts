import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import {
  createMenuHoverOpen,
  MENU_HOVER_OPEN_DELAY_MS,
  type MenuHoverOpenController,
  type MenuHoverPointerEvent,
} from "../menu-hover";

function mouse(buttons = 0): MenuHoverPointerEvent {
  return { pointerType: "mouse", buttons };
}

function enterAndMove(hover: MenuHoverOpenController, pointer = mouse()): void {
  hover.handlePointerEnter(pointer);
  hover.handlePointerMove(pointer);
}

describe("createMenuHoverOpen", () => {
  beforeEach(() => {
    vi.useFakeTimers();
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  it("uses the approved 200 ms dwell", () => {
    expect(MENU_HOVER_OPEN_DELAY_MS).toBe(200);
  });

  it("does not arm from a boundary-only pointerenter", () => {
    const open = vi.fn();
    const hover = createMenuHoverOpen({ isOpen: () => false, open });

    hover.handlePointerEnter(mouse());
    vi.advanceTimersByTime(MENU_HOVER_OPEN_DELAY_MS * 2);

    expect(open).not.toHaveBeenCalled();
  });

  it("opens a closed menu once after moving and resting for the shared dwell", () => {
    const open = vi.fn();
    const hover = createMenuHoverOpen({ isOpen: () => false, open });

    enterAndMove(hover);
    vi.advanceTimersByTime(MENU_HOVER_OPEN_DELAY_MS - 1);
    expect(open).not.toHaveBeenCalled();

    vi.advanceTimersByTime(1);
    expect(open).toHaveBeenCalledTimes(1);

    // A completed hover must not reopen a menu that is later dismissed.
    vi.advanceTimersByTime(MENU_HOVER_OPEN_DELAY_MS * 4);
    expect(open).toHaveBeenCalledTimes(1);
  });

  it("opens immediately when another open menu hands off the pointer", () => {
    const open = vi.fn();
    const hover = createMenuHoverOpen({ isOpen: () => false, open });

    expect(hover.handleHoverHandoff()).toBe(true);

    expect(open).toHaveBeenCalledTimes(1);
    vi.advanceTimersByTime(MENU_HOVER_OPEN_DELAY_MS * 2);
    expect(open).toHaveBeenCalledTimes(1);
  });

  it("does not hand off while blocked or already open", () => {
    const blockedOpen = vi.fn();
    const blocked = createMenuHoverOpen({ isOpen: () => false, open: blockedOpen });
    blocked.setBlocked(true);
    expect(blocked.handleHoverHandoff()).toBe(false);
    expect(blockedOpen).not.toHaveBeenCalled();

    const openMenu = vi.fn();
    const alreadyOpen = createMenuHoverOpen({ isOpen: () => true, open: openMenu });
    expect(alreadyOpen.handleHoverHandoff()).toBe(false);
    expect(openMenu).not.toHaveBeenCalled();
  });

  it("cancels a pending opening when the pointer leaves early", () => {
    const open = vi.fn();
    const hover = createMenuHoverOpen({ isOpen: () => false, open });

    enterAndMove(hover);
    vi.advanceTimersByTime(MENU_HOVER_OPEN_DELAY_MS / 2);
    hover.handlePointerLeave();
    vi.advanceTimersByTime(MENU_HOVER_OPEN_DELAY_MS * 2);

    expect(open).not.toHaveBeenCalled();
  });

  it("cancels a pending opening on pointer down or keydown", () => {
    const pointerDownOpen = vi.fn();
    const pointerDownHover = createMenuHoverOpen({
      isOpen: () => false,
      open: pointerDownOpen,
    });
    enterAndMove(pointerDownHover);
    pointerDownHover.handlePointerDown();
    vi.advanceTimersByTime(MENU_HOVER_OPEN_DELAY_MS * 2);
    expect(pointerDownOpen).not.toHaveBeenCalled();

    const keyDownOpen = vi.fn();
    const keyDownHover = createMenuHoverOpen({ isOpen: () => false, open: keyDownOpen });
    enterAndMove(keyDownHover);
    keyDownHover.handleKeyDown();
    vi.advanceTimersByTime(MENU_HOVER_OPEN_DELAY_MS * 2);
    expect(keyDownOpen).not.toHaveBeenCalled();
  });

  it("ignores touch contact and a drag entering the trigger", () => {
    const open = vi.fn();
    const hover = createMenuHoverOpen({ isOpen: () => false, open });

    enterAndMove(hover, { pointerType: "touch" });
    vi.advanceTimersByTime(MENU_HOVER_OPEN_DELAY_MS * 2);
    enterAndMove(hover, mouse(1));
    vi.advanceTimersByTime(MENU_HOVER_OPEN_DELAY_MS * 2);

    expect(open).not.toHaveBeenCalled();
  });

  it("does not arm while the menu is already open", () => {
    const open = vi.fn();
    const hover = createMenuHoverOpen({ isOpen: () => true, open });

    enterAndMove(hover);
    vi.advanceTimersByTime(MENU_HOVER_OPEN_DELAY_MS * 2);

    expect(open).not.toHaveBeenCalled();
  });

  it("does not reopen after dismissal without pointer movement", () => {
    let menuOpen = false;
    const open = vi.fn(() => {
      menuOpen = true;
    });
    const hover = createMenuHoverOpen({ isOpen: () => menuOpen, open });

    enterAndMove(hover);
    vi.advanceTimersByTime(MENU_HOVER_OPEN_DELAY_MS);
    expect(open).toHaveBeenCalledTimes(1);

    // Bits UI removes its body pointer-events lock when the menu closes. A
    // stationary pointer receives synthetic leave/enter boundary events only.
    menuOpen = false;
    hover.handlePointerLeave();
    hover.handlePointerEnter(mouse());
    vi.advanceTimersByTime(MENU_HOVER_OPEN_DELAY_MS * 2);
    expect(open).toHaveBeenCalledTimes(1);

    // A genuine leave and re-entry with movement can arm again.
    hover.handlePointerLeave();
    hover.handlePointerEnter(mouse());
    hover.handlePointerMove(mouse());
    vi.advanceTimersByTime(MENU_HOVER_OPEN_DELAY_MS);
    expect(open).toHaveBeenCalledTimes(2);
  });

  it("cancels a pending dwell on a blocked transition even after unblocking", () => {
    const open = vi.fn();
    const hover = createMenuHoverOpen({ isOpen: () => false, open });

    enterAndMove(hover);
    vi.advanceTimersByTime(MENU_HOVER_OPEN_DELAY_MS / 2);
    hover.setBlocked(true);
    hover.setBlocked(false);
    vi.advanceTimersByTime(MENU_HOVER_OPEN_DELAY_MS * 2);

    expect(open).not.toHaveBeenCalled();
  });

  it("does not arm while blocked and allows a fresh hover after unblocking", () => {
    const open = vi.fn();
    const hover = createMenuHoverOpen({ isOpen: () => false, open });

    hover.setBlocked(true);
    enterAndMove(hover);
    vi.advanceTimersByTime(MENU_HOVER_OPEN_DELAY_MS * 2);
    expect(open).not.toHaveBeenCalled();

    hover.setBlocked(false);
    enterAndMove(hover);
    vi.advanceTimersByTime(MENU_HOVER_OPEN_DELAY_MS);
    expect(open).toHaveBeenCalledTimes(1);
  });

  it("restarts the full dwell after leaving and re-entering", () => {
    const open = vi.fn();
    const hover = createMenuHoverOpen({ isOpen: () => false, open });

    enterAndMove(hover);
    vi.advanceTimersByTime(MENU_HOVER_OPEN_DELAY_MS - 100);
    hover.handlePointerLeave();
    enterAndMove(hover);

    // The first hover's deadline passes without opening; the second keeps its full dwell.
    vi.advanceTimersByTime(100);
    expect(open).not.toHaveBeenCalled();
    vi.advanceTimersByTime(MENU_HOVER_OPEN_DELAY_MS - 100);
    expect(open).toHaveBeenCalledTimes(1);
  });

  it("cancels a pending opening when interaction context is lost", () => {
    const open = vi.fn();
    const hover = createMenuHoverOpen({ isOpen: () => false, open });

    enterAndMove(hover);
    vi.advanceTimersByTime(MENU_HOVER_OPEN_DELAY_MS / 2);
    // Window blur uses this cancellation path without a pointerleave.
    hover.cancel();
    vi.advanceTimersByTime(MENU_HOVER_OPEN_DELAY_MS * 2);

    expect(open).not.toHaveBeenCalled();
  });

  it("cancels pending work on teardown and ignores later activation", () => {
    const open = vi.fn();
    const hover = createMenuHoverOpen({ isOpen: () => false, open });

    enterAndMove(hover);
    vi.advanceTimersByTime(MENU_HOVER_OPEN_DELAY_MS / 2);
    hover.destroy();
    vi.advanceTimersByTime(MENU_HOVER_OPEN_DELAY_MS * 2);
    enterAndMove(hover);
    vi.advanceTimersByTime(MENU_HOVER_OPEN_DELAY_MS * 2);

    expect(open).not.toHaveBeenCalled();
  });
});
