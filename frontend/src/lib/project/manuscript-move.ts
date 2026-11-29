import { blockAt, type ManuscriptBlock } from "./manuscript";

export interface ManuscriptMove {
  source: number[];
  target: number[];
  position: "before" | "after" | "inside";
}

/** Resolves a keyboard move without changing the outline. */
export function keyboardMove(
  blocks: ManuscriptBlock[],
  source: number[],
  key: string,
): ManuscriptMove | undefined {
  const index = source.at(-1);
  if (index === undefined) return;
  const parent = source.slice(0, -1);
  const previous = [...parent, index - 1];
  const next = [...parent, index + 1];
  if (key === "ArrowLeft" && parent.length) return { source, target: parent, position: "after" };
  if (key === "ArrowRight" && blockAt(blocks, previous)?.type === "group") {
    return { source, target: previous, position: "inside" };
  }
  if (key === "ArrowUp" && blockAt(blocks, previous)) {
    return { source, target: previous, position: "before" };
  }
  if (key === "ArrowDown" && blockAt(blocks, next)) {
    return { source, target: next, position: "after" };
  }
  return undefined;
}

function startsWith(address: readonly number[], prefix: readonly number[]): boolean {
  return prefix.every((index, depth) => address[depth] === index);
}

/** Maps an outline address through deletions, or returns undefined if it was deleted. */
export function remapDeletedAddress(
  address: readonly number[],
  deleted: readonly (readonly number[])[],
): number[] | undefined {
  if (deleted.some((source) => startsWith(address, source))) return undefined;
  return address.map((index, depth) => {
    const parent = address.slice(0, depth);
    return (
      index -
      deleted.filter(
        (source) =>
          source.length === depth + 1 &&
          startsWith(source, parent) &&
          (source[depth] ?? index) < index,
      ).length
    );
  });
}

/** Returns the dragged roots in sibling order, or undefined for a mixed-parent drag. */
export function dragMoveSources(dragged: number[], selected: number[][]): number[][] | undefined {
  const keys = new Set(selected.map((address) => address.join(".")));
  if (!keys.has(dragged.join("."))) return [dragged];
  const roots = selected.filter((address) => {
    for (let depth = 1; depth < address.length; depth++) {
      if (keys.has(address.slice(0, depth).join("."))) return false;
    }
    return true;
  });
  const first = roots[0];
  if (!first) return undefined;
  const parent = first.slice(0, -1);
  if (
    roots.some((address) => address.length !== parent.length + 1 || !startsWith(address, parent))
  ) {
    return undefined;
  }
  return roots.sort((left, right) => (left.at(-1) ?? 0) - (right.at(-1) ?? 0));
}

/** Maps an old address through a removal and an insertion at the final address. */
export function remapMovedAddress(
  address: readonly number[],
  source: readonly number[],
  destination: readonly number[],
): number[] {
  return remapBatchMovedAddress(address, [source], [destination]);
}

/** Maps an address through ordered sibling removals and insertions. */
export function remapBatchMovedAddress(
  address: readonly number[],
  sources: readonly (readonly number[])[],
  destinations: readonly (readonly number[])[],
): number[] {
  for (const [index, source] of sources.entries()) {
    const destination = destinations[index];
    if (destination && startsWith(address, source)) {
      return [...destination, ...address.slice(source.length)];
    }
  }
  const current = [...address];
  for (const source of sources.toReversed()) shiftSibling(current, source, -1);
  for (const destination of destinations) shiftSibling(current, destination, 1);
  return current;
}

function shiftSibling(address: number[], pivot: readonly number[], shift: -1 | 1): void {
  const depth = pivot.length - 1;
  const index = address[depth];
  const boundary = pivot[depth];
  if (
    index === undefined ||
    boundary === undefined ||
    !startsWith(address, pivot.slice(0, depth))
  ) {
    return;
  }
  if (index > boundary || (shift === 1 && index === boundary)) address[depth] = index + shift;
}
