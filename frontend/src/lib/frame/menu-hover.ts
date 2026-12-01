/**
 * Dwell before a closed top-bar menu opens from pointer rest.
 *
 * In Windows desktop trials, 300 ms was more responsive than 400 ms and both
 * kept the menus closed during quick pointer crossings.
 */
export const MENU_HOVER_OPEN_DELAY_MS = 300;

/**
 * Grace period after the pointer leaves a hover-opened trigger and dropdown.
 *
 * This covers the portaled content gap and brief diagonal detours without
 * leaving a departed menu open indefinitely.
 */
export const MENU_HOVER_EXIT_DELAY_MS = 160;

/** Small tolerance for fractional edge coordinates; the bridge covers the gap. */
export const MENU_HOVER_PATH_TOLERANCE_PX = 2;

/** Minimal pointer data needed to reject touch contact and in-progress drags. */
export interface MenuHoverPointerEvent {
  readonly pointerType: string;
  readonly buttons?: number;
}

/** Screen-space point used to keep the pointer within the trigger-to-content path. */
export interface MenuHoverPoint {
  readonly x: number;
  readonly y: number;
}

/** Rectangle subset shared by DOMRect and test doubles. */
export interface MenuHoverRect {
  readonly left: number;
  readonly top: number;
  readonly right: number;
  readonly bottom: number;
}

/**
 * Callbacks that let the hover controller skip unavailable menus.
 *
 * Window focus is intentionally not consulted: hover opening must still work
 * while the Wails app is inactive but receiving pointer events.
 */
export interface MenuHoverOpenOptions {
  /** Reports whether the menu is currently open. */
  isOpen: () => boolean;
  /** Opens the menu after the dwell elapses. */
  open: () => void;
}

/** Handle-based controller attached to an existing dropdown trigger. */
export interface MenuHoverOpenController {
  readonly handlePointerEnter: (event: MenuHoverPointerEvent) => void;
  readonly handlePointerMove: (event: MenuHoverPointerEvent) => void;
  readonly handlePointerLeave: () => void;
  readonly handlePointerDown: () => void;
  readonly handleKeyDown: () => void;
  readonly handleHoverHandoff: () => boolean;
  readonly setBlocked: (blocked: boolean) => void;
  readonly cancel: () => void;
  readonly destroy: () => void;
}

/**
 * Arms one bounded timer while a mouse moves over a closed menu trigger.
 *
 * Arming requires a mouse `pointermove`, not just `pointerenter`. Layout and
 * pointer-events changes under a stationary pointer fire boundary events
 * without a pointermove, so this prevents Bits UI's body pointer lock from
 * reopening a menu the user dismissed without moving.
 *
 * Leaving, pressing, typing, blocking the trigger, or tearing down cancels a
 * pending opening.
 */
export function createMenuHoverOpen(options: MenuHoverOpenOptions): MenuHoverOpenController {
  let timer: ReturnType<typeof setTimeout> | null = null;
  let blocked = false;
  let destroyed = false;
  let pointerInside = false;

  function canOpen(): boolean {
    return !destroyed && !blocked && !options.isOpen();
  }

  function cancel(): void {
    if (timer !== null) {
      clearTimeout(timer);
      timer = null;
    }
  }

  function setBlocked(nextBlocked: boolean): void {
    blocked = nextBlocked;
    if (nextBlocked) {
      // Cancel an opening that was armed before the trigger became unavailable.
      cancel();
    }
  }

  function handlePointerEnter(event: MenuHoverPointerEvent): void {
    pointerInside = event.pointerType === "mouse";
    if (!pointerInside || (event.buttons ?? 0) !== 0) {
      cancel();
    }
  }

  function arm(): void {
    // Keep the original deadline while the pointer moves within the trigger.
    if (!canOpen() || timer !== null) {
      return;
    }

    timer = setTimeout(() => {
      timer = null;
      if (!canOpen()) {
        return;
      }
      options.open();
    }, MENU_HOVER_OPEN_DELAY_MS);
  }

  function handlePointerMove(event: MenuHoverPointerEvent): void {
    // Synthetic layout-change boundary events have no accompanying pointermove.
    if (!pointerInside || event.pointerType !== "mouse" || (event.buttons ?? 0) !== 0) {
      cancel();
      return;
    }
    arm();
  }

  function handleHoverHandoff(): boolean {
    // The pointer already reached this trigger while another menu held Bits
    // UI's body pointer lock. Switching between open menus skips the all-closed
    // dwell so the replacement opens immediately.
    pointerInside = true;
    if (!canOpen()) return false;
    cancel();
    options.open();
    return true;
  }

  function handlePointerLeave(): void {
    pointerInside = false;
    cancel();
  }

  function handlePointerDown(): void {
    // Bits UI opens or toggles the menu from its own pointerdown handler; only
    // the pending hover timer needs clearing here.
    cancel();
  }

  function handleKeyDown(): void {
    // Bits UI owns keyboard activation; drop any pending hover activation.
    cancel();
  }

  function destroy(): void {
    destroyed = true;
    pointerInside = false;
    cancel();
  }

  return {
    handlePointerEnter,
    handlePointerMove,
    handlePointerLeave,
    handlePointerDown,
    handleKeyDown,
    handleHoverHandoff,
    setBlocked,
    cancel,
    destroy,
  };
}

/** Callbacks that close a menu only after a hover-opened pointer departs. */
export interface MenuHoverDismissOptions {
  /** Reports whether the open menu was opened by hover. */
  isActive: () => boolean;
  /** Reports whether the pointer remains over the trigger, dropdown, or gap. */
  isInside: (point: MenuHoverPoint) => boolean;
  /** Closes the hover-opened menu after the departure grace elapses. */
  close: () => void;
}

/** Handle-based departure tracker for a hover-opened menu. */
export interface MenuHoverDismissController {
  readonly handlePointerMove: (point: MenuHoverPoint) => void;
  readonly handlePointerExit: () => void;
  readonly cancel: () => void;
  readonly destroy: () => void;
}

/**
 * Closes a hover-opened menu after the pointer leaves its trigger and content.
 *
 * The content is portaled with a small side offset, so containment uses
 * inflated rectangles rather than pointerleave events that fire when Bits UI's
 * body pointer lock changes. A short grace period also absorbs diagonal travel
 * through the gap without letting genuine departures leave the menu open.
 */
export function createMenuHoverDismiss(
  options: MenuHoverDismissOptions,
): MenuHoverDismissController {
  let timer: ReturnType<typeof setTimeout> | null = null;
  let destroyed = false;

  function cancel(): void {
    if (timer !== null) {
      clearTimeout(timer);
      timer = null;
    }
  }

  function handlePointerMove(point: MenuHoverPoint): void {
    if (destroyed || !options.isActive()) {
      cancel();
      return;
    }
    if (options.isInside(point)) {
      cancel();
      return;
    }
    if (timer !== null) {
      return;
    }

    timer = setTimeout(() => {
      timer = null;
      if (destroyed || !options.isActive()) {
        return;
      }
      options.close();
    }, MENU_HOVER_EXIT_DELAY_MS);
  }

  function handlePointerExit(): void {
    if (destroyed || !options.isActive()) {
      return;
    }
    cancel();
    options.close();
  }

  function destroy(): void {
    destroyed = true;
    cancel();
  }

  return { handlePointerMove, handlePointerExit, cancel, destroy };
}

/** Viewport dimensions used to recognize pointer coordinates outside the app. */
export interface MenuHoverViewport {
  readonly width: number;
  readonly height: number;
}

/** Minimal pointerout data for distinguishing a real window exit. */
export interface MenuHoverPointerExitEvent {
  readonly pointerType: string;
  readonly relatedTarget: EventTarget | null;
  readonly clientX: number;
  readonly clientY: number;
}

/**
 * Reports whether a pointerout represents the pointer leaving the viewport.
 *
 * A stationary pointer still inside the window can receive synthetic boundary
 * events when Bits UI applies its body pointer lock. Real direct exits from the
 * trigger or dropdown report coordinates outside the viewport, so boundary
 * evidence distinguishes them from the synthetic lock events.
 */
export function isWindowPointerExit(
  event: MenuHoverPointerExitEvent,
  viewport: MenuHoverViewport,
): boolean {
  if (event.pointerType !== "mouse" || event.relatedTarget !== null) {
    return false;
  }
  return (
    event.clientX < 0 ||
    event.clientY < 0 ||
    event.clientX >= viewport.width ||
    event.clientY >= viewport.height
  );
}

/**
 * Reports whether a pointer point remains within the trigger, dropdown, or the
 * bounded bridge spanning their actual edges.
 */
export function isPointWithinHoverPath(
  point: MenuHoverPoint,
  triggerRect: MenuHoverRect | null,
  contentRect: MenuHoverRect | null,
  tolerancePx = MENU_HOVER_PATH_TOLERANCE_PX,
): boolean {
  if (triggerRect !== null && isPointWithinRect(point, triggerRect, tolerancePx)) {
    return true;
  }
  if (contentRect !== null && isPointWithinRect(point, contentRect, tolerancePx)) {
    return true;
  }
  return (
    triggerRect !== null &&
    contentRect !== null &&
    isPointWithinBridge(point, triggerRect, contentRect, tolerancePx)
  );
}

function isPointWithinBridge(
  point: MenuHoverPoint,
  triggerRect: MenuHoverRect,
  contentRect: MenuHoverRect,
  tolerancePx: number,
): boolean {
  // Bridges span the union of both rects along the gap's cross-axis, so unequal
  // widths and diagonal travel between the trigger and dropdown stay inside.
  if (contentRect.top >= triggerRect.bottom) {
    return isPointWithinRect(
      point,
      {
        left: Math.min(triggerRect.left, contentRect.left),
        right: Math.max(triggerRect.right, contentRect.right),
        top: triggerRect.bottom,
        bottom: contentRect.top,
      },
      tolerancePx,
    );
  }
  if (triggerRect.top >= contentRect.bottom) {
    return isPointWithinRect(
      point,
      {
        left: Math.min(triggerRect.left, contentRect.left),
        right: Math.max(triggerRect.right, contentRect.right),
        top: contentRect.bottom,
        bottom: triggerRect.top,
      },
      tolerancePx,
    );
  }
  if (contentRect.left >= triggerRect.right) {
    return isPointWithinRect(
      point,
      {
        left: triggerRect.right,
        right: contentRect.left,
        top: Math.min(triggerRect.top, contentRect.top),
        bottom: Math.max(triggerRect.bottom, contentRect.bottom),
      },
      tolerancePx,
    );
  }
  if (triggerRect.left >= contentRect.right) {
    return isPointWithinRect(
      point,
      {
        left: contentRect.right,
        right: triggerRect.left,
        top: Math.min(triggerRect.top, contentRect.top),
        bottom: Math.max(triggerRect.bottom, contentRect.bottom),
      },
      tolerancePx,
    );
  }
  return false;
}

function isPointWithinRect(
  point: MenuHoverPoint,
  rect: MenuHoverRect,
  tolerancePx: number,
): boolean {
  return (
    point.x >= rect.left - tolerancePx &&
    point.x <= rect.right + tolerancePx &&
    point.y >= rect.top - tolerancePx &&
    point.y <= rect.bottom + tolerancePx
  );
}
