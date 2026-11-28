<script lang="ts">
  import type { Snippet } from "svelte";
  import { cn } from "$lib/utils.js";

  interface Props {
    header?: Snippet | undefined;
    children?: Snippet | undefined;
    scrollable?: boolean;
    class?: string | undefined;
  }

  let { header, children, scrollable = true, class: className }: Props = $props();
</script>

<main class={cn("flex min-h-0 min-w-0 flex-1 flex-col p-2", className)}>
  <div
    class="flex min-h-0 flex-1 flex-col overflow-hidden rounded-xl border border-border bg-background text-foreground shadow-xs select-text"
  >
    {#if header}
      <div class="shrink-0 border-b border-border/70 px-4 py-2.5">
        {@render header()}
      </div>
    {/if}
    <div class={cn("min-h-0 flex-1", scrollable ? "overflow-y-auto" : "overflow-hidden")}>
      {@render children?.()}
    </div>
  </div>
</main>
