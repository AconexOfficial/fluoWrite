import { describe, expect, it, vi } from "vitest";
import {
  createFullscreenController,
  handleFullscreenKeydown,
  isFullscreenShortcut,
  type FullscreenKeyEvent,
} from "../fullscreen.svelte";
import type { WindowControlsBridge } from "../types";

function createKeyEvent(overrides: Partial<FullscreenKeyEvent> = {}): FullscreenKeyEvent {
  return {
    key: "F11",
    ctrlKey: false,
    metaKey: false,
    altKey: false,
    shiftKey: false,
    repeat: false,
    isComposing: false,
    defaultPrevented: false,
    preventDefault: vi.fn(),
    ...overrides,
  };
}

function createBridge(
  overrides: Partial<Pick<WindowControlsBridge, "toggleFullscreen" | "isFullscreen">> = {},
): Pick<WindowControlsBridge, "toggleFullscreen" | "isFullscreen"> {
  return {
    toggleFullscreen: vi.fn(() => Promise.resolve()),
    isFullscreen: vi.fn(() => Promise.resolve(false)),
    ...overrides,
  };
}

function createSubscription(): {
  subscribe: (onChange: () => void) => () => void;
  notify: () => void;
  unsubscribe: ReturnType<typeof vi.fn>;
} {
  let notify: (() => void) | undefined;
  const unsubscribe = vi.fn();
  return {
    subscribe: (onChange) => {
      notify = onChange;
      return unsubscribe;
    },
    notify: () => {
      notify?.();
    },
    unsubscribe,
  };
}

function deferred<T>(): { promise: Promise<T>; resolve: (value: T) => void } {
  let resolve!: (value: T) => void;
  const promise = new Promise<T>((resolvePromise) => {
    resolve = resolvePromise;
  });
  return { promise, resolve };
}

async function flush(): Promise<void> {
  for (let index = 0; index < 5; index++) {
    await Promise.resolve();
  }
}

describe("isFullscreenShortcut", () => {
  it("accepts an unmodified F11 press", () => {
    expect(isFullscreenShortcut(createKeyEvent())).toBe(true);
  });

  it.each([
    ["ctrl", { ctrlKey: true }],
    ["meta", { metaKey: true }],
    ["alt", { altKey: true }],
    ["shift", { shiftKey: true }],
  ] as const)("rejects a modified F11 press with %s", (_name, overrides) => {
    expect(isFullscreenShortcut(createKeyEvent(overrides))).toBe(false);
  });

  it("rejects other keys, composing events, and already-handled presses", () => {
    expect(isFullscreenShortcut(createKeyEvent({ key: "F10" }))).toBe(false);
    expect(isFullscreenShortcut(createKeyEvent({ isComposing: true }))).toBe(false);
    expect(isFullscreenShortcut(createKeyEvent({ defaultPrevented: true }))).toBe(false);
  });
});

describe("handleFullscreenKeydown", () => {
  it("prevents the webview default and toggles once for an eligible press", () => {
    const toggle = vi.fn(() => Promise.resolve());
    const event = createKeyEvent();

    expect(handleFullscreenKeydown(event, { active: false, toggle })).toBe(true);
    expect(event.preventDefault).toHaveBeenCalledOnce();
    expect(toggle).toHaveBeenCalledOnce();
  });

  it("consumes repeats without toggling", () => {
    const toggle = vi.fn(() => Promise.resolve());
    const event = createKeyEvent({ repeat: true });

    expect(handleFullscreenKeydown(event, { active: false, toggle })).toBe(true);
    expect(event.preventDefault).toHaveBeenCalledOnce();
    expect(toggle).not.toHaveBeenCalled();
  });

  it("consumes F11 behind a modal without toggling, including deliberate exit", () => {
    const toggle = vi.fn(() => Promise.resolve());
    const entry = createKeyEvent();
    const exit = createKeyEvent();

    expect(handleFullscreenKeydown(entry, { active: false, toggle }, { modalOpen: true })).toBe(
      true,
    );
    expect(handleFullscreenKeydown(exit, { active: true, toggle }, { modalOpen: true })).toBe(true);
    expect(entry.preventDefault).toHaveBeenCalledOnce();
    expect(exit.preventDefault).toHaveBeenCalledOnce();
    expect(toggle).not.toHaveBeenCalled();
  });

  it("leaves modified and prevented keys to their owners", () => {
    const toggle = vi.fn(() => Promise.resolve());
    const modified = createKeyEvent({ ctrlKey: true });
    const prevented = createKeyEvent({ defaultPrevented: true });

    expect(handleFullscreenKeydown(modified, { active: false, toggle })).toBe(false);
    expect(handleFullscreenKeydown(prevented, { active: false, toggle })).toBe(false);
    expect(modified.preventDefault).not.toHaveBeenCalled();
    expect(prevented.preventDefault).not.toHaveBeenCalled();
    expect(toggle).not.toHaveBeenCalled();
  });

  it("gates entry without a workspace but always permits deliberate exit", () => {
    const toggle = vi.fn(() => Promise.resolve());
    const entry = createKeyEvent();
    const exit = createKeyEvent();

    expect(handleFullscreenKeydown(entry, { active: false, toggle }, { canEnter: false })).toBe(
      true,
    );
    expect(entry.preventDefault).toHaveBeenCalledOnce();
    expect(toggle).not.toHaveBeenCalled();

    expect(handleFullscreenKeydown(exit, { active: true, toggle }, { canEnter: false })).toBe(true);
    expect(exit.preventDefault).toHaveBeenCalledOnce();
    expect(toggle).toHaveBeenCalledOnce();
  });

  it("ignores a second distinct press while the native transition is in flight", async () => {
    const toggleDeferred = deferred<undefined>();
    const bridge = createBridge({
      toggleFullscreen: vi.fn(() => toggleDeferred.promise),
    });
    const subscription = createSubscription();
    const controller = createFullscreenController(bridge, subscription.subscribe);
    await flush();

    const first = createKeyEvent();
    const second = createKeyEvent();
    handleFullscreenKeydown(first, controller);
    handleFullscreenKeydown(second, controller);

    expect(bridge.toggleFullscreen).toHaveBeenCalledOnce();
    expect(first.preventDefault).toHaveBeenCalledOnce();
    expect(second.preventDefault).toHaveBeenCalledOnce();

    toggleDeferred.resolve(undefined);
    await flush();
    controller.dispose();
  });
});

describe("createFullscreenController", () => {
  it("starts from the native query and retains state across failed or null queries", async () => {
    const isFullscreen = vi
      .fn<() => Promise<boolean | null>>()
      .mockResolvedValueOnce(false)
      .mockResolvedValue(true);
    const bridge = createBridge({ isFullscreen });
    const subscription = createSubscription();
    const controller = createFullscreenController(bridge, subscription.subscribe);

    await flush();
    expect(controller.active).toBe(false);

    subscription.notify();
    await flush();
    expect(controller.active).toBe(true);

    isFullscreen.mockResolvedValue(null);
    subscription.notify();
    await flush();
    expect(controller.active).toBe(true);

    isFullscreen.mockRejectedValue(new Error("unavailable"));
    subscription.notify();
    await flush();
    expect(controller.active).toBe(true);

    controller.dispose();
  });

  it("ignores a stale query response that resolves after a newer request", async () => {
    const first = deferred<boolean | null>();
    const second = deferred<boolean | null>();
    const isFullscreen = vi
      .fn<() => Promise<boolean | null>>()
      .mockReturnValueOnce(first.promise)
      .mockReturnValueOnce(second.promise);
    const bridge = createBridge({ isFullscreen });
    const subscription = createSubscription();
    const controller = createFullscreenController(bridge, subscription.subscribe);

    const newer = controller.sync();
    second.resolve(true);
    await newer;
    expect(controller.active).toBe(true);

    first.resolve(false);
    await flush();
    expect(controller.active).toBe(true);

    controller.dispose();
  });

  it("ignores a second toggle until the native transition is confirmed", async () => {
    const toggleDeferred = deferred<undefined>();
    const isFullscreen = vi.fn<() => Promise<boolean | null>>().mockResolvedValue(false);
    const bridge = createBridge({
      toggleFullscreen: vi.fn(() => toggleDeferred.promise),
      isFullscreen,
    });
    const subscription = createSubscription();
    const controller = createFullscreenController(bridge, subscription.subscribe);
    await flush();

    const first = controller.toggle();
    const second = controller.toggle();
    await second;
    expect(controller.pending).toBe(true);
    expect(bridge.toggleFullscreen).toHaveBeenCalledOnce();

    toggleDeferred.resolve(undefined);
    await first;
    // An animated platform transition can resolve the toggle before the state
    // query reflects it; the guard stays closed until the native event.
    expect(controller.pending).toBe(true);

    isFullscreen.mockResolvedValue(true);
    subscription.notify();
    await flush();
    expect(controller.pending).toBe(false);
    expect(controller.active).toBe(true);
    controller.dispose();
  });

  it("holds the native call lock beyond the fallback window and ignores old-state events", async () => {
    vi.useFakeTimers();
    try {
      const toggleDeferred = deferred<undefined>();
      const isFullscreen = vi.fn<() => Promise<boolean | null>>().mockResolvedValue(false);
      const bridge = createBridge({
        toggleFullscreen: vi.fn(() => toggleDeferred.promise),
        isFullscreen,
      });
      const subscription = createSubscription();
      const controller = createFullscreenController(bridge, subscription.subscribe);
      await flush();

      const transition = controller.toggle();
      await flush();
      vi.advanceTimersByTime(10_000);
      await flush();
      expect(controller.pending).toBe(true);

      // A native event that still reports the old state must not unlock the
      // guard, and neither may a second press during the pending call.
      subscription.notify();
      await flush();
      expect(controller.pending).toBe(true);
      await controller.toggle();
      expect(bridge.toggleFullscreen).toHaveBeenCalledOnce();

      isFullscreen.mockResolvedValue(true);
      toggleDeferred.resolve(undefined);
      await transition;
      expect(controller.pending).toBe(false);
      expect(controller.active).toBe(true);
      controller.dispose();
    } finally {
      vi.useRealTimers();
    }
  });

  it("holds the guard until the native call settles even after target confirmation", async () => {
    const toggleDeferred = deferred<undefined>();
    const isFullscreen = vi.fn<() => Promise<boolean | null>>().mockResolvedValue(false);
    const bridge = createBridge({
      toggleFullscreen: vi.fn(() => toggleDeferred.promise),
      isFullscreen,
    });
    const subscription = createSubscription();
    const controller = createFullscreenController(bridge, subscription.subscribe);
    await flush();

    const transition = controller.toggle();
    await flush();
    isFullscreen.mockResolvedValue(true);
    subscription.notify();
    await flush();
    expect(controller.pending).toBe(true);
    expect(controller.active).toBe(true);

    toggleDeferred.resolve(undefined);
    await transition;
    expect(controller.pending).toBe(false);
    controller.dispose();
  });

  it("starts the bounded fallback only after the native call settles", async () => {
    vi.useFakeTimers();
    try {
      const toggleDeferred = deferred<undefined>();
      const bridge = createBridge({
        toggleFullscreen: vi.fn(() => toggleDeferred.promise),
      });
      const subscription = createSubscription();
      const controller = createFullscreenController(bridge, subscription.subscribe);
      await flush();

      const transition = controller.toggle();
      vi.advanceTimersByTime(5000);
      await flush();
      expect(controller.pending).toBe(true);

      toggleDeferred.resolve(undefined);
      await transition;
      expect(controller.pending).toBe(true);

      vi.advanceTimersByTime(1999);
      await flush();
      expect(controller.pending).toBe(true);

      vi.advanceTimersByTime(1);
      await flush();
      expect(controller.pending).toBe(false);
      controller.dispose();
    } finally {
      vi.useRealTimers();
    }
  });

  it("re-syncs on native events and stops updating after cleanup", async () => {
    const isFullscreen = vi
      .fn<() => Promise<boolean | null>>()
      .mockResolvedValueOnce(false)
      .mockResolvedValueOnce(true)
      .mockResolvedValueOnce(false);
    const bridge = createBridge({ isFullscreen });
    const subscription = createSubscription();
    const controller = createFullscreenController(bridge, subscription.subscribe);
    await flush();

    subscription.notify();
    await flush();
    expect(controller.active).toBe(true);

    controller.dispose();
    expect(subscription.unsubscribe).toHaveBeenCalledOnce();

    subscription.notify();
    await flush();
    expect(controller.active).toBe(true);
    expect(isFullscreen).toHaveBeenCalledTimes(2);
  });
});
