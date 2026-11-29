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

/** Maps an old address through a removal and an insertion at the final address. */
export function remapMovedAddress(
  address: readonly number[],
  source: readonly number[],
  destination: readonly number[],
): number[] {
  if (startsWith(address, source)) return [...destination, ...address.slice(source.length)];
  const current = [...address];
  shiftSibling(current, source, -1);
  shiftSibling(current, destination, 1);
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
