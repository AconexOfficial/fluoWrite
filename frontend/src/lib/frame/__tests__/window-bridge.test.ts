import { beforeEach, describe, expect, it, vi } from "vitest";

const mocks = vi.hoisted(() => ({
  handlers: new Map<string, Set<() => void>>(),
  isWindows: true,
  on: vi.fn((name: string, handler: () => void) => {
    let handlers = mocks.handlers.get(name);
    if (!handlers) {
      handlers = new Set();
      mocks.handlers.set(name, handlers);
    }
    handlers.add(handler);
    return () => {
      handlers.delete(handler);
    };
  }),
}));

vi.mock("@wailsio/runtime", () => ({
  Events: {
    On: mocks.on,
    Types: {
      Common: {
        WindowMaximise: "common:maximise",
        WindowUnMaximise: "common:unmaximise",
        WindowRestore: "common:restore",
        WindowDidResize: "common:resize",
        WindowFullscreen: "common:fullscreen",
        WindowUnFullscreen: "common:unfullscreen",
      },
      Windows: {
        WindowFullscreen: "windows:fullscreen",
        WindowUnFullscreen: "windows:unfullscreen",
      },
      Mac: {
        WindowDidEnterFullScreen: "mac:enter-fullscreen",
        WindowDidExitFullScreen: "mac:exit-fullscreen",
      },
    },
  },
  System: {
    IsWindows: () => mocks.isWindows,
    IsMac: () => false,
    IsDebug: () => false,
  },
  Window: {},
}));

import { subscribeWindowFullscreen, subscribeWindowMaximised } from "../window-bridge";

function emit(eventName: string): void {
  for (const handler of mocks.handlers.get(eventName) ?? []) {
    handler();
  }
}

async function flush(): Promise<void> {
  for (let index = 0; index < 5; index++) {
    await Promise.resolve();
  }
}

beforeEach(() => {
  mocks.handlers.clear();
  mocks.on.mockClear();
  mocks.isWindows = true;
  vi.unstubAllGlobals();
});

describe("subscribeWindowFullscreen", () => {
  it("listens to common and platform-specific transitions until cleanup", () => {
    const onChange = vi.fn();
    const cleanup = subscribeWindowFullscreen(onChange);

    emit("windows:fullscreen");
    emit("common:unfullscreen");
    emit("mac:enter-fullscreen");
    expect(onChange).toHaveBeenCalledTimes(3);

    cleanup();
    emit("common:fullscreen");
    expect(onChange).toHaveBeenCalledTimes(3);
  });
});

describe("subscribeWindowMaximised", () => {
  it("keeps Windows edge resizing disabled during fullscreen and resumes after exit", async () => {
    const setResizable = vi.fn();
    vi.stubGlobal("window", { _wails: { setResizable } });
    const isMaximised = vi.fn<() => Promise<boolean>>().mockResolvedValue(false);
    const isFullscreen = vi.fn<() => Promise<boolean | null>>().mockResolvedValue(true);
    const cleanup = subscribeWindowMaximised(vi.fn(), { isMaximised, isFullscreen });

    await flush();
    expect(setResizable).toHaveBeenLastCalledWith(false);

    isFullscreen.mockResolvedValue(false);
    emit("common:unfullscreen");
    await flush();
    expect(setResizable).toHaveBeenLastCalledWith(true);

    isFullscreen.mockResolvedValue(true);
    emit("common:fullscreen");
    await flush();
    expect(setResizable).toHaveBeenLastCalledWith(false);

    // Restoring a previously maximized window must keep native drag-to-restore.
    isFullscreen.mockResolvedValue(false);
    isMaximised.mockResolvedValue(true);
    emit("common:unfullscreen");
    await flush();
    expect(setResizable).toHaveBeenLastCalledWith(false);

    cleanup();
    expect(setResizable).toHaveBeenLastCalledWith(false);
  });

  it("does not change edge resizing when the fullscreen query is unavailable", async () => {
    const setResizable = vi.fn();
    vi.stubGlobal("window", { _wails: { setResizable } });
    const isMaximised = vi.fn<() => Promise<boolean>>().mockResolvedValue(false);
    const isFullscreen = vi.fn<() => Promise<boolean | null>>().mockResolvedValue(null);
    const cleanup = subscribeWindowMaximised(vi.fn(), { isMaximised, isFullscreen });

    await flush();
    expect(setResizable).not.toHaveBeenCalled();
    cleanup();
  });
});
