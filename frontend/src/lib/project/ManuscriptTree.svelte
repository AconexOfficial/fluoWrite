<script lang="ts">
  import ChevronRightIcon from "@lucide/svelte/icons/chevron-right";
  import FileTextIcon from "@lucide/svelte/icons/file-text";
  import FolderIcon from "@lucide/svelte/icons/folder";
  import TriangleAlertIcon from "@lucide/svelte/icons/triangle-alert";
  import { tick } from "svelte";
  import { SvelteSet } from "svelte/reactivity";
  import {
    blockAt,
    chapterName,
    type GroupDraft,
    type GroupSpan,
    type ManuscriptBlock,
  } from "./manuscript";
  import { localization } from "$lib/shared/i18n/localization.svelte";
  import { dragMoveSources, keyboardMove, type ManuscriptMove } from "./manuscript-move";
  import { boundaryMove, outsideSource } from "./manuscript-drop";

  let {
    blocks,
    selected,
    activePath,
    busy,
    groupDraft,
    editGroup,
    submitGroup,
    cancelGroup,
    openText,
    moveBlock,
    explainBlockedMove,
    deleteSelection,
    selectMany,
    exportChanges,
    setExport,
  }: {
    blocks: ManuscriptBlock[];
    selected: number[][];
    activePath: string | undefined;
    busy: boolean;
    groupDraft: GroupDraft | undefined;
    editGroup: (title: string) => void;
    submitGroup: () => void;
    cancelGroup: () => void;
    openText: (path: string) => void;
    moveBlock: (move: ManuscriptMove, reveal: boolean, sources: number[][]) => void;
    explainBlockedMove: () => void;
    deleteSelection: () => void;
    selectMany: (addresses: number[][]) => void;
    exportChanges: ReadonlyMap<string, boolean>;
    setExport: (path: string, original: boolean, include: boolean) => void;
  } = $props();

  const collapsed = new SvelteSet<string>();
  const rowsLocked = $derived(busy || groupDraft !== undefined);
  const selectedKeys = $derived(new Set(selected.map((address) => address.join("."))));
  const visible = $derived(visibleAddresses(blocks, []));
  const firstVisibleKey = $derived(visible[0]?.join("."));
  const lastVisibleKey = $derived(visible.at(-1)?.join("."));
  const indentationEdges = $derived(
    Object.fromEntries(
      visible.map((address, index) => {
        const previous = visible[index - 1];
        const next = visible[index + 1];
        return [
          address.join("."),
          {
            top: previous !== undefined && previous.length > address.length,
            bottom: next !== undefined && next.length > address.length,
          },
        ];
      }),
    ),
  );
  let outlineRoot = $state<HTMLDivElement>();
  let rangeAnchor: string | undefined;
  let highlighted = $state<string>();
  let lastHighlighted: string | undefined;
  let dragSources: number[][] | undefined;
  let blockedDrag = $state(false);
  let dropPreview = $state<{ move: ManuscriptMove; top: number }>();

  function startDrag(event: DragEvent): void {
    const key = rowKey(event.target);
    if (rowsLocked || key === undefined || !event.dataTransfer) {
      event.preventDefault();
      return;
    }
    dragSources = dragMoveSources(key.split(".").map(Number), selected);
    blockedDrag = dragSources === undefined;
    event.dataTransfer.effectAllowed = "move";
    event.dataTransfer.setData("application/x-fluowrite-manuscript", key);
    if (selectedKeys.has(key) && selected.length > 1) setSelectionDragImage(event.dataTransfer);
  }

  function setSelectionDragImage(transfer: DataTransfer): void {
    const preview = document.createElement("div");
    preview.setAttribute("aria-hidden", "true");
    preview.className =
      "pointer-events-none fixed top-0 right-full w-max max-w-64 rounded-md border bg-popover px-3 py-2 text-sm text-popover-foreground shadow-md";
    const ordered = selected.toSorted((left, right) =>
      left.join(".").localeCompare(right.join("."), undefined, { numeric: true }),
    );
    const baseDepth = Math.min(...ordered.map((address) => address.length));
    for (const address of ordered) {
      const block = blockAt(blocks, address);
      if (!block) continue;
      const row = document.createElement("div");
      row.className = "truncate";
      row.style.paddingInlineStart = `${String((address.length - baseDepth) * 0.75)}rem`;
      row.textContent = block.type === "group" ? block.title : chapterName(block.path);
      preview.append(row);
    }
    document.body.append(preview);
    transfer.setDragImage(preview, 12, 12);
    requestAnimationFrame(() => {
      preview.remove();
    });
  }

  function endDrag(): void {
    dragSources = undefined;
    blockedDrag = false;
    dropPreview = undefined;
  }

  function previewDrop(event: DragEvent): void {
    dropPreview = undefined;
    if (!outlineRoot || rowsLocked) return;
    if (blockedDrag) {
      // Receive the drop so we can explain why no move was performed.
      event.preventDefault();
      if (event.dataTransfer) event.dataTransfer.dropEffect = "move";
      return;
    }
    const dragSource = dragSources?.[0];
    if (!dragSources || !dragSource) return;
    const row = event.target instanceof Element ? event.target.closest("[data-row-address]") : null;
    const key = rowKey(row);
    const index = visible.findIndex((address) => address.join(".") === key);
    const address = visible[index];
    if (!row || !address) return;
    const rect = row.getBoundingClientRect();
    const root = outlineRoot.getBoundingClientRect();
    const fraction = (event.clientY - rect.top) / rect.height;
    const block = blockAt(blocks, address);
    let move: ManuscriptMove | undefined;
    let top = rect.top;
    if (block?.type === "group" && fraction >= 0.25 && fraction <= 0.75) {
      move = { source: dragSource, target: address, position: "inside" };
    } else if (fraction < 0.5) {
      move = { source: dragSource, target: address, position: "before" };
    } else {
      const indent = parseFloat(getComputedStyle(document.documentElement).fontSize) * 1.3125;
      const depth = Math.floor((event.clientX - root.left) / indent) + 1;
      move = boundaryMove(dragSource, address, visible[index + 1], depth);
      top = rect.bottom;
    }
    if (!move) return;
    const destination = move;
    if (dragSources.some((source) => !outsideSource({ ...destination, source }))) return;
    event.preventDefault();
    if (event.dataTransfer) event.dataTransfer.dropEffect = "move";
    dropPreview = { move, top: top - root.top };
  }

  function dropBlock(event: DragEvent): void {
    if (blockedDrag) {
      event.preventDefault();
      endDrag();
      explainBlockedMove();
      return;
    }
    previewDrop(event);
    const move = dropPreview?.move;
    const sources = dragSources;
    endDrag();
    if (move && sources) moveBlock(move, false, sources);
  }

  function highlight(key: string): void {
    highlighted = key;
    lastHighlighted = key;
  }

  function handlePointerMove(event: PointerEvent): void {
    if (!(event.target instanceof Element)) return;
    const key = rowKey(event.target);
    if (key !== undefined) highlight(key);
    else highlighted = undefined;
  }

  function rowKey(target: EventTarget | null): string | undefined {
    return target instanceof Element
      ? (target.closest("[data-row-address]")?.getAttribute("data-row-address") ?? undefined)
      : undefined;
  }

  function navigationIndex(): number {
    let key = highlighted ?? lastHighlighted;
    while (key !== undefined) {
      const index = visible.findIndex((row) => row.join(".") === key);
      if (index !== -1) return index;
      const separator = key.lastIndexOf(".");
      key = separator === -1 ? undefined : key.slice(0, separator);
    }
    return -1;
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

  function activateRow(event: MouseEvent | KeyboardEvent, address: number[]): void {
    if (event instanceof MouseEvent && event.detail > 1) return;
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
      selectMany(selected.length === 1 && selectedKeys.has(key) ? [] : [address]);
    }
  }

  function clearSelection(): void {
    rangeAnchor = undefined;
    selectMany([]);
  }

  function handlePanelClick(event: MouseEvent): void {
    if (rowsLocked || !outlineRoot) return;
    if (event.target === outlineRoot || event.target === outlineRoot.parentElement) {
      clearSelection();
      outlineRoot.focus();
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

  export function revealGrouping({ address, indices }: GroupSpan): void {
    rangeAnchor = undefined;
    const parent = address.slice(0, -1);
    const start = address.at(-1) ?? 0;
    const shifted: string[] = [];
    for (const key of collapsed) {
      const current = key.split(".").map(Number);
      const index = current[parent.length];
      if (index === undefined || index < start) continue;
      if (!parent.every((part, depth) => current[depth] === part)) continue;
      collapsed.delete(key);
      const offset = indices.findIndex((selectedIndex) => selectedIndex >= index);
      if (offset !== -1 && indices[offset] === index) {
        shifted.push([...address, offset, ...current.slice(address.length)].join("."));
      } else {
        current[parent.length] = index - (offset === -1 ? indices.length : offset) + 1;
        shifted.push(current.join("."));
      }
    }
    for (const key of shifted) collapsed.add(key);
    expandParent(address);
  }

  function focusGroupInput(input: HTMLInputElement): void {
    requestAnimationFrame(() => {
      if (input.isConnected) input.focus();
    });
  }

  export function revealMove(
    remapAddress: (address: number[]) => number[] | undefined,
    reveal: number[] | undefined,
  ): void {
    const remap = (key: string): string | undefined =>
      remapAddress(key.split(".").map(Number))?.join(".");
    const keys = Array.from(collapsed, remap);
    collapsed.clear();
    for (const key of keys) {
      if (key !== undefined) collapsed.add(key);
    }
    if (rangeAnchor !== undefined) rangeAnchor = remap(rangeAnchor);
    if (lastHighlighted !== undefined) lastHighlighted = remap(lastHighlighted);
    if (highlighted !== undefined) highlighted = remap(highlighted);
    if (reveal) {
      expandParent(reveal);
      if (outlineRoot?.contains(document.activeElement)) showRow(reveal);
    }
  }

  function toggleGroup(key: string, expanded: boolean): void {
    if (!expanded) {
      collapsed.delete(key);
      return;
    }
    collapsed.add(key);
  }

  function navigate(event: KeyboardEvent): void {
    if (!(event.target instanceof Node) || !outlineRoot?.contains(event.target)) return;
    if (rowsLocked || event.isComposing || event.defaultPrevented) return;
    if (event.key === "Escape") {
      clearSelection();
      return;
    }
    if (event.altKey) return;
    if (event.key === "Delete" && !event.ctrlKey && !event.metaKey && !event.shiftKey) {
      if (selected.length === 0 || event.repeat) return;
      if (
        event.target instanceof Element &&
        event.target.closest("input, textarea, [contenteditable]")
      )
        return;
      event.preventDefault();
      deleteSelection();
      return;
    }
    const index = navigationIndex();
    const current = visible[index];
    if (event.key === " " || event.key === "Enter") {
      const control =
        event.target instanceof Element && event.target.closest("input, [aria-expanded]");
      if (control || !current) return;
      event.preventDefault();
      if (event.repeat) return;
      if (event.key === " " || event.ctrlKey || event.metaKey || event.shiftKey) {
        activateRow(event, current);
      } else {
        const block = blockAt(blocks, current);
        if (block?.type === "markdown") openText(block.path);
      }
      return;
    }
    if (!event.key.startsWith("Arrow")) return;
    if (event.ctrlKey || event.metaKey) {
      if (event.shiftKey) return;
      event.preventDefault();
      if (!current || event.repeat) return;
      const move = keyboardMove(blocks, current, event.key);
      if (move) {
        outlineRoot.focus({ preventScroll: true });
        moveBlock(move, true, [move.source]);
      }
      return;
    }
    let next = current;
    switch (event.key) {
      case "ArrowUp":
      case "ArrowDown": {
        const up = event.key === "ArrowUp";
        if (!current) {
          next = blocks.length ? [up ? blocks.length - 1 : 0] : undefined;
          break;
        }
        const sibling = [...current.slice(0, -1), (current.at(-1) ?? 0) + (up ? -1 : 1)];
        if (blockAt(blocks, sibling)) next = sibling;
        break;
      }
      case "ArrowLeft":
        if (current && current.length > 1) next = current.slice(0, -1);
        break;
      case "ArrowRight": {
        if (!current) break;
        const block = blockAt(blocks, current);
        if (block?.type === "group") {
          collapsed.delete(current.join("."));
          if (block.children.length) next = [...current, 0];
        }
        break;
      }
    }
    event.preventDefault();
    if (!next) return;
    outlineRoot.focus({ preventScroll: true });
    showRow(next);
  }

  function showRow(address: number[]): void {
    const key = address.join(".");
    highlight(key);
    void tick().then(() => {
      outlineRoot
        ?.querySelector(`[data-row-address="${key}"]`)
        ?.scrollIntoView({ block: "nearest" });
    });
  }

  function handleSelectAll(event: KeyboardEvent): void {
    if (
      rowsLocked ||
      event.defaultPrevented ||
      event.isComposing ||
      !(event.ctrlKey || event.metaKey) ||
      event.altKey ||
      event.key.toLowerCase() !== "a"
    )
      return;
    const panel = outlineRoot?.closest("aside");
    if (!panel?.matches(":hover, :focus-within")) return;
    event.preventDefault();
    event.stopPropagation();
    rangeAnchor = undefined;
    selectMany(visible);
  }
</script>

<svelte:window onkeydowncapture={handleSelectAll} onkeydown={navigate} onclick={handlePanelClick} />

{#snippet groupInput()}
  {#if groupDraft}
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
          submitGroup();
        }
      }}
    />
  {/if}
{/snippet}

{#snippet outline(children: ManuscriptBlock[], parent: number[])}
  {@const draftKey = groupDraft?.address.join(".")}
  {@const span = groupDraft?.span}
  {@const start =
    span?.address.slice(0, -1).join(".") === parent.join(".") ? span.address.at(-1) : undefined}
  {@const groupedIndices = new Set(start === undefined ? [] : span?.indices)}
  <ul>
    {#each children as block, index (block.type === "markdown" ? block.path : index)}
      {@const address = [...parent, index]}
      {@const key = address.join(".")}
      {#if span && groupedIndices.has(index)}
        {#if index === start}
          <li>
            {@render groupInput()}
            <ul class="ml-3 border-l border-sidebar-border pl-2">
              {#each span.indices as childIndex (childIndex)}
                {@const child = children[childIndex]}
                {#if child}
                  {@render row(child, [...parent, childIndex])}
                {/if}
              {/each}
            </ul>
          </li>
        {/if}
      {:else}
        {#if !span && draftKey === key}
          <li>{@render groupInput()}</li>
        {/if}
        {@render row(block, address)}
      {/if}
    {/each}
    {#if !span && draftKey === [...parent, children.length].join(".")}
      <li>{@render groupInput()}</li>
    {/if}
  </ul>
{/snippet}

{#snippet row(block: ManuscriptBlock, address: number[])}
  {@const key = address.join(".")}
  {@const isSelected = selectedKeys.has(key)}
  <li>
    {#if block.type === "group"}
      {@const expanded = !collapsed.has(key)}
      <div
        class="flex items-center data-drop-group:ring-2 data-drop-group:ring-sidebar-ring data-drop-group:ring-inset data-highlighted:bg-sidebar-accent/40 data-selected:bg-sidebar-accent"
        class:rounded-t={key === firstVisibleKey}
        class:rounded-b={key === lastVisibleKey}
        class:rounded-tl={indentationEdges[key]?.top}
        class:rounded-bl={indentationEdges[key]?.bottom}
        data-selected={isSelected ? "" : undefined}
        data-row-address={key}
        draggable={!rowsLocked}
        data-drop-group={dropPreview?.move.position === "inside" &&
        dropPreview.move.target.join(".") === key
          ? ""
          : undefined}
        data-highlighted={highlighted === key ? "" : undefined}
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
        >
          <ChevronRightIcon class="size-4 group-aria-expanded:rotate-90" />
        </button>
        <button
          type="button"
          disabled={rowsLocked}
          aria-pressed={isSelected}
          class="flex min-w-0 flex-1 items-center gap-1.5 rounded py-1 pr-2 text-left text-sm"
          onclick={(event) => {
            activateRow(event, address);
          }}
        >
          <FolderIcon aria-hidden="true" class="size-4 shrink-0" />
          <span class="min-w-0 truncate">{block.title}</span>
        </button>
      </div>
      {#if expanded && (block.children.length > 0 || (!groupDraft?.span && groupDraft?.address.join(".") === `${key}.0`))}
        <div class="ml-3 border-l border-sidebar-border pl-2">
          {@render outline(block.children, address)}
        </div>
      {/if}
    {:else}
      <div
        class="flex items-center gap-1 pr-2 pl-7 data-highlighted:bg-sidebar-accent/40 data-selected:bg-sidebar-accent data-open:ring-1 data-open:ring-sidebar-ring data-open:ring-inset"
        class:rounded-t={key === firstVisibleKey}
        class:rounded-b={key === lastVisibleKey}
        class:rounded-tl={indentationEdges[key]?.top}
        class:rounded-bl={indentationEdges[key]?.bottom}
        data-open={activePath === block.path ? "" : undefined}
        data-selected={isSelected ? "" : undefined}
        data-row-address={key}
        draggable={!rowsLocked}
        data-highlighted={highlighted === key ? "" : undefined}
      >
        <button
          type="button"
          disabled={rowsLocked}
          aria-current={activePath === block.path ? "true" : undefined}
          aria-pressed={isSelected}
          title={block.path}
          class="flex min-w-0 flex-1 items-center gap-1.5 rounded py-1 text-left text-sm aria-current:font-semibold"
          onclick={(event) => {
            activateRow(event, address);
          }}
          ondblclick={(event) => {
            if (!event.ctrlKey && !event.metaKey && !event.shiftKey) openText(block.path);
          }}
        >
          <FileTextIcon aria-hidden="true" class="size-4 shrink-0" />
          <span class="min-w-0 truncate">{chapterName(block.path)}</span>
        </button>
        <input
          type="checkbox"
          class="shrink-0"
          title={localization.t("project.export", { chapter: chapterName(block.path) })}
          aria-label={localization.t("project.export", { chapter: chapterName(block.path) })}
          disabled={rowsLocked}
          checked={exportChanges.get(block.path) ?? block.export}
          onchange={(event) => {
            setExport(block.path, block.export, event.currentTarget.checked);
          }}
        />
      </div>
    {/if}
  </li>
{/snippet}

<div
  role="group"
  aria-label={localization.t("shell.manuscript")}
  tabindex="-1"
  class="relative min-h-full"
  bind:this={outlineRoot}
  ondragstart={startDrag}
  ondragend={endDrag}
  ondragover={previewDrop}
  ondragleave={(event) => {
    if (!(event.relatedTarget instanceof Node) || !outlineRoot?.contains(event.relatedTarget)) {
      dropPreview = undefined;
    }
  }}
  ondrop={dropBlock}
  onpointermove={handlePointerMove}
  onpointerleave={() => (highlighted = undefined)}
  onfocusin={(event) => {
    const key = rowKey(event.target);
    if (key !== undefined) highlight(key);
  }}
  onfocusout={(event) => {
    if (!(event.relatedTarget instanceof Node) || !outlineRoot?.contains(event.relatedTarget)) {
      highlighted = undefined;
    }
  }}
>
  {#if blockedDrag}
    <div aria-hidden="true" class="pointer-events-none sticky top-1/2 z-10 flex h-0 justify-center">
      <TriangleAlertIcon
        class="size-14 shrink-0 -translate-y-1/2 text-amber-700 dark:text-amber-400"
      />
    </div>
  {/if}
  <div class={blockedDrag ? "opacity-50 blur-[1px] grayscale" : undefined}>
    {@render outline(blocks, [])}
  </div>
  {#if dropPreview && dropPreview.move.position !== "inside"}
    <div
      aria-hidden="true"
      class="pointer-events-none absolute right-0 z-10 h-0.5 -translate-y-1/2 bg-sidebar-ring"
      style:top={`${String(dropPreview.top)}px`}
      style:left={`${String((dropPreview.move.target.length - 1) * 1.3125)}rem`}
    ></div>
  {/if}
</div>
