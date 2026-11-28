<script lang="ts">
  import type { Snippet } from "svelte";
  import { localization } from "$lib/shared/i18n/localization.svelte";
  import { cn } from "$lib/utils.js";
  import { FRAME_DEFAULTS } from "./types";

  interface Props {
    open: boolean;
    widthPx?: number;
    headerHeightPx?: number;
    header?: Snippet | undefined;
    children?: Snippet | undefined;
    class?: string | undefined;
  }

  let {
    open,
    widthPx = FRAME_DEFAULTS.rightSidebarWidth,
    headerHeightPx = FRAME_DEFAULTS.sidebarHeaderHeight,
    header,
    children,
    class: className,
  }: Props = $props();
</script>

<aside
  aria-label={localization.t("shell.rightSidebar")}
  aria-hidden={!open}
  style:width={open ? `${String(widthPx)}px` : "0px"}
  class={cn(
    "flex h-full min-h-0 shrink-0 flex-col overflow-hidden bg-sidebar text-sidebar-foreground transition-[width,opacity,visibility] duration-200 ease-out",
    open
      ? "pointer-events-auto visible border-l border-sidebar-border/60 opacity-100"
      : "pointer-events-none invisible opacity-0",
    className,
  )}
>
  <div style:width="{widthPx}px" class="flex h-full min-h-0 flex-col">
    {#if header}
      <div
        style:height="{headerHeightPx}px"
        class="flex shrink-0 items-center border-b border-sidebar-border/60 px-3"
      >
        {@render header()}
      </div>
    {/if}
    <div class="min-h-0 flex-1 overflow-y-auto p-3">
      {@render children?.()}
    </div>
  </div>
</aside>
