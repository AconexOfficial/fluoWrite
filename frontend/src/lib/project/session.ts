import type { Manifest } from "../../../bindings/fluowrite/backend/internal/project/models";
import type { ProjectCloseResult } from "../../../bindings/fluowrite/backend/services/models";

/**
 * Versioned WebView storage key for the project folder remembered at the last
 * approved quit. It is separate from frame preferences and backend caches so
 * startup depends only on the local writing session.
 */
export const ACTIVE_PROJECT_STORAGE_KEY = "fluowrite.project.active.v1";

/**
 * Minimal storage contract for the remembered project folder. `removeItem` is
 * required so quitting with no project clears the previous selection.
 */
export interface ProjectSessionStorage {
  getItem(key: string): string | null;
  setItem(key: string, value: string): void;
  removeItem(key: string): void;
}

function defaultSessionStorage(): ProjectSessionStorage | null {
  if (typeof window === "undefined") {
    return null;
  }
  try {
    return window.localStorage;
  } catch {
    return null;
  }
}

/**
 * Reads the folder remembered at the last approved quit. Returns undefined when
 * storage is unavailable, the key is absent, or the saved value is blank.
 */
export function readActiveProjectFolder(
  storage: ProjectSessionStorage | null = defaultSessionStorage(),
): string | undefined {
  if (!storage) {
    return undefined;
  }
  try {
    const folder = storage.getItem(ACTIVE_PROJECT_STORAGE_KEY);
    return folder !== null && folder.trim().length > 0 ? folder : undefined;
  } catch {
    // Denied or corrupt storage is an empty session; startup must still complete.
    return undefined;
  }
}

/**
 * Remembers the project folder for the next launch, or removes it when no
 * project is open. Storage errors are ignored so quitting never blocks on
 * WebView persistence.
 */
export function writeActiveProjectFolder(
  folder: string | undefined,
  storage: ProjectSessionStorage | null = defaultSessionStorage(),
): void {
  if (!storage) {
    return;
  }
  try {
    if (folder === undefined || folder.trim().length === 0) {
      storage.removeItem(ACTIVE_PROJECT_STORAGE_KEY);
    } else {
      storage.setItem(ACTIVE_PROJECT_STORAGE_KEY, folder);
    }
  } catch {
    // Persistence is best-effort; the quit path must still close the window.
  }
}

/**
 * Coordinates a native close request that arrives while the last project is
 * being restored at startup. The request is recorded so the caller can retry it
 * after activation settles instead of dropping the close or racing it.
 */
export interface RestoreCloseGuard {
  beginRestore(): void;
  finishRestore(): boolean;
  shouldDeferClose(): boolean;
}

/** Creates the startup restore/close handshake used by the app shell. */
export function createRestoreCloseGuard(): RestoreCloseGuard {
  let restoring = false;
  let closePending = false;

  return {
    beginRestore(): void {
      restoring = true;
    },
    finishRestore(): boolean {
      restoring = false;
      const pending = closePending;
      closePending = false;
      return pending;
    },
    shouldDeferClose(): boolean {
      if (!restoring) {
        return false;
      }
      closePending = true;
      return true;
    },
  };
}

/** Opening and activation steps for one project-selection attempt. */
export interface ProjectOpenSequence {
  open: () => Promise<Manifest | null>;
  activate: (opened: Manifest) => Promise<void>;
  quietOpenFailure: boolean;
}

/**
 * Opens a project and activates it when found. A quiet open failure leaves the
 * workspace empty, while activation failures still reach the normal error path.
 */
export async function openAndActivateProject(sequence: ProjectOpenSequence): Promise<void> {
  let opened: Manifest | null;
  try {
    opened = await sequence.open();
  } catch (error) {
    if (!sequence.quietOpenFailure) {
      throw error;
    }
    // A missing or unreadable restored project leaves the workspace empty.
    return;
  }
  if (!opened) {
    return;
  }
  await sequence.activate(opened);
}

/** Steps for an interactive close that returns to the no-project workspace. */
export interface ProjectCloseSequence {
  transition: () => Promise<boolean>;
  close: () => Promise<ProjectCloseResult>;
  reset: (warning: string) => void;
}

// CloseProject is idempotent, so one retry recovers when the backend committed
// but its IPC response was lost.
const maxProjectCloseAttempts = 2;

/**
 * Reports that every bounded CloseProject attempt failed to produce a response.
 * The backend may still have committed, so callers must keep the workspace,
 * preserve the draft, and treat the close as uncertain rather than as a save
 * failure.
 */
export class ProjectCloseUnconfirmedError extends Error {
  constructor(cause: unknown) {
    super("Project close could not be confirmed", { cause });
    this.name = "ProjectCloseUnconfirmedError";
  }
}

async function requestProjectClose(
  close: () => Promise<ProjectCloseResult>,
): Promise<ProjectCloseResult> {
  let lastError: unknown = new Error("Project close was not attempted");
  for (let attempt = 0; attempt < maxProjectCloseAttempts; attempt++) {
    try {
      return await close();
    } catch (error) {
      lastError = error;
    }
  }
  throw new ProjectCloseUnconfirmedError(lastError);
}

/**
 * Runs a close of the active project without quitting. Canceling or failing to
 * save leaves the workspace untouched. Because the draft has already been saved
 * or explicitly discarded, a lost close response is retried once. The reset
 * callback runs only after a confirmed close and outside the retry, so a
 * presentation failure is neither retried nor mistaken for a lost response.
 */
export async function runProjectClose(sequence: ProjectCloseSequence): Promise<void> {
  if (!(await sequence.transition())) return;
  const result = await requestProjectClose(sequence.close);
  sequence.reset(result.warning);
}

/** Steps for an approved quit after unsaved changes have been resolved. */
export interface QuitSequence {
  transition: () => Promise<boolean>;
  rememberActiveProject: () => void;
  confirmClose: () => Promise<void>;
  closeWindow: () => Promise<void>;
}

/**
 * Runs the approved quit sequence. The active folder is remembered after the
 * unsaved-changes transition but before native close approval: once
 * `confirmClose` sets the backend latch, a second native close can exit without
 * returning to this sequence.
 */
export async function runApprovedQuit(sequence: QuitSequence): Promise<void> {
  if (!(await sequence.transition())) {
    return;
  }
  sequence.rememberActiveProject();
  await sequence.confirmClose();
  await sequence.closeWindow();
}
