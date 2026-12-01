/** Returns a Wails error's structured cause object when one is attached. */
function structuredCause(error: unknown): Record<string, unknown> | undefined {
  if (!(error instanceof Error)) return undefined;
  const cause: unknown = error.cause;
  if (typeof cause !== "object" || cause === null) return undefined;
  return cause as Record<string, unknown>;
}

/** A captured paste request retained after an unresolved transport outcome. */
export interface PendingPaste {
  requestId: string;
  addresses: number[][];
}

/** Paste states that require closing and reopening the project. */
export type PasteFence = "uncertain" | "historyFull";

/** How the next paste attempt proceeds. */
export type PastePlan =
  | { kind: "request"; requestId: string }
  | { kind: "destinationConflict" }
  | { kind: "reopen"; fence: PasteFence };

/** The clipboard state left behind by a paste failure. */
export type PasteFailureKind = "invalid" | "historyFull" | "uncertain" | "definitive" | "transport";

export interface PasteFailureOutcome {
  kind: PasteFailureKind;
  retainPending: boolean;
  fence?: PasteFence;
}

/**
 * Recognizes the structured cause attached only to a mixed-parent selection.
 * Copy and paste both reject selections whose uncovered roots do not share a
 * parent, while leaving the captured snapshot untouched.
 */
export function isInvalidSiblingSelection(error: unknown): boolean {
  return structuredCause(error)?.["invalidSibling"] === true;
}

/**
 * Recognizes a paste whose write may or may not have committed. Retrying such
 * an action could duplicate blocks, so the tree must stay fenced until reopen.
 */
export function isPasteOutcomeUncertain(error: unknown): boolean {
  return structuredCause(error)?.["pasteOutcomeUncertain"] === true;
}

/** Recognizes the definitive request-history capacity error. */
export function isPasteRequestHistoryFull(error: unknown): boolean {
  return structuredCause(error)?.["pasteRequestHistoryFull"] === true;
}

/** Recognizes the definitive failure when no copy preceded the paste. */
export function isNoCopiedBlocks(error: unknown): boolean {
  return error instanceof Error && /no manuscript blocks have been copied/i.test(error.message);
}

/**
 * Chooses how a paste attempt continues. An unsettled request may only replay
 * its original destination; anything else stays fenced until the project is
 * closed and reopened.
 */
export function planPaste(
  pending: PendingPaste | undefined,
  fence: PasteFence | undefined,
  addresses: number[][],
  createRequestId: () => string,
): PastePlan {
  if (fence) return { kind: "reopen", fence };
  if (!pending) return { kind: "request", requestId: createRequestId() };
  if (!samePasteDestination(pending.addresses, addresses)) return { kind: "destinationConflict" };
  return { kind: "request", requestId: pending.requestId };
}

/**
 * Classifies a paste failure. Only an unclassified failure is treated as a
 * possible transport loss; definitive and structured failures never retain a
 * replay request.
 */
export function classifyPasteFailure(error: unknown): PasteFailureOutcome {
  if (isInvalidSiblingSelection(error)) {
    return { kind: "invalid", retainPending: false };
  }
  if (isPasteRequestHistoryFull(error)) {
    return { kind: "historyFull", retainPending: false, fence: "historyFull" };
  }
  if (isPasteOutcomeUncertain(error)) {
    return { kind: "uncertain", retainPending: false, fence: "uncertain" };
  }
  if (isNoCopiedBlocks(error)) {
    return { kind: "definitive", retainPending: false };
  }
  return { kind: "transport", retainPending: true };
}

/**
 * Saves pending editor text before a paste is planned. A save failure rejects
 * without planning, so no paste request can coexist with an unsaved buffer.
 */
export async function saveBeforePaste<Plan>(
  save: () => Promise<void>,
  plan: () => Plan,
): Promise<Plan> {
  await save();
  return plan();
}

/**
 * Compares paste destinations the way the service canonicalizes them, so a
 * retry can safely reuse its request ID only for the original selection.
 */
export function samePasteDestination(
  left: readonly (readonly number[])[],
  right: readonly (readonly number[])[],
): boolean {
  return destinationKeys(left) === destinationKeys(right);
}

function destinationKeys(addresses: readonly (readonly number[])[]): string {
  const keys = new Set(addresses.map((address) => address.join(".")));
  return Array.from(keys).sort().join("|");
}
