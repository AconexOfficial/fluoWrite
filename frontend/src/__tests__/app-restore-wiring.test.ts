import { describe, expect, it, vi } from "vitest";
import type * as Svelte from "svelte";
import { render } from "svelte/server";
import type { Manifest } from "../../bindings/fluowrite/backend/internal/project/models";
import { ACTIVE_PROJECT_STORAGE_KEY } from "$lib/project/session";
import App from "../App.svelte";

const mocks = vi.hoisted(() => ({
  mounted: [] as (() => unknown)[],
  closeHandlers: [] as (() => void)[],
  openProject: vi.fn<(folder: string) => Promise<Manifest>>(),
  readChapter: vi.fn<(path: string) => Promise<string>>(),
  confirmClose: vi.fn<() => Promise<void>>(),
  closeWindow: vi.fn<() => Promise<void>>(),
}));

// Svelte SSR skips lifecycle callbacks. Capture onMount so this test can drive
// App's real startup callback without adding a DOM test dependency.
vi.mock("svelte", async (importOriginal) => {
  const actual = await importOriginal<typeof Svelte>();
  return {
    ...actual,
    onMount: (fn: () => unknown): void => {
      mocks.mounted.push(fn);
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

describe("App restore wiring", () => {
  it("plays a close request exactly once after a pending restore settles", async () => {
    const storage = new Map<string, string>();
    vi.stubGlobal("window", {
      localStorage: {
        getItem: (key: string) => storage.get(key) ?? null,
        setItem: (key: string, value: string) => storage.set(key, value),
        removeItem: (key: string) => storage.delete(key),
      },
    });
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
});
