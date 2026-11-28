import { FRAME_DEFAULTS } from "./types";

/**
 * Timer scheduling hooks for deterministic unit testing.
 */
export interface TitleBarTimerAdapter {
  schedule(callback: () => void, delayMs: number): ReturnType<typeof setTimeout>;
  cancel(handle: ReturnType<typeof setTimeout>): void;
}

/**
 * Options for configuring the auto-retracting titlebar controller.
 */
export interface TitleBarControllerOptions {
  isAutoHide: () => boolean;
  barHeightPx?: number;
  triggerZonePx?: number;
  hideDelayMs?: number;
  timers?: TitleBarTimerAdapter;
}

/**
 * Reactive controller interface returned by {@link createTitleBarController}.
 */
export interface TitleBarController {
  readonly hovered: boolean;
  readonly focusWithin: boolean;
  readonly interactionLocked: boolean;
  readonly revealed: boolean;
  handlePointerMove(clientY: number): void;
  handleBarPointerEnter(): void;
  handleBarPointerLeave(): void;
  handleWindowPointerLeave(): void;
  handleFocusIn(): void;
  handleFocusOut(remainsInsideBar: boolean): void;
  setInteractionLock(locked: boolean): void;
  destroy(): void;
}

const DEFAULT_TIMERS: TitleBarTimerAdapter = {
  schedule: (callback, delayMs) => globalThis.setTimeout(callback, delayMs),
  cancel: (handle) => {
    globalThis.clearTimeout(handle);
  },
};

/**
 * Creates a reactive controller governing when the frameless titlebar slides
 * into view near the top edge and retracts once the pointer and focus leave.
 */
export function createTitleBarController(options: TitleBarControllerOptions): TitleBarController {
  const barHeightPx = options.barHeightPx ?? FRAME_DEFAULTS.titleBarHeight;
  const triggerZonePx = options.triggerZonePx ?? FRAME_DEFAULTS.titleBarTriggerZone;
  const hideDelayMs = options.hideDelayMs ?? FRAME_DEFAULTS.titleBarHideDelayMs;
  const timers = options.timers ?? DEFAULT_TIMERS;

  let hovered = $state(false);
  let pointerInsideBar = $state(false);
  let focusWithin = $state(false);
  let interactionLocked = $state(false);
  let hideTimer: ReturnType<typeof setTimeout> | null = null;

  const revealed = $derived(!options.isAutoHide() || hovered || focusWithin || interactionLocked);

  function cancelPendingHide(): void {
    if (hideTimer !== null) {
      timers.cancel(hideTimer);
      hideTimer = null;
    }
  }

  function scheduleHide(): void {
    if (hideTimer !== null || pointerInsideBar) {
      return;
    }
    hideTimer = timers.schedule(() => {
      hideTimer = null;
      if (!pointerInsideBar) {
        hovered = false;
      }
    }, hideDelayMs);
  }

  function handlePointerMove(clientY: number): void {
    if (!Number.isFinite(clientY)) {
      return;
    }
    if (clientY >= 0 && clientY <= triggerZonePx) {
      cancelPendingHide();
      hovered = true;
      return;
    }
    if (hovered && !pointerInsideBar && clientY > barHeightPx + 8) {
      scheduleHide();
    }
  }

  function handleBarPointerEnter(): void {
    pointerInsideBar = true;
    cancelPendingHide();
    hovered = true;
  }

  function handleBarPointerLeave(): void {
    pointerInsideBar = false;
    scheduleHide();
  }

  function handleWindowPointerLeave(): void {
    pointerInsideBar = false;
    scheduleHide();
  }

  function handleFocusIn(): void {
    cancelPendingHide();
    focusWithin = true;
  }

  function handleFocusOut(remainsInsideBar: boolean): void {
    focusWithin = remainsInsideBar;
    if (!remainsInsideBar && !pointerInsideBar) {
      scheduleHide();
    }
  }

  function setInteractionLock(locked: boolean): void {
    interactionLocked = locked;
    if (locked) {
      cancelPendingHide();
    }
  }

  function destroy(): void {
    cancelPendingHide();
  }

  return {
    get hovered() {
      return hovered;
    },
    get focusWithin() {
      return focusWithin;
    },
    get interactionLocked() {
      return interactionLocked;
    },
    get revealed() {
      return revealed;
    },
    handlePointerMove,
    handleBarPointerEnter,
    handleBarPointerLeave,
    handleWindowPointerLeave,
    handleFocusIn,
    handleFocusOut,
    setInteractionLock,
    destroy,
  };
}
