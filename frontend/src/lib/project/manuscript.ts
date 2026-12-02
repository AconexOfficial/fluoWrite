import type { Block, Manifest } from "../../../bindings/fluowrite/backend/internal/project/models";

export type ManuscriptBlock =
  | { type: "group"; id: string; title: string; children: ManuscriptBlock[] }
  | { type: "markdown"; id: string; title?: string; path: string; export: boolean };

export type ProjectManifest = Omit<Manifest, "manuscript"> & {
  manuscript: ManuscriptBlock[];
};

export function deserializeManifest(manifest: Manifest): ProjectManifest {
  return { ...manifest, manuscript: (manifest.manuscript ?? []).map(deserializeBlock) };
}

function deserializeBlock(block: Block): ManuscriptBlock {
  if (!block.id) throw new Error("Invalid manuscript block");
  if (block.type === "group" && block.title) {
    return {
      type: "group",
      id: block.id,
      title: block.title,
      children: (block.children ?? []).map(deserializeBlock),
    };
  }
  if (block.type === "markdown" && block.path && typeof block.export === "boolean") {
    return {
      type: "markdown",
      id: block.id,
      ...(block.title ? { title: block.title } : {}),
      path: block.path,
      export: block.export,
    };
  }
  throw new Error("Invalid manuscript block");
}

export function chapterName(path: string): string {
  return (path.split("/").at(-1) ?? path).replace(/\.md$/i, "");
}

/**
 * Returns the stored display name, or the filename fallback when a Text title
 * is omitted. A stored single space is an explicitly blank name.
 */
export function blockName(block: ManuscriptBlock): string {
  if (block.type === "group") return block.title;
  return block.title ?? chapterName(block.path);
}

/** Returns the display name of the Text at path, or undefined when it is not listed. */
export function blockNameForPath(
  blocks: readonly ManuscriptBlock[],
  path: string,
): string | undefined {
  for (const block of blocks) {
    if (block.type === "markdown") {
      if (block.path === path) return blockName(block);
      continue;
    }
    const nested = blockNameForPath(block.children, path);
    if (nested !== undefined) return nested;
  }
  return undefined;
}

export function firstChapter(blocks: readonly ManuscriptBlock[]): string | undefined {
  for (const block of blocks) {
    if (block.type === "markdown") return block.path;
    const chapter = firstChapter(block.children);
    if (chapter !== undefined) return chapter;
  }
  return undefined;
}

export function blockAt(
  blocks: readonly ManuscriptBlock[],
  address: readonly number[],
): ManuscriptBlock | undefined {
  const [index, ...rest] = address;
  const block = index === undefined ? undefined : blocks[index];
  if (rest.length === 0) return block;
  return block?.type === "group" ? blockAt(block.children, rest) : undefined;
}

export function nextBlockAddress(
  blocks: readonly ManuscriptBlock[],
  selected: readonly number[] | undefined,
  after = false,
): number[] {
  if (!selected?.length) return [blocks.length];
  const block = blockAt(blocks, selected);
  if (!after && block?.type === "group") return [...selected, block.children.length];
  const index = selected.at(-1) ?? 0;
  return [...selected.slice(0, -1), index + 1];
}

export interface GroupSpan {
  address: number[];
  indices: number[];
}

/**
 * An inline initial-naming draft for a new Text or Group. Insertion drafts keep
 * the captured anchor and after flag; Group Selection drafts keep the selected
 * addresses and span used to render and submit the wrapper.
 */
export interface CreationDraft {
  kind: "text" | "group";
  address: number[];
  title: string;
  anchor?: number[];
  after?: boolean;
  span?: GroupSpan;
  addresses?: number[][];
}

/** Finds the selected siblings in reading order, ignoring covered descendants. */
export function groupSpan(selected: readonly number[][]): GroupSpan | undefined {
  const keys = new Set(selected.map((address) => address.join(".")));
  const roots = selected.filter(
    (address) =>
      !address.slice(1).some((_, depth) => keys.has(address.slice(0, depth + 1).join("."))),
  );
  roots.sort((a, b) => (a.at(-1) ?? 0) - (b.at(-1) ?? 0));
  const address = roots[0];
  const start = address?.at(-1);
  if (start === undefined || address === undefined) return undefined;
  const parent = address.slice(0, -1);
  const siblings = roots.every(
    (row) => row.length === address.length && parent.every((index, depth) => row[depth] === index),
  );
  return siblings ? { address, indices: roots.map((row) => row.at(-1) ?? start) } : undefined;
}

/**
 * Maps collapsed Group keys when siblings are inserted at start under parent.
 * Keys before the insertion point and in other branches keep their address, so
 * a batch insertion reveals the new blocks without expanding unrelated Groups.
 */
export function shiftCollapsedKeys(
  keys: Iterable<string>,
  parent: readonly number[],
  start: number,
  count: number,
): string[] {
  return Array.from(keys, (key) => {
    const address = key.split(".").map(Number);
    const index = address[parent.length];
    if (index === undefined || !Number.isInteger(index) || index < start) return key;
    if (!parent.every((part, depth) => address[depth] === part)) return key;
    address[parent.length] = index + count;
    return address.join(".");
  });
}

/** Returns the last selected address in reading order at the shallowest selected depth. */
export function insertionAnchorFor(selected: readonly number[][]): number[] | undefined {
  return selected.reduce<number[] | undefined>((anchor, row) => {
    if (!anchor || row.length < anchor.length) return row;
    if (row.length > anchor.length) return anchor;
    const depth = row.findIndex((index, level) => index !== anchor[level]);
    return depth !== -1 && (row[depth] ?? 0) > (anchor[depth] ?? 0) ? row : anchor;
  }, undefined);
}
