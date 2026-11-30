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
export type RenamePointerAction = "ignore" | "cancel" | "finishAfterSubmit";

/** How a failed save treats the current input after an outside press. */
export type RenameFailureDisposition = "retry" | "finishWithoutFocus";

/** How a deferred close continues after the in-flight rename settles. */
export type DeferredRenameCloseDecision = "continue" | "acknowledge";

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

/** Decides whether an outside pointer press cancels, waits, or leaves the field alone. */
export function renamePointerAction(
  insideField: boolean,
  submitting: boolean,
): RenamePointerAction {
  if (insideField) return "ignore";
  return submitting ? "finishAfterSubmit" : "cancel";
}

/**
 * A failed save keeps the field open for retry unless an outside press already
 * ended the interaction, in which case the sequence closes without moving focus.
 */
export function failedRenameDisposition(outsideRequested: boolean): RenameFailureDisposition {
  return outsideRequested ? "finishWithoutFocus" : "retry";
}

/**
 * A successfully saved rename may resume a deferred close immediately. A failed
 * rename must wait for explicit acknowledgement before the quit flow resumes.
 */
export function deferredRenameCloseDecision(saved: boolean): DeferredRenameCloseDecision {
  return saved ? "continue" : "acknowledge";
}

function compareAddresses(left: readonly number[], right: readonly number[]): number {
  const shared = Math.min(left.length, right.length);
  for (let index = 0; index < shared; index++) {
    const difference = (left[index] ?? 0) - (right[index] ?? 0);
    if (difference !== 0) return difference;
  }
  return left.length - right.length;
}
