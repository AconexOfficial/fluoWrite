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
  /** Switches the owning folder and loads its saved width, or the default. */
  setActiveFolder(folder: string | undefined): void;
  /** Updates the rendered width immediately without writing storage. */
  previewWidth(widthPx: number): void;
  /** Persists the preview for the folder that owned the gesture. */
  commitWidth(): void;
  /** Restores the active folder's saved width and discards the preview. */
  cancelWidth(): void;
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
  const savedWidths = loadWidths(storage, storageKey);

  let activeFolder = $state<string | undefined>(undefined);
  let width = $state<number>(PROJECT_TREE_WIDTH_DEFAULTS.defaultWidth);
  // A gesture may outlive a project switch, so remember who started it and only
  // commit when that folder is still active.
  let previewing = false;
  let previewOwner: string | undefined;

  function savedWidth(folder: string): number {
    return savedWidths[folder] ?? PROJECT_TREE_WIDTH_DEFAULTS.defaultWidth;
  }

  function setActiveFolder(folder: string | undefined): void {
    activeFolder = normalizeFolder(folder);
    previewing = false;
    previewOwner = undefined;
    width =
      activeFolder === undefined
        ? PROJECT_TREE_WIDTH_DEFAULTS.defaultWidth
        : savedWidth(activeFolder);
  }

  function previewWidth(widthPx: number): void {
    previewing = true;
    previewOwner = activeFolder;
    width = clampProjectTreeWidth(widthPx);
  }

  function commitWidth(): void {
    if (!previewing || activeFolder === undefined || previewOwner !== activeFolder) {
      return;
    }
    savedWidths[activeFolder] = width;
    previewing = false;
    previewOwner = undefined;
    saveWidths(storage, storageKey, savedWidths);
  }

  function cancelWidth(): void {
    previewing = false;
    previewOwner = undefined;
    width =
      activeFolder === undefined
        ? PROJECT_TREE_WIDTH_DEFAULTS.defaultWidth
        : savedWidth(activeFolder);
  }

  return {
    get width() {
      return width;
    },
    get activeFolder() {
      return activeFolder;
    },
    setActiveFolder,
    previewWidth,
    commitWidth,
    cancelWidth,
  };
}
