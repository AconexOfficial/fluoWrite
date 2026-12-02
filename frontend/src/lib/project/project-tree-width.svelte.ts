import { FRAME_DEFAULTS, type StorageLike } from "../frame/types";

/**
 * Versioned WebView storage key for per-project Project Tree widths. The stored
 * value is an object mapping each exact library folder name to its width.
 */
export const PROJECT_TREE_WIDTH_STORAGE_KEY = "fluowrite.project.treeWidth.v1";

/**
 * Project Tree width defaults and bounds. The wider default gives nested
 * manuscript names more room while keeping the existing sidebar limits.
 */
export const PROJECT_TREE_WIDTH_DEFAULTS = {
  defaultWidth: 372,
  minWidth: FRAME_DEFAULTS.minSidebarWidth,
  maxWidth: FRAME_DEFAULTS.maxSidebarWidth,
} as const;

/** Configuration options for creating a reactive Project Tree width controller. */
export interface ProjectTreeWidthOptions {
  storage?: StorageLike | null;
  storageKey?: string;
}

/**
 * Reactive Project Tree width state for the active library folder. Widths are
 * stored by exact folder identity so projects keep independent preferences.
 */
export interface ProjectTreeWidthController {
  /** Width currently rendered for the active project, or the default with none. */
  readonly width: number;
  readonly activeFolder: string | undefined;
  /** True while a pointer gesture owns the width preview. */
  readonly resizing: boolean;
  /** Switches the owning folder and loads its saved width, or the default. */
  setActiveFolder(folder: string | undefined): void;
  /**
   * Removes a saved width for the exact folder and resets the rendered width
   * plus any gesture when it is active. Used only after a new project is
   * created so a deleted-and-recreated folder starts at the default.
   */
  forgetSavedWidth(folder: string | undefined): void;
  /**
   * Starts a width gesture and returns its fencing token, or undefined when no
   * project is active or another gesture already owns the width.
   */
  beginGesture(): number | undefined;
  /** Updates the rendered width for one gesture without writing storage. */
  previewWidth(gesture: number, widthPx: number): void;
  /** Persists the width only when the gesture still belongs to the active folder. */
  commitWidth(gesture: number): void;
  /** Restores the saved width and ends the matching gesture. */
  cancelWidth(gesture: number): void;
  /** Applies a one-step keyboard resize and persists it immediately. */
  resizeTo(widthPx: number): void;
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

/** Clamps a width to the shared sidebar bounds, falling back for invalid input. */
export function clampProjectTreeWidth(widthPx: number): number {
  if (!Number.isFinite(widthPx)) {
    return PROJECT_TREE_WIDTH_DEFAULTS.defaultWidth;
  }
  return Math.min(
    PROJECT_TREE_WIDTH_DEFAULTS.maxWidth,
    Math.max(PROJECT_TREE_WIDTH_DEFAULTS.minWidth, Math.round(widthPx)),
  );
}

const keyboardResizeStep = 16;

/**
 * Resolves the next width for a separator key press. Returns undefined for keys
 * the separator does not handle, so callers can leave unrelated events alone.
 */
export function projectTreeWidthForKey(
  widthPx: number,
  key: string,
  shiftKey = false,
): number | undefined {
  const step = shiftKey ? keyboardResizeStep * 4 : keyboardResizeStep;
  switch (key) {
    case "ArrowLeft":
      return clampProjectTreeWidth(widthPx - step);
    case "ArrowRight":
      return clampProjectTreeWidth(widthPx + step);
    case "Home":
      return PROJECT_TREE_WIDTH_DEFAULTS.minWidth;
    case "End":
      return PROJECT_TREE_WIDTH_DEFAULTS.maxWidth;
    default:
      return undefined;
  }
}

function emptyWidths(): Record<string, number> {
  // A null prototype keeps folder names such as "__proto__" as plain data keys.
  return Object.create(null) as Record<string, number>;
}

function loadWidths(storage: StorageLike | null, storageKey: string): Record<string, number> {
  const widths = emptyWidths();
  if (!storage) {
    return widths;
  }
  try {
    const raw = storage.getItem(storageKey);
    if (!raw) {
      return widths;
    }
    const parsed: unknown = JSON.parse(raw);
    if (typeof parsed !== "object" || parsed === null || Array.isArray(parsed)) {
      return widths;
    }
    for (const [folder, value] of Object.entries(parsed)) {
      if (folder.length === 0 || typeof value !== "number") {
        continue;
      }
      widths[folder] = clampProjectTreeWidth(value);
    }
  } catch {
    // Unreadable or malformed storage is an empty preference set.
  }
  return widths;
}

function saveWidths(
  storage: StorageLike | null,
  storageKey: string,
  widths: Readonly<Record<string, number>>,
): void {
  if (!storage) {
    return;
  }
  try {
    storage.setItem(storageKey, JSON.stringify(widths));
  } catch {
    // Persistence is best-effort; the in-memory width still applies this session.
  }
}

function normalizeFolder(folder: string | undefined): string | undefined {
  return folder === undefined || folder.length === 0 ? undefined : folder;
}

/**
 * Creates a reactive controller for project-scoped Project Tree widths. The
 * active folder is expected to be the exact library folder name rather than a
 * manifest title, and empty folder values mean no project is open.
 */
export function createProjectTreeWidth(
  options: ProjectTreeWidthOptions = {},
): ProjectTreeWidthController {
  const storage = options.storage === undefined ? getDefaultStorage() : options.storage;
  const storageKey = options.storageKey ?? PROJECT_TREE_WIDTH_STORAGE_KEY;
  let savedWidths = loadWidths(storage, storageKey);

  let activeFolder = $state<string | undefined>(undefined);
  let width = $state<number>(PROJECT_TREE_WIDTH_DEFAULTS.defaultWidth);
  // Every gesture carries a unique token. A delayed pointer event from an old
  // gesture can therefore never preview or commit against a newer project.
  let activeGesture = $state<number | undefined>(undefined);
  const resizing = $derived(activeGesture !== undefined);
  let nextGesture = 0;

  function savedWidth(folder: string): number {
    return savedWidths[folder] ?? PROJECT_TREE_WIDTH_DEFAULTS.defaultWidth;
  }

  function setActiveFolder(folder: string | undefined): void {
    const next = normalizeFolder(folder);
    // Reassigning the same folder is not a project change and must not cancel
    // an in-flight resize gesture.
    if (next === activeFolder) {
      return;
    }
    activeFolder = next;
    activeGesture = undefined;
    width =
      activeFolder === undefined
        ? PROJECT_TREE_WIDTH_DEFAULTS.defaultWidth
        : savedWidth(activeFolder);
  }

  function forgetSavedWidth(folder: string | undefined): void {
    const target = normalizeFolder(folder);
    if (target === undefined) {
      return;
    }
    // A recreated folder may still be the rendered folder if activation has
    // not switched yet. Reset it and invalidate any gesture even when no saved
    // entry exists, so the new project starts from the default width.
    if (target === activeFolder) {
      activeGesture = undefined;
      width = PROJECT_TREE_WIDTH_DEFAULTS.defaultWidth;
    }
    if (!Object.hasOwn(savedWidths, target)) {
      return;
    }
    const remaining = emptyWidths();
    for (const [key, value] of Object.entries(savedWidths)) {
      if (key !== target) {
        remaining[key] = value;
      }
    }
    savedWidths = remaining;
    saveWidths(storage, storageKey, savedWidths);
  }

  function beginGesture(): number | undefined {
    if (activeFolder === undefined || activeGesture !== undefined) {
      return undefined;
    }
    nextGesture += 1;
    activeGesture = nextGesture;
    return activeGesture;
  }

  function previewWidth(gesture: number, widthPx: number): void {
    if (gesture !== activeGesture || activeFolder === undefined) {
      return;
    }
    width = clampProjectTreeWidth(widthPx);
  }

  function commitWidth(gesture: number): void {
    if (gesture !== activeGesture || activeFolder === undefined) {
      return;
    }
    savedWidths[activeFolder] = width;
    activeGesture = undefined;
    saveWidths(storage, storageKey, savedWidths);
  }

  function cancelWidth(gesture: number): void {
    if (gesture !== activeGesture || activeFolder === undefined) {
      return;
    }
    activeGesture = undefined;
    width = savedWidth(activeFolder);
  }

  function resizeTo(widthPx: number): void {
    if (activeFolder === undefined || activeGesture !== undefined) {
      return;
    }
    const gesture = beginGesture();
    if (gesture === undefined) {
      return;
    }
    previewWidth(gesture, widthPx);
    commitWidth(gesture);
  }

  return {
    get width() {
      return width;
    },
    get activeFolder() {
      return activeFolder;
    },
    get resizing() {
      return resizing;
    },
    setActiveFolder,
    forgetSavedWidth,
    beginGesture,
    previewWidth,
    commitWidth,
    cancelWidth,
    resizeTo,
  };
}
