import { onDestroy } from "svelte";
import { SvelteSet } from "svelte/reactivity";
import {
  createMenuHoverDismiss,
  createMenuHoverOpen,
  isPointWithinHoverPath,
  isWindowPointerExit,
  type MenuHoverPointerEvent,
} from "./menu-hover";

/** Configuration for a top-bar menu's shared hover behavior. */
export interface MenuHoverSessionOptions {
  /** Reports whether hover interaction is currently unavailable (busy or modal). */
  isBlocked: () => boolean;
}

/** Minimal peer shape used to target another top-bar menu trigger. */
export interface MenuHoverPeerLike {
  readonly triggerEl: {
    getBoundingClientRect(): { left: number; top: number; right: number; bottom: number };
  } | null;
}

interface MenuHoverPeer extends MenuHoverPeerLike {
  readonly openFromHandoff: () => boolean;
}

const hoverPeers = new SvelteSet<MenuHoverPeer>();

/** Finds another registered trigger under the point, skipping the source menu. */
export function findHoverPeerAtPoint<T extends MenuHoverPeerLike>(
  point: { x: number; y: number },
  peers: Iterable<T>,
  source: T | null = null,
): T | null {
  for (const peer of peers) {
    if (peer === source) continue;
    const trigger = peer.triggerEl;
    if (trigger && isPointWithinHoverPath(point, trigger.getBoundingClientRect(), null)) {
      return peer;
    }
  }
  return null;
}

/** Bindable state and handlers shared by the Project and Settings menus. */
export interface MenuHoverSession {
  open: boolean;
  triggerEl: HTMLElement | null;
  contentEl: HTMLElement | null;
  handleOpenChange: (next: boolean) => void;
  handleOpenAutoFocus: (event: Event) => void;
  handleCloseAutoFocus: (event: Event) => void;
  handlePointerEnter: (event: MenuHoverPointerEvent) => void;
  handlePointerMove: (event: MenuHoverPointerEvent) => void;
  handlePointerLeave: () => void;
  handlePointerDown: () => void;
  handleKeyDown: () => void;
  cancelDismiss: () => void;
  takeExplicitOwnership: () => void;
}

/**
 * Coordinates hover opening, pointer-departure closing, focus suppression, and
 * explicit keyboard/pointer ownership for one top-bar dropdown.
 */
export function createMenuHoverSession(options: MenuHoverSessionOptions): MenuHoverSession {
  let open = $state(false);
  let triggerEl = $state<HTMLElement | null>(null);
  let contentEl = $state<HTMLElement | null>(null);
  let hoverOpened = $state(false);
  let suppressHoverOpenFocus = false;
  let suppressHoverCloseFocus = false;

  const hoverOpen = createMenuHoverOpen({
    isOpen: () => open,
    open: () => {
      hoverOpened = true;
      suppressHoverOpenFocus = !document.hasFocus();
      suppressHoverCloseFocus = false;
      open = true;
    },
  });

  const hoverDismiss = createMenuHoverDismiss({
    isActive: () => open && hoverOpened,
    isInside: (point) =>
      isPointWithinHoverPath(
        point,
        triggerEl?.getBoundingClientRect() ?? null,
        contentEl?.getBoundingClientRect() ?? null,
      ),
    close: () => {
      hoverOpened = false;
      // Auto pointer closes should never move focus, even in an active window.
      suppressHoverCloseFocus = true;
      open = false;
    },
  });

  const peer: MenuHoverPeer = {
    get triggerEl() {
      return triggerEl;
    },
    openFromHandoff: hoverOpen.handleHoverHandoff,
  };

  function handleOpenChange(next: boolean): void {
    // Any Bits UI activation supersedes pending hover work.
    hoverOpen.cancel();
    if (next) {
      suppressHoverOpenFocus = false;
      suppressHoverCloseFocus = false;
      return;
    }
    hoverOpened = false;
    hoverDismiss.cancel();
  }

  function handleOpenAutoFocus(event: Event): void {
    // Hover must work while inactive without pulling focus into the menu.
    if (hoverOpened && suppressHoverOpenFocus) event.preventDefault();
  }

  function handleCloseAutoFocus(event: Event): void {
    if (!suppressHoverCloseFocus) return;
    suppressHoverCloseFocus = false;
    event.preventDefault();
  }

  function takeExplicitOwnership(): void {
    if (!hoverOpened) return;
    hoverOpened = false;
    hoverDismiss.cancel();
  }

  function closeForHandoff(): void {
    if (!open) return;
    hoverDismiss.cancel();
    hoverOpened = false;
    // Switching menus must not bounce focus back through the old trigger.
    suppressHoverCloseFocus = true;
    open = false;
  }

  function handleWindowPointerMove(event: PointerEvent): void {
    const point = { x: event.clientX, y: event.clientY };
    if (event.pointerType === "mouse" && event.buttons === 0) {
      const target = findHoverPeerAtPoint(point, hoverPeers, peer);
      if (target) {
        // Bits UI's body pointer lock hides the other trigger from hit testing.
        // A real mouse move onto a sibling trigger switches open menus at once,
        // regardless of whether this menu was opened by hover, click, or keys.
        if (target.openFromHandoff()) {
          closeForHandoff();
          return;
        }
      }
    }
    // Pinned (click/keyboard) menus ignore generic departure here; only the
    // immediate sibling handoff above closes them.
    hoverDismiss.handlePointerMove(point);
  }

  function handleWindowPointerOut(event: PointerEvent): void {
    if (!isWindowPointerExit(event, { width: window.innerWidth, height: window.innerHeight })) {
      return;
    }
    hoverDismiss.handlePointerExit();
  }

  function handleWindowBlur(): void {
    hoverOpen.cancel();
  }

  $effect(() => {
    hoverPeers.add(peer);
    return () => {
      hoverPeers.delete(peer);
    };
  });

  $effect(() => {
    hoverOpen.setBlocked(options.isBlocked());
  });

  $effect(() => {
    window.addEventListener("blur", handleWindowBlur);
    return () => {
      window.removeEventListener("blur", handleWindowBlur);
    };
  });

  $effect(() => {
    if (!open) return;
    window.addEventListener("pointermove", handleWindowPointerMove, true);
    window.addEventListener("pointerout", handleWindowPointerOut, true);
    return () => {
      window.removeEventListener("pointermove", handleWindowPointerMove, true);
      window.removeEventListener("pointerout", handleWindowPointerOut, true);
      hoverDismiss.cancel();
    };
  });

  onDestroy(() => {
    hoverOpen.destroy();
    hoverDismiss.destroy();
  });

  return {
    get open() {
      return open;
    },
    set open(nextOpen) {
      open = nextOpen;
    },
    get triggerEl() {
      return triggerEl;
    },
    set triggerEl(nextTrigger) {
      triggerEl = nextTrigger;
    },
    get contentEl() {
      return contentEl;
    },
    set contentEl(nextContent) {
      contentEl = nextContent;
    },
    handleOpenChange,
    handleOpenAutoFocus,
    handleCloseAutoFocus,
    handlePointerEnter: hoverOpen.handlePointerEnter,
    handlePointerMove: hoverOpen.handlePointerMove,
    handlePointerLeave: hoverOpen.handlePointerLeave,
    handlePointerDown: hoverOpen.handlePointerDown,
    handleKeyDown: hoverOpen.handleKeyDown,
    cancelDismiss: hoverDismiss.cancel,
    takeExplicitOwnership,
  };
}
