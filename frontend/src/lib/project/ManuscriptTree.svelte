<script lang="ts">
  import ChevronRightIcon from "@lucide/svelte/icons/chevron-right";
  import { SvelteSet } from "svelte/reactivity";
  import { chapterName, type ManuscriptBlock } from "./manuscript";
  import { localization } from "$lib/shared/i18n/localization.svelte";

  let {
    blocks,
    selected,
    activePath,
    busy,
    select,
    exportChanges,
    setExport,
  }: {
    blocks: ManuscriptBlock[];
    selected: readonly number[] | undefined;
    activePath: string | undefined;
    busy: boolean;
    select: (address: number[] | undefined, path?: string) => void;
    exportChanges: ReadonlyMap<string, boolean>;
    setExport: (path: string, original: boolean, include: boolean) => void;
  } = $props();

  const collapsed = new SvelteSet<string>();

  function clearSelection(event: KeyboardEvent): void {
    if (event.key === "Escape") select(undefined);
  }
</script>

{#snippet outline(children: ManuscriptBlock[], parent: number[])}
  <ul class="space-y-0.5">
    {#each children as block, index (block.type === "markdown" ? block.path : index)}
      {@const address = [...parent, index]}
      {@const key = address.join(".")}
      {@const isSelected = selected?.join(".") === key}
      <li>
        {#if block.type === "group"}
          {@const expanded = !collapsed.has(key)}
          <div
            class="flex items-center rounded hover:bg-sidebar-accent data-selected:bg-sidebar-accent"
            data-selected={isSelected ? "" : undefined}
          >
            <button
              type="button"
              disabled={busy}
              aria-label={block.title}
              aria-expanded={expanded}
              class="group flex size-7 shrink-0 items-center justify-center rounded"
              onclick={() => {
                if (expanded) collapsed.add(key);
                else collapsed.delete(key);
              }}
              onkeydown={clearSelection}
            >
              <ChevronRightIcon class="size-4 group-aria-expanded:rotate-90" />
            </button>
            <button
              type="button"
              disabled={busy}
              aria-pressed={isSelected}
              class="min-w-0 flex-1 truncate rounded py-1 pr-2 text-left text-sm"
              onclick={() => {
                select(address);
              }}
              onkeydown={clearSelection}
            >
              {block.title}
            </button>
          </div>
          {#if expanded && block.children.length > 0}
            <div class="ml-3 border-l border-sidebar-border pl-2">
              {@render outline(block.children, address)}
            </div>
          {/if}
        {:else}
          <div
            class="flex items-center gap-1 rounded pr-2 hover:bg-sidebar-accent data-selected:bg-sidebar-accent"
            data-selected={isSelected ? "" : undefined}
          >
            <button
              type="button"
              disabled={busy}
              aria-current={activePath === block.path ? "true" : undefined}
              aria-pressed={isSelected}
              title={block.path}
              class="min-w-0 flex-1 truncate rounded px-2 py-1 text-left text-sm"
              onclick={() => {
                select(address, block.path);
              }}
              onkeydown={clearSelection}
            >
              {chapterName(block.path)}
            </button>
            <input
              type="checkbox"
              class="shrink-0"
              title={localization.t("project.export", { chapter: chapterName(block.path) })}
              aria-label={localization.t("project.export", { chapter: chapterName(block.path) })}
              disabled={busy}
              checked={exportChanges.get(block.path) ?? block.export}
              onkeydown={clearSelection}
              onchange={(event) => {
                setExport(block.path, block.export, event.currentTarget.checked);
              }}
            />
          </div>
        {/if}
      </li>
    {/each}
  </ul>
{/snippet}

{@render outline(blocks, [])}
