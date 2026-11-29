import { describe, expect, it } from "vitest";
import { createFrameLayout } from "../layout.svelte";
import { FRAME_BREAKPOINTS, FRAME_DEFAULTS, FRAME_STORAGE_KEYS, type StorageLike } from "../types";

function createMemoryStorage(initial: Record<string, string> = {}): StorageLike & {
  data: Map<string, string>;
} {
  const data = new Map<string, string>(Object.entries(initial));
  return {
    data,
    getItem: (key) => data.get(key) ?? null,
    setItem: (key, value) => {
      data.set(key, value);
    },
  };
}

describe("createFrameLayout", () => {
  it("initializes with expected defaults when storage is empty", () => {
    const storage = createMemoryStorage();
    const layout = createFrameLayout({ storage });

    expect(layout.leftSidebarOpen).toBe(true);
    expect(layout.rightSidebarOpen).toBe(false);
    expect(layout.activeRailId).toBe("manuscript");
    expect(layout.leftSidebarWidth).toBe(FRAME_DEFAULTS.leftSidebarWidth);
    expect(layout.rightSidebarWidth).toBe(FRAME_DEFAULTS.rightSidebarWidth);
    expect(layout.isCompactLeft).toBe(false);
    expect(layout.isCompactRight).toBe(false);
  });

  it("hydrates persisted sidebar settings and ignores the old title bar preference", () => {
    const storage = createMemoryStorage({
      [FRAME_STORAGE_KEYS.layout]: JSON.stringify({
        leftSidebarOpen: false,
        rightSidebarOpen: true,
        activeRailId: "world",
        leftSidebarWidth: 999,
        rightSidebarWidth: 50,
        titleBarAutoHide: true,
      }),
    });

    const layout = createFrameLayout({ storage });

    expect(layout.leftSidebarOpen).toBe(false);
    expect(layout.rightSidebarOpen).toBe(true);
    expect(layout.activeRailId).toBe("world");
    expect(layout.leftSidebarWidth).toBe(FRAME_DEFAULTS.maxSidebarWidth);
    expect(layout.rightSidebarWidth).toBe(FRAME_DEFAULTS.minSidebarWidth);
    expect(layout.snapshot).not.toHaveProperty("titleBarAutoHide");
  });

  it("falls back safely when storage contains corrupt JSON or invalid field types", () => {
    const corruptStorage = createMemoryStorage({
      [FRAME_STORAGE_KEYS.layout]: "{not-valid-json",
    });
    const layoutFromCorrupt = createFrameLayout({ storage: corruptStorage });
    expect(layoutFromCorrupt.leftSidebarOpen).toBe(true);
    expect(layoutFromCorrupt.activeRailId).toBe("manuscript");

    const partialStorage = createMemoryStorage({
      [FRAME_STORAGE_KEYS.layout]: JSON.stringify({
        leftSidebarOpen: "yes",
        activeRailId: "",
        leftSidebarWidth: Number.NaN,
      }),
    });
    const layoutFromPartial = createFrameLayout({
      storage: partialStorage,
      defaultActiveRailId: "notes",
    });
    expect(layoutFromPartial.leftSidebarOpen).toBe(true);
    expect(layoutFromPartial.activeRailId).toBe("notes");
    expect(layoutFromPartial.leftSidebarWidth).toBe(FRAME_DEFAULTS.leftSidebarWidth);
  });

  it("implements Pattern-A activity rail switching and toggling", () => {
    const storage = createMemoryStorage();
    const layout = createFrameLayout({ storage, defaultActiveRailId: "manuscript" });

    // Clicking the already active & open rail item collapses the panel.
    layout.selectRailItem("manuscript");
    expect(layout.leftSidebarOpen).toBe(false);
    expect(layout.activeRailId).toBe("manuscript");

    // Clicking a different rail item switches view and expands the panel.
    layout.selectRailItem("world");
    expect(layout.leftSidebarOpen).toBe(true);
    expect(layout.activeRailId).toBe("world");

    // Clicking the collapsed item again re-opens it.
    layout.toggleLeftSidebar();
    expect(layout.leftSidebarOpen).toBe(false);
    layout.selectRailItem("world");
    expect(layout.leftSidebarOpen).toBe(true);

    const saved = storage.getItem(FRAME_STORAGE_KEYS.layout);
    expect(saved).not.toBeNull();
    expect(JSON.parse(saved ?? "{}")).toMatchObject({
      leftSidebarOpen: true,
      activeRailId: "world",
    });
  });

  it("auto-collapses sidebars on narrow viewports and restores user preference on widen", () => {
    const storage = createMemoryStorage();
    const layout = createFrameLayout({ storage });
    layout.setLeftSidebarOpen(true);
    layout.setRightSidebarOpen(true);

    // Narrow below right-collapse threshold only.
    layout.applyViewportWidth(FRAME_BREAKPOINTS.collapseRightBelow - 1);
    expect(layout.isCompactRight).toBe(true);
    expect(layout.rightSidebarOpen).toBe(false);
    expect(layout.preferredRightOpen).toBe(true);
    expect(layout.isCompactLeft).toBe(false);
    expect(layout.leftSidebarOpen).toBe(true);

    // Narrow below left-collapse threshold as well.
    layout.applyViewportWidth(FRAME_BREAKPOINTS.collapseLeftBelow - 1);
    expect(layout.isCompactLeft).toBe(true);
    expect(layout.leftSidebarOpen).toBe(false);
    expect(layout.preferredLeftOpen).toBe(true);

    // Widening restores both preferred states.
    layout.applyViewportWidth(1280);
    expect(layout.isCompactLeft).toBe(false);
    expect(layout.isCompactRight).toBe(false);
    expect(layout.leftSidebarOpen).toBe(true);
    expect(layout.rightSidebarOpen).toBe(true);
  });

  it("persists sidebar width updates and supports reset", () => {
    const storage = createMemoryStorage();
    const layout = createFrameLayout({ storage });

    layout.setLeftSidebarWidth(310);
    layout.setRightSidebarWidth(340);
    layout.toggleRightSidebar();

    const rehydrated = createFrameLayout({ storage });
    expect(rehydrated.leftSidebarWidth).toBe(310);
    expect(rehydrated.rightSidebarWidth).toBe(340);
    expect(rehydrated.rightSidebarOpen).toBe(true);

    rehydrated.reset();
    expect(rehydrated.leftSidebarWidth).toBe(FRAME_DEFAULTS.leftSidebarWidth);
    expect(rehydrated.rightSidebarWidth).toBe(FRAME_DEFAULTS.rightSidebarWidth);
    expect(rehydrated.rightSidebarOpen).toBe(false);
  });
});
