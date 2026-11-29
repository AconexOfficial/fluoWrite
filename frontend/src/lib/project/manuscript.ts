import type { Block, Manifest } from "../../../bindings/fluowrite/backend/internal/project/models";

export type ManuscriptBlock =
  | { type: "group"; title: string; children: ManuscriptBlock[] }
  | { type: "markdown"; path: string; export: boolean };

export type ProjectManifest = Omit<Manifest, "manuscript"> & {
  manuscript: ManuscriptBlock[];
};

export function deserializeManifest(manifest: Manifest): ProjectManifest {
  return { ...manifest, manuscript: (manifest.manuscript ?? []).map(deserializeBlock) };
}

function deserializeBlock(block: Block): ManuscriptBlock {
  if (block.type === "group" && block.title) {
    return {
      type: "group",
      title: block.title,
      children: (block.children ?? []).map(deserializeBlock),
    };
  }
  if (block.type === "markdown" && block.path && typeof block.export === "boolean") {
    return { type: "markdown", path: block.path, export: block.export };
  }
  throw new Error("Invalid manuscript block");
}

export function chapterName(path: string): string {
  return (path.split("/").at(-1) ?? path).replace(/\.md$/i, "");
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
): number[] {
  if (!selected?.length) return [blocks.length];
  const block = blockAt(blocks, selected);
  if (block?.type === "group") return [...selected, block.children.length];
  const index = selected.at(-1) ?? 0;
  return [...selected.slice(0, -1), index + 1];
}
