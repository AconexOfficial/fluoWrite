<script lang="ts">
  import { chapterName, type ManuscriptBlock } from "./manuscript";
  import { localization } from "$lib/shared/i18n/localization.svelte";

  let {
    blocks,
    selected,
    busy,
    select,
    exportChanges,
    setExport,
  }: {
    blocks: ManuscriptBlock[];
    selected?: string | undefined;
    busy: boolean;
    select: (path: string) => void;
    exportChanges: ReadonlyMap<string, boolean>;
    setExport: (path: string, original: boolean, include: boolean) => void;
  } = $props();
</script>

{#snippet outline(children: ManuscriptBlock[])}
  <ul class="space-y-0.5">
    {#each children as block, index (block.type === "markdown" ? block.path : index)}
      <li>
        {#if block.type === "group"}
          <details open>
            <summary class="cursor-pointer rounded px-2 py-1 text-sm hover:bg-sidebar-accent">
              {block.title}
            </summary>
            <div class="border-l border-sidebar-border pl-2">
              {@render outline(block.children)}
            </div>
          </details>
        {:else}
          <div
            class="flex items-center gap-1 rounded pr-2 hover:bg-sidebar-accent data-selected:bg-sidebar-accent"
            data-selected={selected === block.path ? "" : undefined}
          >
            <button
              type="button"
              disabled={busy}
              aria-current={selected === block.path ? "true" : undefined}
              title={block.path}
              class="min-w-0 flex-1 truncate rounded px-2 py-1 text-left text-sm"
              onclick={() => {
                select(block.path);
              }}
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

{@render outline(blocks)}
