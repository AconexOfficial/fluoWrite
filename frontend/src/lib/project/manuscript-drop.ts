import type { ManuscriptMove } from "./manuscript-move";

/** Resolves the insertion at a visible row boundary and a requested depth. */
export function boundaryMove(
  source: number[],
  previous: number[] | undefined,
  next: number[] | undefined,
  depth: number,
): ManuscriptMove | undefined {
  if (next && (!previous || next.length > previous.length)) {
    return { source, target: next, position: "before" };
  }
  if (!previous) return undefined;
  const level = Math.max(next?.length ?? 1, Math.min(previous.length, depth));
  if (next?.length === level) return { source, target: next, position: "before" };
  return { source, target: previous.slice(0, level), position: "after" };
}

/** A block cannot serve as an anchor for its own move, nor can any of its descendants. */
export function outsideSource({ source, target }: ManuscriptMove): boolean {
  return !source.every((index, depth) => target[depth] === index);
}
