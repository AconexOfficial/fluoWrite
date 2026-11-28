import {
  FRAME_BREAKPOINTS,
  FRAME_DEFAULTS,
  FRAME_STORAGE_KEYS,
  type FrameLayoutSnapshot,
  type StorageLike,
} from "./types";

/**
 * Configuration options for creating a reactive frame layout controller.
 */
export interface FrameLayoutOptions {
  defaultActiveRailId?: string;
  storage?: StorageLike | null;
  storageKey?: string;
}

/**
 * Reactive controller interface returned by {@link createFrameLayout}.
 */
export interface FrameLayoutController {
  readonly leftSidebarOpen: boolean;
  readonly rightSidebarOpen: boolean;
  readonly preferredLeftOpen: boolean;
  readonly preferredRightOpen: boolean;
  readonly activeRailId: string;
  readonly leftSidebarWidth: number;
  readonly rightSidebarWidth: number;
  readonly titleBarAutoHide: boolean;
  readonly isCompactLeft: boolean;
  readonly isCompactRight: boolean;
  readonly snapshot: FrameLayoutSnapshot;
  selectRailItem(id: string): void;
  toggleLeftSidebar(): void;
  setLeftSidebarOpen(open: boolean): void;
  toggleRightSidebar(): void;
  setRightSidebarOpen(open: boolean): void;
  setLeftSidebarWidth(widthPx: number): void;
  setRightSidebarWidth(widthPx: number): void;
  setTitleBarAutoHide(autoHide: boolean): void;
  applyViewportWidth(viewportWidth: number): void;
  reset(): void;
}

function getDefaultStorage(): StorageLike | null {
  if (typeof window === "undefined") {
    return null;
  }
  try {
    return window.localStorage;
  } catch {
    return null;
  }
}

function clampSidebarWidth(width: number): number {
  if (!Number.isFinite(width)) {
    return FRAME_DEFAULTS.leftSidebarWidth;
  }
  return Math.min(
    FRAME_DEFAULTS.maxSidebarWidth,
    Math.max(FRAME_DEFAULTS.minSidebarWidth, Math.round(width)),
  );
}

function defaultSnapshot(defaultActiveRailId: string): FrameLayoutSnapshot {
  return {
    leftSidebarOpen: true,
    rightSidebarOpen: false,
    activeRailId: defaultActiveRailId,
    leftSidebarWidth: FRAME_DEFAULTS.leftSidebarWidth,
    rightSidebarWidth: FRAME_DEFAULTS.rightSidebarWidth,
    titleBarAutoHide: true,
  };
}

function loadSnapshot(
  storage: StorageLike | null,
  storageKey: string,
  fallback: FrameLayoutSnapshot,
): FrameLayoutSnapshot {
  if (!storage) {
    return fallback;
  }
  try {
    const raw = storage.getItem(storageKey);
    if (!raw) {
      return fallback;
    }
    const parsed: unknown = JSON.parse(raw);
    if (typeof parsed !== "object" || parsed === null) {
      return fallback;
    }
    const record = parsed as Record<string, unknown>;
    return {
      leftSidebarOpen:
        typeof record["leftSidebarOpen"] === "boolean"
          ? record["leftSidebarOpen"]
          : fallback.leftSidebarOpen,
      rightSidebarOpen:
        typeof record["rightSidebarOpen"] === "boolean"
          ? record["rightSidebarOpen"]
          : fallback.rightSidebarOpen,
      activeRailId:
        typeof record["activeRailId"] === "string" && record["activeRailId"].length > 0
          ? record["activeRailId"]
          : fallback.activeRailId,
      leftSidebarWidth:
        typeof record["leftSidebarWidth"] === "number"
          ? clampSidebarWidth(record["leftSidebarWidth"])
          : fallback.leftSidebarWidth,
      rightSidebarWidth:
        typeof record["rightSidebarWidth"] === "number"
          ? clampSidebarWidth(record["rightSidebarWidth"])
          : fallback.rightSidebarWidth,
      titleBarAutoHide:
        typeof record["titleBarAutoHide"] === "boolean"
          ? record["titleBarAutoHide"]
          : fallback.titleBarAutoHide,
    };
  } catch {
    return fallback;
  }
}

function saveSnapshot(
  storage: StorageLike | null,
  storageKey: string,
  snapshot: FrameLayoutSnapshot,
): void {
  if (!storage) {
    return;
  }
  try {
    storage.setItem(storageKey, JSON.stringify(snapshot));
  } catch {
    // Ignore storage quota or serialization errors so layout interactions stay responsive.
  }
}

/**
 * Creates a reactive Svelte 5 layout controller managing sidebar visibility,
 * Pattern-A activity rail switching, responsive auto-collapse, and persistence.
 */
export function createFrameLayout(options: FrameLayoutOptions = {}): FrameLayoutController {
  const defaultActiveRailId = options.defaultActiveRailId ?? "manuscript";
  const storage = options.storage === undefined ? getDefaultStorage() : options.storage;
  const storageKey = options.storageKey ?? FRAME_STORAGE_KEYS.layout;
  const defaults = defaultSnapshot(defaultActiveRailId);
  const initial = loadSnapshot(storage, storageKey, defaults);

  let preferredLeftOpen = $state(initial.leftSidebarOpen);
  let preferredRightOpen = $state(initial.rightSidebarOpen);
  let leftSidebarOpen = $state(initial.leftSidebarOpen);
  let rightSidebarOpen = $state(initial.rightSidebarOpen);
  let activeRailId = $state(initial.activeRailId);
  let leftSidebarWidth = $state(initial.leftSidebarWidth);
  let rightSidebarWidth = $state(initial.rightSidebarWidth);
  let titleBarAutoHide = $state(initial.titleBarAutoHide);
  let isCompactLeft = $state(false);
  let isCompactRight = $state(false);

  const snapshot = $derived<FrameLayoutSnapshot>({
    leftSidebarOpen: preferredLeftOpen,
    rightSidebarOpen: preferredRightOpen,
    activeRailId,
    leftSidebarWidth,
    rightSidebarWidth,
    titleBarAutoHide,
  });

  function persist(): void {
    saveSnapshot(storage, storageKey, {
      leftSidebarOpen: preferredLeftOpen,
      rightSidebarOpen: preferredRightOpen,
      activeRailId,
      leftSidebarWidth,
      rightSidebarWidth,
      titleBarAutoHide,
    });
  }

  function setLeftSidebarOpen(open: boolean): void {
    leftSidebarOpen = open;
    // Only update user preference when not forced collapsed or when explicitly opening.
    if (!isCompactLeft || open) {
      preferredLeftOpen = open;
      persist();
    }
  }

  function setRightSidebarOpen(open: boolean): void {
    rightSidebarOpen = open;
    if (!isCompactRight || open) {
      preferredRightOpen = open;
      persist();
    }
  }

  function selectRailItem(id: string): void {
    if (!id) {
      return;
    }
    if (activeRailId === id && leftSidebarOpen) {
      setLeftSidebarOpen(false);
      return;
    }
    activeRailId = id;
    setLeftSidebarOpen(true);
    persist();
  }

  function toggleLeftSidebar(): void {
    setLeftSidebarOpen(!leftSidebarOpen);
  }

  function toggleRightSidebar(): void {
    setRightSidebarOpen(!rightSidebarOpen);
  }

  function setLeftSidebarWidth(widthPx: number): void {
    leftSidebarWidth = clampSidebarWidth(widthPx);
    persist();
  }

  function setRightSidebarWidth(widthPx: number): void {
    rightSidebarWidth = clampSidebarWidth(widthPx);
    persist();
  }

  function setTitleBarAutoHide(autoHide: boolean): void {
    titleBarAutoHide = autoHide;
    persist();
  }

  function applyViewportWidth(viewportWidth: number): void {
    if (!Number.isFinite(viewportWidth) || viewportWidth <= 0) {
      return;
    }

    const nextCompactRight = viewportWidth < FRAME_BREAKPOINTS.collapseRightBelow;
    if (nextCompactRight !== isCompactRight) {
      isCompactRight = nextCompactRight;
      rightSidebarOpen = nextCompactRight ? false : preferredRightOpen;
    }

    const nextCompactLeft = viewportWidth < FRAME_BREAKPOINTS.collapseLeftBelow;
    if (nextCompactLeft !== isCompactLeft) {
      isCompactLeft = nextCompactLeft;
      leftSidebarOpen = nextCompactLeft ? false : preferredLeftOpen;
    }
  }

  function reset(): void {
    preferredLeftOpen = defaults.leftSidebarOpen;
    preferredRightOpen = defaults.rightSidebarOpen;
    leftSidebarOpen = isCompactLeft ? false : defaults.leftSidebarOpen;
    rightSidebarOpen = isCompactRight ? false : defaults.rightSidebarOpen;
    activeRailId = defaults.activeRailId;
    leftSidebarWidth = defaults.leftSidebarWidth;
    rightSidebarWidth = defaults.rightSidebarWidth;
    titleBarAutoHide = defaults.titleBarAutoHide;
    persist();
  }

  return {
    get leftSidebarOpen() {
      return leftSidebarOpen;
    },
    get rightSidebarOpen() {
      return rightSidebarOpen;
    },
    get preferredLeftOpen() {
      return preferredLeftOpen;
    },
    get preferredRightOpen() {
      return preferredRightOpen;
    },
    get activeRailId() {
      return activeRailId;
    },
    get leftSidebarWidth() {
      return leftSidebarWidth;
    },
    get rightSidebarWidth() {
      return rightSidebarWidth;
    },
    get titleBarAutoHide() {
      return titleBarAutoHide;
    },
    get isCompactLeft() {
      return isCompactLeft;
    },
    get isCompactRight() {
      return isCompactRight;
    },
    get snapshot() {
      return snapshot;
    },
    selectRailItem,
    toggleLeftSidebar,
    setLeftSidebarOpen,
    toggleRightSidebar,
    setRightSidebarOpen,
    setLeftSidebarWidth,
    setRightSidebarWidth,
    setTitleBarAutoHide,
    applyViewportWidth,
    reset,
  };
}
