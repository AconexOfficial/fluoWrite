<script lang="ts">
  import ChevronRightIcon from "@lucide/svelte/icons/chevron-right";
  import { SvelteMap, SvelteSet } from "svelte/reactivity";
  import { blockAt, chapterName, type ManuscriptBlock } from "./manuscript";
  import { localization } from "$lib/shared/i18n/localization.svelte";

  let {
    blocks,
    selected,
    activePath,
    busy,
    groupDraft,
    editGroup,
    submitGroup,
    cancelGroup,
    select,
    selectMany,
    exportChanges,
    setExport,
  }: {
    blocks: ManuscriptBlock[];
    selected: number[][];
    activePath: string | undefined;
    busy: boolean;
    groupDraft: { address: number[]; title: string } | undefined;
    editGroup: (title: string) => void;
    submitGroup: () => void;
    cancelGroup: () => void;
    select: (address: number[], path?: string) => void;
    selectMany: (addresses: number[][]) => void;
    exportChanges: ReadonlyMap<string, boolean>;
    setExport: (path: string, original: boolean, include: boolean) => void;
  } = $props();

  const collapsed = new SvelteSet<string>();
  const rowsLocked = $derived(busy || groupDraft !== undefined);
  const selectedKeys = $derived(new Set(selected.map((address) => address.join("."))));
  const visible = $derived(visibleAddresses(blocks, []));
  const exportTargets = $derived.by(() => {
    const targets = new SvelteMap<string, boolean>();
    function collect(block: ManuscriptBlock): void {
      if (block.type === "markdown") targets.set(block.path, block.export);
      else block.children.forEach(collect);
    }
    for (const address of selected) {
      const block = blockAt(blocks, address);
      if (block) collect(block);
    }
    return targets;
  });
  const includedCount = $derived.by(() => {
    let count = 0;
    for (const [path, original] of exportTargets) {
      if (exportChanges.get(path) ?? original) count++;
    }
    return count;
  });
  const allIncluded = $derived(exportTargets.size > 0 && includedCount === exportTargets.size);
  let rangeAnchor: string | undefined;

  function toggleBulkExport(): void {
    const include = !allIncluded;
    for (const [path, original] of exportTargets) setExport(path, original, include);
  }

  function visibleAddresses(children: ManuscriptBlock[], parent: number[]): number[][] {
    return children.flatMap((block, index) => {
      const address = [...parent, index];
      if (block.type === "group" && !collapsed.has(address.join("."))) {
        return [address, ...visibleAddresses(block.children, address)];
      }
      return [address];
    });
  }

  function activateRow(event: MouseEvent, address: number[], path?: string): void {
    const key = address.join(".");
    if (event.shiftKey) {
      const anchor = rangeAnchor ?? selected[0]?.join(".");
      const start = visible.findIndex((row) => row.join(".") === anchor);
      const end = visible.findIndex((row) => row.join(".") === key);
      const from = start === -1 ? end : start;
      rangeAnchor = visible[from]?.join(".");
      selectMany(visible.slice(Math.min(from, end), Math.max(from, end) + 1));
    } else if (event.ctrlKey || event.metaKey) {
      rangeAnchor = key;
      selectMany(
        selectedKeys.has(key)
          ? selected.filter((row) => row.join(".") !== key)
          : [...selected, address],
      );
    } else {
      rangeAnchor = undefined;
      select(address, path);
    }
  }

  export function expandParent(address: readonly number[]): void {
    for (let depth = 1; depth < address.length; depth++) {
      collapsed.delete(address.slice(0, depth).join("."));
    }
  }

  export function revealInsertion(address: readonly number[]): void {
    rangeAnchor = undefined;
    const parent = address.slice(0, -1);
    const insertedIndex = address.at(-1) ?? 0;
    const shifted: string[] = [];
    for (const key of collapsed) {
      const current = key.split(".").map(Number);
      const index = current[parent.length];
      if (index === undefined || index < insertedIndex) continue;
      if (!parent.every((part, depth) => current[depth] === part)) continue;
      collapsed.delete(key);
      current[parent.length] = index + 1;
      shifted.push(current.join("."));
    }
    for (const key of shifted) collapsed.add(key);
    expandParent(address);
  }

  function focusGroupInput(input: HTMLInputElement): void {
    requestAnimationFrame(() => {
      if (input.isConnected) input.focus();
    });
  }

  function toggleGroup(key: string, expanded: boolean): void {
    if (!expanded) {
      collapsed.delete(key);
      return;
    }
    collapsed.add(key);
  }

  function handleTreeKey(event: KeyboardEvent): void {
    if (rowsLocked || event.isComposing) return;
    if (event.key === "Escape") {
      rangeAnchor = undefined;
      selectMany([]);
    }
    if ((event.ctrlKey || event.metaKey) && !event.altKey && event.key.toLowerCase() === "a") {
      event.preventDefault();
      rangeAnchor = undefined;
      selectMany(visible);
    }
  }
</script>

{#snippet groupInput()}
  {#if groupDraft}
    <li>
      <input
        type="text"
        aria-label={localization.t("manuscript.groupName")}
        class="w-full min-w-0 rounded bg-background px-2 py-1 text-sm ring-1 ring-ring ring-inset"
        readonly={busy}
        value={groupDraft.title}
        use:focusGroupInput
        oninput={(event) => {
          editGroup(event.currentTarget.value);
        }}
        onkeydown={(event) => {
          if (busy || event.isComposing) return;
          if (event.key === "Escape") {
            event.preventDefault();
            cancelGroup();
          }
          if (event.key === "Enter") {
            event.preventDefault();
            if (groupDraft.title.trim()) submitGroup();
          }
        }}
      />
    </li>
  {/if}
{/snippet}

{#snippet outline(children: ManuscriptBlock[], parent: number[])}
  {@const draftKey = groupDraft?.address.join(".")}
  <ul class="space-y-0.5">
    {#each children as block, index (block.type === "markdown" ? block.path : index)}
      {@const address = [...parent, index]}
      {@const key = address.join(".")}
      {@const isSelected = selectedKeys.has(key)}
      {#if draftKey === key}
        {@render groupInput()}
      {/if}
      <li>
        {#if block.type === "group"}
          {@const expanded = !collapsed.has(key)}
          <div
            class="flex items-center rounded hover:bg-sidebar-accent data-selected:bg-sidebar-accent"
            data-selected={isSelected ? "" : undefined}
          >
            <button
              type="button"
              disabled={rowsLocked}
              aria-label={localization.t("manuscript.toggleGroup", { group: block.title })}
              aria-expanded={expanded}
              class="group flex size-7 shrink-0 items-center justify-center rounded"
              onclick={() => {
                toggleGroup(key, expanded);
              }}
              onkeydown={handleTreeKey}
            >
              <ChevronRightIcon class="size-4 group-aria-expanded:rotate-90" />
            </button>
            <button
              type="button"
              disabled={rowsLocked}
              aria-pressed={isSelected}
              class="min-w-0 flex-1 truncate rounded py-1 pr-2 text-left text-sm"
              onclick={(event) => {
                activateRow(event, address);
              }}
              onkeydown={handleTreeKey}
            >
              {block.title}
            </button>
          </div>
          {#if expanded && (block.children.length > 0 || draftKey === `${key}.0`)}
            <div class="ml-3 border-l border-sidebar-border pl-2">
              {@render outline(block.children, address)}
            </div>
          {/if}
        {:else}
          <div
            class="flex items-center gap-1 rounded pr-2 pl-7 hover:bg-sidebar-accent data-selected:bg-sidebar-accent"
            data-selected={isSelected ? "" : undefined}
          >
            <button
              type="button"
              disabled={rowsLocked}
              aria-current={activePath === block.path ? "true" : undefined}
              aria-pressed={isSelected}
              title={block.path}
              class="min-w-0 flex-1 truncate rounded py-1 text-left text-sm aria-current:font-semibold"
              onclick={(event) => {
                activateRow(event, address, block.path);
              }}
              onkeydown={handleTreeKey}
            >
              {chapterName(block.path)}
            </button>
            <input
              type="checkbox"
              class="shrink-0"
              title={localization.t("project.export", { chapter: chapterName(block.path) })}
              aria-label={localization.t("project.export", { chapter: chapterName(block.path) })}
              disabled={rowsLocked}
              checked={exportChanges.get(block.path) ?? block.export}
              onkeydown={handleTreeKey}
              onchange={(event) => {
                setExport(block.path, block.export, event.currentTarget.checked);
              }}
            />
          </div>
        {/if}
      </li>
    {/each}
    {#if draftKey === [...parent, children.length].join(".")}
      {@render groupInput()}
    {/if}
  </ul>
{/snippet}

<div class="mb-1 flex justify-end px-2">
  <input
    type="checkbox"
    title={localization.t("manuscript.bulkExport")}
    aria-label={localization.t("manuscript.bulkExport")}
    disabled={rowsLocked || exportTargets.size === 0}
    checked={allIncluded}
    indeterminate={includedCount > 0 && !allIncluded}
    onkeydown={handleTreeKey}
    onchange={toggleBulkExport}
  />
</div>
{@render outline(blocks, [])}
