import { blockAt, blockName, type ManuscriptBlock } from "./manuscript";

/** Reasons a proposed block name is rejected before a save is attempted. */
export type BlockNameProblem = "control" | "tooLong";

/** One selected block prepared for keyboard renaming. */
export interface RenameTarget {
  address: number[];
  id: string;
  name: string;
}

/** A trimmed display name, or the first problem that blocks saving it. */
export interface NormalizedBlockName {
  title: string;
  problem?: BlockNameProblem;
}

/** What an outside pointer press should do to the active rename field. */
export type RenamePointerAction = "ignore" | "submit" | "finishAfterSubmit";

/** Whether a rename field blur should cancel the draft. */
export type RenameBlurAction = "ignore" | "cancel";

/** How a deferred close reacts when the in-flight rename settles. */
export type DeferredRenameCloseDecision = "continue" | "keepDraft";

const controlCharacters = /[\p{Cc}]/u;
const maxBlockNameCodePoints = 255;

/**
 * Validates a block name with the same rules as the Go manifest: controls are
 * rejected before trimming, blank names become one space, and the limit counts
 * Unicode code points after trimming.
 */
export function normalizeBlockName(raw: string): NormalizedBlockName {
  if (controlCharacters.test(raw)) {
    return { title: raw, problem: "control" };
  }
  const trimmed = raw.trim();
  if (trimmed === "") {
    return { title: " " };
  }
  if (Array.from(trimmed).length > maxBlockNameCodePoints) {
    return { title: trimmed, problem: "tooLong" };
  }
  return { title: trimmed };
}

/** Returns selected blocks in manuscript preorder, ignoring duplicate or stale addresses. */
export function renameTargets(
  blocks: readonly ManuscriptBlock[],
  selected: readonly (readonly number[])[],
): RenameTarget[] {
  const seen = new Set<string>();
  const addresses = selected
    .filter((address) => address.length > 0)
    .map((address) => [...address])
    .sort(compareAddresses)
    .filter((address) => {
      const key = address.join(".");
      if (seen.has(key)) return false;
      seen.add(key);
      return true;
    });

  const targets: RenameTarget[] = [];
  for (const address of addresses) {
    const block = blockAt(blocks, address);
    if (block) targets.push({ address, id: block.id, name: blockName(block) });
  }
  return targets;
}

/**
 * Decides whether an outside pointer press submits, waits, or leaves the field alone.
 */
export function renamePointerAction(
  insideField: boolean,
  submitting: boolean,
  invalid: boolean,
): RenamePointerAction {
  if (insideField) return "ignore";
  if (submitting) return "finishAfterSubmit";
  return invalid ? "ignore" : "submit";
}

/**
 * A blur caused by an outside pointer press, an in-flight save, a field switch,
 * an invalid or failed draft, or a modal taking focus must not cancel
 * recoverable text.
 */
export function renameBlurAction(
  pointerInside: boolean,
  pointerOutside: boolean,
  submitting: boolean,
  switching: boolean,
  invalid: boolean,
  failed: boolean,
  modalOpen: boolean,
): RenameBlurAction {
  if (
    pointerInside ||
    pointerOutside ||
    submitting ||
    switching ||
    invalid ||
    failed ||
    modalOpen
  ) {
    return "ignore";
  }
  return "cancel";
}

/**
 * A successful deferred close may continue. A failed rename must keep its draft
 * and abort the deferred close so the writer can retry or cancel explicitly.
 */
export function deferredRenameCloseDecision(saved: boolean): DeferredRenameCloseDecision {
  return saved ? "continue" : "keepDraft";
}

function compareAddresses(left: readonly number[], right: readonly number[]): number {
  const shared = Math.min(left.length, right.length);
  for (let index = 0; index < shared; index++) {
    const difference = (left[index] ?? 0) - (right[index] ?? 0);
    if (difference !== 0) return difference;
  }
  return left.length - right.length;
}
