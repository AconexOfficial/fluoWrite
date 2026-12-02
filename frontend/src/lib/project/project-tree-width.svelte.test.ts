import { describe, expect, it } from "vitest";
import { FRAME_DEFAULTS, type StorageLike } from "../frame/types";
import {
  PROJECT_TREE_WIDTH_DEFAULTS,
  PROJECT_TREE_WIDTH_STORAGE_KEY,
  clampProjectTreeWidth,
  createProjectTreeWidth,
  projectTreeWidthForKey,
  type ProjectTreeWidthController,
} from "./project-tree-width.svelte";

function createMemoryStorage(
  initial: Record<string, string> = {},
): StorageLike & { data: Map<string, string> } {
  const data = new Map<string, string>(Object.entries(initial));
  return {
    data,
    getItem: (key) => data.get(key) ?? null,
    setItem: (key, value) => {
      data.set(key, value);
    },
  };
}

function readStoredWidths(storage: StorageLike & { data: Map<string, string> }): unknown {
  const raw = storage.data.get(PROJECT_TREE_WIDTH_STORAGE_KEY);
  return raw === undefined ? undefined : (JSON.parse(raw) as unknown);
}

function begin(treeWidth: ProjectTreeWidthController): number {
  const gesture = treeWidth.beginGesture();
  if (gesture === undefined) {
    throw new Error("expected an active project gesture");
  }
  return gesture;
}

function resize(treeWidth: ProjectTreeWidthController, widthPx: number): void {
  const gesture = begin(treeWidth);
  treeWidth.previewWidth(gesture, widthPx);
  treeWidth.commitWidth(gesture);
}

describe("project tree width preferences", () => {
  it("defaults to 372 CSS px within the shared sidebar bounds without writing storage", () => {
    const storage = createMemoryStorage();
    const treeWidth = createProjectTreeWidth({ storage });

    expect(treeWidth.width).toBe(372);
    expect(treeWidth.activeFolder).toBeUndefined();
    expect(treeWidth.resizing).toBe(false);
    expect(treeWidth.beginGesture()).toBeUndefined();
    expect(PROJECT_TREE_WIDTH_DEFAULTS).toEqual({
      defaultWidth: 372,
      minWidth: FRAME_DEFAULTS.minSidebarWidth,
      maxWidth: FRAME_DEFAULTS.maxSidebarWidth,
    });
    expect(PROJECT_TREE_WIDTH_DEFAULTS.minWidth).toBe(180);
    expect(PROJECT_TREE_WIDTH_DEFAULTS.maxWidth).toBe(420);
    expect(storage.data.has(PROJECT_TREE_WIDTH_STORAGE_KEY)).toBe(false);
  });

  it("clamps saved and previewed widths to the shared sidebar bounds", () => {
    const storage = createMemoryStorage({
      [PROJECT_TREE_WIDTH_STORAGE_KEY]: JSON.stringify({
        Wide: 999,
        Narrow: 1,
        Rounded: 300.6,
        Text: "310",
        Null: null,
      }),
    });
    const treeWidth = createProjectTreeWidth({ storage });

    treeWidth.setActiveFolder("Wide");
    expect(treeWidth.width).toBe(420);

    treeWidth.setActiveFolder("Narrow");
    expect(treeWidth.width).toBe(180);

    treeWidth.setActiveFolder("Rounded");
    expect(treeWidth.width).toBe(301);

    treeWidth.setActiveFolder("Text");
    expect(treeWidth.width).toBe(372);

    treeWidth.setActiveFolder("Null");
    expect(treeWidth.width).toBe(372);

    treeWidth.setActiveFolder("Missing");
    expect(treeWidth.width).toBe(372);

    treeWidth.setActiveFolder("Live");
    const gesture = begin(treeWidth);
    expect(treeWidth.resizing).toBe(true);
    treeWidth.previewWidth(gesture, 999);
    expect(treeWidth.width).toBe(420);
    treeWidth.previewWidth(gesture, 1);
    expect(treeWidth.width).toBe(180);
    treeWidth.previewWidth(gesture, 300.4);
    expect(treeWidth.width).toBe(300);
    treeWidth.previewWidth(gesture, Number.NaN);
    expect(treeWidth.width).toBe(372);
    treeWidth.cancelWidth(gesture);
    expect(treeWidth.width).toBe(372);
    expect(treeWidth.resizing).toBe(false);
    expect(clampProjectTreeWidth(Number.POSITIVE_INFINITY)).toBe(372);
  });

  it("handles corrupt, missing, and throwing storage without losing in-session widths", () => {
    const corrupt = createProjectTreeWidth({
      storage: createMemoryStorage({ [PROJECT_TREE_WIDTH_STORAGE_KEY]: "{not-json" }),
    });
    corrupt.setActiveFolder("Story");
    expect(corrupt.width).toBe(372);

    const notAnObject = createProjectTreeWidth({
      storage: createMemoryStorage({ [PROJECT_TREE_WIDTH_STORAGE_KEY]: "[]" }),
    });
    notAnObject.setActiveFolder("Story");
    expect(notAnObject.width).toBe(372);

    const noStorage = createProjectTreeWidth({ storage: null });
    noStorage.setActiveFolder("Story");
    resize(noStorage, 300);
    expect(noStorage.width).toBe(300);
    noStorage.setActiveFolder("Other");
    noStorage.setActiveFolder("Story");
    expect(noStorage.width).toBe(300);

    const denied: StorageLike = {
      getItem: () => {
        throw new Error("storage denied");
      },
      setItem: () => {
        throw new Error("storage denied");
      },
    };
    const deniedWidths = createProjectTreeWidth({ storage: denied });
    expect(() => {
      deniedWidths.setActiveFolder("First");
      resize(deniedWidths, 300);
      deniedWidths.setActiveFolder("Second");
      resize(deniedWidths, 420);
    }).not.toThrow();
    deniedWidths.setActiveFolder("First");
    expect(deniedWidths.width).toBe(300);
    deniedWidths.setActiveFolder("Second");
    expect(deniedWidths.width).toBe(420);
  });

  it("keeps independent widths for exact, case-sensitive library folder identities", () => {
    const storage = createMemoryStorage();
    const treeWidth = createProjectTreeWidth({ storage });

    treeWidth.setActiveFolder("Lantern");
    resize(treeWidth, 300);

    treeWidth.setActiveFolder("Lantern Two");
    resize(treeWidth, 410);

    treeWidth.setActiveFolder("Lantern");
    expect(treeWidth.width).toBe(300);

    treeWidth.setActiveFolder("lantern");
    expect(treeWidth.width).toBe(372);

    resize(treeWidth, 180);

    treeWidth.setActiveFolder("Lantern");
    expect(treeWidth.width).toBe(300);
    expect(readStoredWidths(storage)).toEqual({
      Lantern: 300,
      "Lantern Two": 410,
      lantern: 180,
    });
  });

  it("persists only completed gestures for the folder that owned them", () => {
    const storage = createMemoryStorage();
    const treeWidth = createProjectTreeWidth({ storage });

    treeWidth.setActiveFolder("Alpha");
    const alphaGesture = begin(treeWidth);
    treeWidth.previewWidth(alphaGesture, 300);
    expect(storage.data.has(PROJECT_TREE_WIDTH_STORAGE_KEY)).toBe(false);

    treeWidth.setActiveFolder("Beta");
    expect(treeWidth.resizing).toBe(false);
    treeWidth.previewWidth(alphaGesture, 410);
    treeWidth.commitWidth(alphaGesture);
    expect(storage.data.has(PROJECT_TREE_WIDTH_STORAGE_KEY)).toBe(false);
    expect(treeWidth.width).toBe(372);

    const betaGesture = begin(treeWidth);
    treeWidth.previewWidth(betaGesture, 410);
    treeWidth.commitWidth(betaGesture);
    expect(readStoredWidths(storage)).toEqual({ Beta: 410 });

    const cancelledGesture = begin(treeWidth);
    treeWidth.previewWidth(cancelledGesture, 200);
    treeWidth.cancelWidth(cancelledGesture);
    expect(treeWidth.width).toBe(410);
    expect(readStoredWidths(storage)).toEqual({ Beta: 410 });

    treeWidth.setActiveFolder("Alpha");
    expect(treeWidth.width).toBe(372);
  });

  it("fences a delayed move and commit after a project switch claims a new gesture", () => {
    const storage = createMemoryStorage();
    const treeWidth = createProjectTreeWidth({ storage });

    treeWidth.setActiveFolder("Alpha");
    resize(treeWidth, 300);
    const alphaGesture = begin(treeWidth);
    treeWidth.previewWidth(alphaGesture, 360);

    treeWidth.setActiveFolder("Beta");
    const betaGesture = begin(treeWidth);
    treeWidth.previewWidth(betaGesture, 390);

    // A delayed move/commit from Alpha must not touch Beta, even though Beta
    // now owns an active gesture of its own.
    treeWidth.previewWidth(alphaGesture, 420);
    treeWidth.commitWidth(alphaGesture);
    expect(treeWidth.width).toBe(390);
    expect(treeWidth.resizing).toBe(true);

    treeWidth.commitWidth(betaGesture);
    expect(readStoredWidths(storage)).toEqual({ Alpha: 300, Beta: 390 });

    treeWidth.cancelWidth(alphaGesture);
    expect(treeWidth.width).toBe(390);
  });

  it("does not cancel a gesture when the same folder is assigned again", () => {
    const storage = createMemoryStorage();
    const treeWidth = createProjectTreeWidth({ storage });

    treeWidth.setActiveFolder("Lantern");
    resize(treeWidth, 310);
    const gesture = begin(treeWidth);
    expect(treeWidth.beginGesture()).toBeUndefined();
    treeWidth.previewWidth(gesture, 350);

    treeWidth.setActiveFolder("Lantern");
    expect(treeWidth.width).toBe(350);
    expect(treeWidth.resizing).toBe(true);

    treeWidth.commitWidth(gesture);
    expect(readStoredWidths(storage)).toEqual({ Lantern: 350 });
  });

  it("forgets only the exact saved width for a newly created folder", () => {
    const storage = createMemoryStorage();
    const treeWidth = createProjectTreeWidth({ storage });

    treeWidth.setActiveFolder("Reused");
    resize(treeWidth, 278);
    treeWidth.setActiveFolder("Other");
    resize(treeWidth, 410);

    // A normal reopen still restores the saved width.
    treeWidth.setActiveFolder("Reused");
    expect(treeWidth.width).toBe(278);

    treeWidth.setActiveFolder("Other");
    treeWidth.forgetSavedWidth("Reused");
    treeWidth.setActiveFolder("Reused");
    expect(treeWidth.width).toBe(372);

    treeWidth.setActiveFolder("Other");
    expect(treeWidth.width).toBe(410);
    expect(readStoredWidths(storage)).toEqual({ Other: 410 });
  });

  it("resets the active folder width and invalidates its gesture when forgotten", () => {
    const storage = createMemoryStorage();
    const treeWidth = createProjectTreeWidth({ storage });

    treeWidth.setActiveFolder("Reused");
    resize(treeWidth, 300);
    const staleGesture = begin(treeWidth);
    treeWidth.previewWidth(staleGesture, 400);
    expect(treeWidth.resizing).toBe(true);

    treeWidth.forgetSavedWidth("Reused");
    expect(treeWidth.width).toBe(372);
    expect(treeWidth.resizing).toBe(false);
    expect(readStoredWidths(storage)).toEqual({});

    treeWidth.previewWidth(staleGesture, 420);
    treeWidth.commitWidth(staleGesture);
    expect(treeWidth.width).toBe(372);
    expect(readStoredWidths(storage)).toEqual({});
  });

  it("resets an active preview even when the folder has no saved entry", () => {
    const storage = createMemoryStorage();
    const treeWidth = createProjectTreeWidth({ storage });

    treeWidth.setActiveFolder("Blank");
    const gesture = begin(treeWidth);
    treeWidth.previewWidth(gesture, 300);
    expect(treeWidth.resizing).toBe(true);
    expect(storage.data.has(PROJECT_TREE_WIDTH_STORAGE_KEY)).toBe(false);

    treeWidth.forgetSavedWidth("Blank");
    expect(treeWidth.width).toBe(372);
    expect(treeWidth.resizing).toBe(false);
    expect(storage.data.has(PROJECT_TREE_WIDTH_STORAGE_KEY)).toBe(false);
  });

  it("resets in memory when the deletion write fails; relaunch may restore the stale entry", () => {
    const data = new Map<string, string>([
      [PROJECT_TREE_WIDTH_STORAGE_KEY, JSON.stringify({ Reused: 278 })],
    ]);
    const denied: StorageLike & { data: Map<string, string> } = {
      data,
      getItem: (key) => data.get(key) ?? null,
      setItem: () => {
        throw new Error("storage denied");
      },
    };
    const treeWidth = createProjectTreeWidth({ storage: denied });
    treeWidth.setActiveFolder("Reused");
    expect(treeWidth.width).toBe(278);

    expect(() => {
      treeWidth.forgetSavedWidth("Reused");
    }).not.toThrow();
    expect(treeWidth.width).toBe(372);
    expect(treeWidth.resizing).toBe(false);

    const relaunched = createProjectTreeWidth({ storage: denied });
    relaunched.setActiveFolder("Reused");
    expect(relaunched.width).toBe(278);
  });

  it("rehydrates each project's saved width in a new controller", () => {
    const storage = createMemoryStorage();
    const first = createProjectTreeWidth({ storage });
    first.setActiveFolder("First Story");
    resize(first, 320);
    first.setActiveFolder("Second Story");
    resize(first, 400);

    const rehydrated = createProjectTreeWidth({ storage });
    rehydrated.setActiveFolder("First Story");
    expect(rehydrated.width).toBe(320);
    rehydrated.setActiveFolder("Second Story");
    expect(rehydrated.width).toBe(400);

    const empty = createProjectTreeWidth({ storage: createMemoryStorage() });
    empty.setActiveFolder("First Story");
    expect(empty.width).toBe(372);
  });

  it("rejects previews and gestures when no project is active", () => {
    const storage = createMemoryStorage();
    const treeWidth = createProjectTreeWidth({ storage });

    expect(treeWidth.beginGesture()).toBeUndefined();
    treeWidth.previewWidth(1, 300);
    treeWidth.commitWidth(1);
    treeWidth.cancelWidth(1);
    treeWidth.resizeTo(300);
    expect(treeWidth.width).toBe(372);
    expect(treeWidth.resizing).toBe(false);
    expect(storage.data.has(PROJECT_TREE_WIDTH_STORAGE_KEY)).toBe(false);

    treeWidth.setActiveFolder(undefined);
    expect(treeWidth.width).toBe(372);
    expect(treeWidth.activeFolder).toBeUndefined();

    treeWidth.setActiveFolder("");
    expect(treeWidth.activeFolder).toBeUndefined();
    expect(treeWidth.width).toBe(372);
  });

  it("resolves keyboard separator widths with bounds and clamps immediate resizes", () => {
    expect(projectTreeWidthForKey(372, "ArrowLeft")).toBe(356);
    expect(projectTreeWidthForKey(372, "ArrowRight")).toBe(388);
    expect(projectTreeWidthForKey(372, "ArrowLeft", true)).toBe(308);
    expect(projectTreeWidthForKey(180, "ArrowLeft")).toBe(180);
    expect(projectTreeWidthForKey(420, "ArrowRight")).toBe(420);
    expect(projectTreeWidthForKey(372, "Home")).toBe(180);
    expect(projectTreeWidthForKey(372, "End")).toBe(420);
    expect(projectTreeWidthForKey(372, "Enter")).toBeUndefined();

    const storage = createMemoryStorage();
    const treeWidth = createProjectTreeWidth({ storage });
    treeWidth.setActiveFolder("Lantern");
    treeWidth.resizeTo(999);
    expect(treeWidth.width).toBe(420);
    treeWidth.resizeTo(1);
    expect(treeWidth.width).toBe(180);
    treeWidth.resizeTo(Number.NaN);
    expect(treeWidth.width).toBe(372);
    expect(readStoredWidths(storage)).toEqual({ Lantern: 372 });
  });
});
