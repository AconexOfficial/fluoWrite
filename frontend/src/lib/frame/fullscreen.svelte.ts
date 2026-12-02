import type { WindowControlsBridge } from "./types";

/**
 * Reactive controller for the main window's native fullscreen state.
 */
export interface FullscreenController {
  readonly active: boolean;
  readonly pending: boolean;
  /** Requests a native fullscreen toggle, ignoring calls during a transition. */
  toggle(): Promise<void>;
  /** Re-reads the authoritative native state. Failed queries retain the last value. */
  sync(): Promise<void>;
  dispose(): void;
}

/** Subscribes to native transition signals. */
export type FullscreenSubscriber = (onChange: () => void) => () => void;

/**
 * Minimal keyboard shape accepted by {@link handleFullscreenKeydown}.
 */
export type FullscreenKeyEvent = Pick<
  KeyboardEvent,
  | "key"
  | "ctrlKey"
  | "metaKey"
  | "altKey"
  | "shiftKey"
  | "repeat"
  | "isComposing"
  | "defaultPrevented"
  | "preventDefault"
>;

export interface FullscreenKeyOptions {
  /** Surfaces such as dialogs own the keyboard while they are open. */
  modalOpen?: boolean;
  /**
   * Set false when no project workspace is open. Deliberate exit is always
   * allowed because an already-fullscreen window must remain escapable.
   */
  canEnter?: boolean;
}

/**
 * Returns true when an unmodified F11 press should be handled by the app.
 * Modified, already-prevented, or composing key events stay with their owner.
 */
export function isFullscreenShortcut(event: FullscreenKeyEvent): boolean {
  return (
    event.key === "F11" &&
    !event.ctrlKey &&
    !event.metaKey &&
    !event.altKey &&
    !event.shiftKey &&
    !event.defaultPrevented &&
    !event.isComposing
  );
}

/**
 * Handles an F11 keydown on the main window.
 *
 * Eligible F11 presses always prevent the webview default. Repeats and presses
 * while a native transition is in flight are consumed without toggling so a
 * held key cannot race the transition. Modal surfaces also consume the key
 * without changing window state. Returns true when the event was handled.
 */
export function handleFullscreenKeydown(
  event: FullscreenKeyEvent,
  controller: Pick<FullscreenController, "active" | "toggle">,
  options: FullscreenKeyOptions = {},
): boolean {
  if (!isFullscreenShortcut(event)) {
    return false;
  }
  event.preventDefault();
  if (event.repeat || options.modalOpen) {
    return true;
  }
  if (!controller.active && options.canEnter === false) {
    return true;
  }
  void controller.toggle();
  return true;
}

/** Maximum grace after the native call settles while awaiting confirmation. */
const TRANSITION_FALLBACK_MS = 2000;

/**
 * Creates a reactive fullscreen controller backed by the native window bridge.
 *
 * Native events and a startup query provide the authoritative state. Query
 * responses carry a request token so an older response can never overwrite a
 * newer transition, and failed queries leave the last confirmed state intact.
 * The native call lock is held until that promise settles; only then may a
 * bounded fallback release an unconfirmed transition.
 */
export function createFullscreenController(
  bridge: Pick<WindowControlsBridge, "toggleFullscreen" | "isFullscreen">,
  subscribe: FullscreenSubscriber,
): FullscreenController {
  let active = $state(false);
  let pending = $state(false);
  let disposed = false;
  let request = 0;
  let nativeCallPending = false;
  let transitionTarget: boolean | null = null;
  let targetConfirmed = false;
  let transitionTimer: ReturnType<typeof setTimeout> | undefined;
  let unsubscribe: (() => void) | undefined;

  function clearTransitionTimer(): void {
    if (transitionTimer !== undefined) {
      clearTimeout(transitionTimer);
      transitionTimer = undefined;
    }
  }

  function finishTransition(): void {
    pending = false;
    transitionTarget = null;
    targetConfirmed = false;
    clearTransitionTimer();
  }

  function startReleaseFallback(): void {
    if (disposed) {
      return;
    }
    clearTransitionTimer();
    transitionTimer = setTimeout(() => {
      transitionTimer = undefined;
      finishTransition();
    }, TRANSITION_FALLBACK_MS);
  }

  function transitionConfirmed(): boolean {
    return targetConfirmed;
  }

  async function sync(): Promise<void> {
    if (disposed) {
      return;
    }
    const currentRequest = ++request;
    let next: boolean | null;
    try {
      next = await bridge.isFullscreen();
    } catch {
      return;
    }
    if (currentRequest !== request || next === null) {
      return;
    }
    active = next;
    // Only a query that matches the requested direction confirms a transition.
    // A native event that still reports the old state must not release the
    // guard, and the native call lock always outlasts the call itself.
    targetConfirmed = transitionTarget !== null && next === transitionTarget;
    if (!nativeCallPending && pending && targetConfirmed) {
      finishTransition();
    }
  }

  async function toggle(): Promise<void> {
    if (disposed || pending || nativeCallPending) {
      return;
    }
    pending = true;
    nativeCallPending = true;
    transitionTarget = !active;
    targetConfirmed = false;
    clearTransitionTimer();
    try {
      await bridge.toggleFullscreen();
    } catch {
      // Reconcile below; a rejected toggle must not fabricate a state change.
    }
    nativeCallPending = false;
    if (transitionConfirmed()) {
      finishTransition();
      return;
    }
    // The call has settled, so the bounded grace period starts now. It never
    // cuts an in-flight native call short.
    startReleaseFallback();
    await sync();
  }

  function dispose(): void {
    disposed = true;
    nativeCallPending = false;
    request++;
    finishTransition();
    unsubscribe?.();
    unsubscribe = undefined;
  }

  try {
    unsubscribe = subscribe(() => {
      if (!disposed) {
        void sync();
      }
    });
  } catch {
    // Keep the controller usable for query-only state when subscription fails.
  }
  void sync();

  return {
    get active() {
      return active;
    },
    get pending() {
      return pending;
    },
    toggle,
    sync,
    dispose,
  };
}
