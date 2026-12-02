import { describe, expect, it } from "vitest";
import { FRAME_DEFAULTS, type StorageLike } from "../frame/types";
import {
  PROJECT_TREE_WIDTH_DEFAULTS,
  PROJECT_TREE_WIDTH_STORAGE_KEY,
  clampProjectTreeWidth,
  createProjectTreeWidth,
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

describe("project tree width preferences", () => {
  it("defaults to 372 CSS px within the shared sidebar bounds without writing storage", () => {
    const storage = createMemoryStorage();
    const treeWidth = createProjectTreeWidth({ storage });

    expect(treeWidth.width).toBe(372);
    expect(treeWidth.activeFolder).toBeUndefined();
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
    treeWidth.previewWidth(999);
    expect(treeWidth.width).toBe(420);
    treeWidth.previewWidth(1);
    expect(treeWidth.width).toBe(180);
    treeWidth.previewWidth(300.4);
    expect(treeWidth.width).toBe(300);
    treeWidth.previewWidth(Number.NaN);
    expect(treeWidth.width).toBe(372);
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
    noStorage.previewWidth(300);
    noStorage.commitWidth();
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
      deniedWidths.previewWidth(300);
      deniedWidths.commitWidth();
      deniedWidths.setActiveFolder("Second");
      deniedWidths.previewWidth(420);
      deniedWidths.commitWidth();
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
    treeWidth.previewWidth(300);
    treeWidth.commitWidth();

    treeWidth.setActiveFolder("Lantern Two");
    treeWidth.previewWidth(410);
    treeWidth.commitWidth();

    treeWidth.setActiveFolder("Lantern");
    expect(treeWidth.width).toBe(300);

    treeWidth.setActiveFolder("lantern");
    expect(treeWidth.width).toBe(372);

    treeWidth.previewWidth(180);
    treeWidth.commitWidth();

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
    treeWidth.previewWidth(300);
    expect(storage.data.has(PROJECT_TREE_WIDTH_STORAGE_KEY)).toBe(false);

    treeWidth.setActiveFolder("Beta");
    treeWidth.commitWidth();
    expect(storage.data.has(PROJECT_TREE_WIDTH_STORAGE_KEY)).toBe(false);

    treeWidth.previewWidth(410);
    treeWidth.commitWidth();
    expect(readStoredWidths(storage)).toEqual({ Beta: 410 });

    treeWidth.previewWidth(200);
    treeWidth.cancelWidth();
    expect(treeWidth.width).toBe(410);
    expect(readStoredWidths(storage)).toEqual({ Beta: 410 });

    treeWidth.setActiveFolder("Alpha");
    expect(treeWidth.width).toBe(372);
  });

  it("rehydrates each project's saved width in a new controller", () => {
    const storage = createMemoryStorage();
    const first = createProjectTreeWidth({ storage });
    first.setActiveFolder("First Story");
    first.previewWidth(320);
    first.commitWidth();
    first.setActiveFolder("Second Story");
    first.previewWidth(400);
    first.commitWidth();

    const rehydrated = createProjectTreeWidth({ storage });
    rehydrated.setActiveFolder("First Story");
    expect(rehydrated.width).toBe(320);
    rehydrated.setActiveFolder("Second Story");
    expect(rehydrated.width).toBe(400);

    const empty = createProjectTreeWidth({ storage: createMemoryStorage() });
    empty.setActiveFolder("First Story");
    expect(empty.width).toBe(372);
  });

  it("restores the default and ignores commits when no project is active", () => {
    const storage = createMemoryStorage();
    const treeWidth = createProjectTreeWidth({ storage });

    treeWidth.previewWidth(300);
    treeWidth.commitWidth();
    expect(treeWidth.width).toBe(300);
    expect(storage.data.has(PROJECT_TREE_WIDTH_STORAGE_KEY)).toBe(false);

    treeWidth.setActiveFolder(undefined);
    expect(treeWidth.width).toBe(372);
    expect(treeWidth.activeFolder).toBeUndefined();

    treeWidth.setActiveFolder("");
    expect(treeWidth.activeFolder).toBeUndefined();
    expect(treeWidth.width).toBe(372);
  });
});
