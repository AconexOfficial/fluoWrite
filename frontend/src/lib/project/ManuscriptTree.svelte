<script lang="ts">
  import { chapterName, type ManuscriptBlock } from "./manuscript";
  let {
    blocks,
    selected,
    busy,
    select,
  }: {
    blocks: ManuscriptBlock[];
    selected?: string | undefined;
    busy: boolean;
    select: (path: string) => void;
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
          <div class="flex items-center gap-1 pr-2">
            <button
              type="button"
              disabled={busy}
              aria-current={selected === block.path ? "true" : undefined}
              title={block.path}
              class="block w-full truncate rounded px-2 py-1 text-left text-sm hover:bg-sidebar-accent aria-[current=true]:bg-sidebar-accent"
              onclick={() => {
                select(block.path);
              }}
            >
              {chapterName(block.path)}
            </button>
          </div>
        {/if}
      </li>
    {/each}
  </ul>
{/snippet}

{@render outline(blocks)}
