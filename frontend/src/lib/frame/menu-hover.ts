/**
 * Dwell before a closed top-bar menu opens from pointer rest.
 *
 * In Windows desktop trials, 300 ms was more responsive than 400 ms and both
 * kept the menus closed during quick pointer crossings.
 */
export const MENU_HOVER_OPEN_DELAY_MS = 300;

/** Minimal pointer data needed to reject touch contact and in-progress drags. */
export interface MenuHoverPointerEvent {
  readonly pointerType: string;
  readonly buttons?: number;
}

/** Callbacks that let the hover controller skip unavailable menus. */
export interface MenuHoverOpenOptions {
  /** Reports whether the menu is currently open. */
  isOpen: () => boolean;
  /** Reports whether the window still owns focus; defaults to focused. */
  isFocused?: () => boolean;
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
 * Leaving, pressing, typing, losing focus, blocking the trigger, or tearing
 * down cancels a pending opening.
 */
export function createMenuHoverOpen(options: MenuHoverOpenOptions): MenuHoverOpenController {
  let timer: ReturnType<typeof setTimeout> | null = null;
  let blocked = false;
  let destroyed = false;
  let pointerInside = false;

  function canOpen(): boolean {
    return !destroyed && !blocked && (options.isFocused?.() ?? true) && !options.isOpen();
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

  function handlePointerMove(event: MenuHoverPointerEvent): void {
    // Synthetic layout-change boundary events have no accompanying pointermove.
    if (!pointerInside || event.pointerType !== "mouse" || (event.buttons ?? 0) !== 0) {
      cancel();
      return;
    }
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
    setBlocked,
    cancel,
    destroy,
  };
}
