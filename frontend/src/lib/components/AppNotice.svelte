<script lang="ts">
  import { onDestroy } from "svelte";
  import { fly } from "svelte/transition";
  import StatusMessage from "./StatusMessage.svelte";
  import type { StatusCategory } from "./status-category";

  let notice = $state<{ category: StatusCategory; text: string }>();
  let timeout: ReturnType<typeof setTimeout> | undefined;

  /** Shows a notice, replacing any current one and restarting its timeout. */
  export function show(category: StatusCategory, text: string): void {
    clearTimeout(timeout);
    notice = { category, text };
    timeout = setTimeout(() => {
      notice = undefined;
    }, 4000);
  }

  function slide(node: HTMLElement): ReturnType<typeof fly> {
    const reducedMotion = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    return fly(node, { x: 24, duration: reducedMotion ? 0 : 180 });
  }

  onDestroy(() => {
    clearTimeout(timeout);
  });
</script>

<div
  role="status"
  aria-atomic="true"
  class="pointer-events-none fixed right-4 bottom-10 z-50 max-w-[min(24rem,calc(100vw-2rem))]"
>
  {#if notice}
    <div class="rounded-md border bg-popover px-3 py-2 text-sm shadow-md" transition:slide>
      <StatusMessage category={notice.category} text={notice.text} />
    </div>
  {/if}
</div>
