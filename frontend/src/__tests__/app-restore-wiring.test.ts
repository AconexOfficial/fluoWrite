import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type * as Svelte from "svelte";
import { render } from "svelte/server";
import type { Manifest } from "../../bindings/fluowrite/backend/internal/project/models";
import { ACTIVE_PROJECT_STORAGE_KEY } from "$lib/project/session";
import App from "../App.svelte";

const mocks = vi.hoisted(() => ({
  mounted: [] as (() => unknown)[],
  destroyed: [] as (() => unknown)[],
  closeHandlers: [] as (() => void)[],
  keydownHandlers: [] as EventListener[],
  openProject: vi.fn<(folder: string) => Promise<Manifest>>(),
  readChapter: vi.fn<(path: string) => Promise<string>>(),
  confirmClose: vi.fn<() => Promise<void>>(),
  closeWindow: vi.fn<() => Promise<void>>(),
  toggleFullscreen: vi.fn<() => Promise<void>>(() => Promise.resolve()),
  isFullscreen: vi.fn<() => Promise<boolean | null>>(() => Promise.resolve(false)),
}));

// Svelte SSR skips lifecycle callbacks. Capture onMount so this test can drive
// App's real startup callback without adding a DOM test dependency. Stop SSR
// from running onDestroy so the fullscreen controller remains live for the
// simulated keydown tests.
vi.mock("svelte", async (importOriginal) => {
  const actual = await importOriginal<typeof Svelte>();
  return {
    ...actual,
    onMount: (fn: () => unknown): void => {
      mocks.mounted.push(fn);
    },
    onDestroy: (fn: () => unknown): void => {
      mocks.destroyed.push(fn);
    },
  };
});

vi.mock("@wailsio/runtime", () => ({
  Events: {
    On: (name: string, handler: () => void) => {
      if (name === "project:close-requested") {
        mocks.closeHandlers.push(handler);
      }
      return vi.fn();
    },
    Types: {
      Common: {
        WindowMaximise: "window:maximise",
        WindowUnMaximise: "window:unmaximise",
        WindowRestore: "window:restore",
        WindowDidResize: "window:did-resize",
        WindowFullscreen: "window:fullscreen",
        WindowUnFullscreen: "window:unfullscreen",
      },
      Windows: {
        WindowFullscreen: "windows:fullscreen",
        WindowUnFullscreen: "windows:unfullscreen",
      },
      Mac: {
        WindowDidEnterFullScreen: "mac:did-enter-fullscreen",
        WindowDidExitFullScreen: "mac:did-exit-fullscreen",
      },
    },
  },
  System: {
    IsDebug: () => false,
    IsMac: () => false,
    IsWindows: () => false,
  },
  Window: {
    Close: mocks.closeWindow,
    Minimise: vi.fn(() => Promise.resolve()),
    ToggleMaximise: vi.fn(() => Promise.resolve()),
    IsMaximised: vi.fn(() => Promise.resolve(false)),
    ToggleFullscreen: mocks.toggleFullscreen,
    IsFullscreen: mocks.isFullscreen,
    SetBackgroundColour: vi.fn(() => Promise.resolve()),
  },
}));

vi.mock("../../bindings/fluowrite/backend/services/projectservice", () => ({
  AddManuscriptBlock: vi.fn(),
  CloseProject: vi.fn(),
  ConfirmClose: mocks.confirmClose,
  CopyManuscriptBlocks: vi.fn(),
  DeleteManuscriptBlocks: vi.fn(),
  GetProjectNameSnapshot: vi.fn(),
  GroupManuscriptBlocks: vi.fn(),
  ListProjects: vi.fn(),
  MoveManuscriptBlocks: vi.fn(),
  NewProject: vi.fn(),
  OpenProject: mocks.openProject,
  PasteManuscriptBlocks: vi.fn(),
  ReadChapter: mocks.readChapter,
  RenameManuscriptBlock: vi.fn(),
  SaveProject: vi.fn(),
}));

function stubWindow(storage: Map<string, string>): void {
  vi.stubGlobal("window", {
    localStorage: {
      getItem: (key: string) => storage.get(key) ?? null,
      setItem: (key: string, value: string) => storage.set(key, value),
      removeItem: (key: string) => storage.delete(key),
    },
    addEventListener: (type: string, handler: EventListenerOrEventListenerObject) => {
      if (type !== "keydown") return;
      mocks.keydownHandlers.push(
        typeof handler === "function"
          ? handler
          : (event) => {
              handler.handleEvent(event);
            },
      );
    },
    removeEventListener: (type: string, handler: EventListenerOrEventListenerObject) => {
      if (type !== "keydown") return;
      const listener =
        typeof handler === "function"
          ? handler
          : (event: Event) => {
              handler.handleEvent(event);
            };
      const index = mocks.keydownHandlers.indexOf(listener);
      if (index >= 0) mocks.keydownHandlers.splice(index, 1);
    },
  });
}

function pressF11(): { preventDefault: ReturnType<typeof vi.fn> } {
  const preventDefault = vi.fn();
  const event = {
    key: "F11",
    ctrlKey: false,
    metaKey: false,
    altKey: false,
    shiftKey: false,
    repeat: false,
    isComposing: false,
    defaultPrevented: false,
    preventDefault,
  } as unknown as KeyboardEvent;
  for (const handler of mocks.keydownHandlers) {
    handler(event);
  }
  return { preventDefault };
}

async function flush(): Promise<void> {
  for (let index = 0; index < 10; index++) {
    await Promise.resolve();
  }
}

beforeEach(() => {
  mocks.mounted.length = 0;
  mocks.destroyed.length = 0;
  mocks.closeHandlers.length = 0;
  mocks.keydownHandlers.length = 0;
  mocks.openProject.mockReset();
  mocks.readChapter.mockReset();
  mocks.confirmClose.mockReset();
  mocks.closeWindow.mockReset();
  mocks.toggleFullscreen.mockReset().mockResolvedValue(undefined);
  mocks.isFullscreen.mockReset().mockResolvedValue(false);
});

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("App restore wiring", () => {
  it("plays a close request exactly once after a pending restore settles", async () => {
    const storage = new Map<string, string>();
    stubWindow(storage);
    storage.set(ACTIVE_PROJECT_STORAGE_KEY, "Lantern Test");

    let resolveOpen: ((opened: Manifest) => void) | undefined;
    mocks.openProject.mockImplementation(
      () =>
        new Promise<Manifest>((resolve) => {
          resolveOpen = resolve;
        }),
    );
    const storedAtConfirm: (string | null | undefined)[] = [];
    mocks.confirmClose.mockImplementation(() => {
      storedAtConfirm.push(storage.get(ACTIVE_PROJECT_STORAGE_KEY));
      return Promise.resolve();
    });

    expect(render(App).body).toContain("fluoWrite");

    expect(mocks.mounted.length).toBeGreaterThanOrEqual(2);
    // App registers the close listener and starts the restore in its second onMount.
    mocks.mounted[1]?.();
    await vi.waitFor(() => {
      expect(mocks.openProject).toHaveBeenCalledWith("Lantern Test");
    });
    expect(mocks.closeHandlers).toHaveLength(1);

    // Two native close requests while the restore is pending must defer without approval.
    mocks.closeHandlers[0]?.();
    mocks.closeHandlers[0]?.();
    expect(mocks.confirmClose).not.toHaveBeenCalled();
    expect(mocks.closeWindow).not.toHaveBeenCalled();

    resolveOpen?.({
      version: 2,
      lastSaved: "2026-11-30T00:00:00Z",
      title: "Lantern Test",
      manuscript: [],
    });

    await vi.waitFor(() => {
      expect(mocks.closeWindow).toHaveBeenCalledTimes(1);
    });
    expect(mocks.confirmClose).toHaveBeenCalledTimes(1);
    expect(mocks.openProject).toHaveBeenCalledTimes(1);
    expect(storedAtConfirm).toEqual(["Lantern Test"]);
    expect(storage.get(ACTIVE_PROJECT_STORAGE_KEY)).toBe("Lantern Test");
  });

  it("gates F11 entry on an active project workspace", async () => {
    const storage = new Map<string, string>();
    stubWindow(storage);
    storage.set(ACTIVE_PROJECT_STORAGE_KEY, "Lantern Test");

    let resolveOpen: ((opened: Manifest) => void) | undefined;
    mocks.openProject.mockImplementation(
      () =>
        new Promise<Manifest>((resolve) => {
          resolveOpen = resolve;
        }),
    );
    mocks.readChapter.mockResolvedValue("# Text");

    expect(render(App).body).toContain("fluoWrite");
    mocks.mounted[1]?.();
    expect(mocks.keydownHandlers).toHaveLength(1);
    await vi.waitFor(() => {
      expect(mocks.openProject).toHaveBeenCalledWith("Lantern Test");
    });

    const blocked = pressF11();
    expect(blocked.preventDefault).toHaveBeenCalledOnce();
    expect(mocks.toggleFullscreen).not.toHaveBeenCalled();

    resolveOpen?.({
      version: 2,
      lastSaved: "2026-11-30T00:00:00Z",
      title: "Lantern Test",
      manuscript: [{ id: "one", type: "markdown", path: "text/one.md", export: true }],
    });
    await vi.waitFor(() => {
      expect(mocks.readChapter).toHaveBeenCalledWith("text/one.md");
    });
    await flush();

    mocks.isFullscreen.mockResolvedValue(true);
    const accepted = pressF11();
    expect(accepted.preventDefault).toHaveBeenCalledOnce();
    await vi.waitFor(() => {
      expect(mocks.toggleFullscreen).toHaveBeenCalledTimes(1);
    });
    await flush();
  });

  it("still allows deliberate fullscreen exit without an open project", async () => {
    const storage = new Map<string, string>();
    stubWindow(storage);
    mocks.isFullscreen.mockResolvedValue(true);

    expect(render(App).body).toContain("fluoWrite");
    mocks.mounted[1]?.();
    expect(mocks.keydownHandlers).toHaveLength(1);
    await flush();

    const exit = pressF11();
    mocks.isFullscreen.mockResolvedValue(false);
    expect(exit.preventDefault).toHaveBeenCalledOnce();
    await vi.waitFor(() => {
      expect(mocks.toggleFullscreen).toHaveBeenCalledTimes(1);
    });
    await flush();
  });
});
