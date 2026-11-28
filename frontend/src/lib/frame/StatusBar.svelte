<script lang="ts">
  import type { Snippet } from "svelte";
  import { localization } from "$lib/shared/i18n/localization.svelte";
  import { cn } from "$lib/utils.js";
  import { FRAME_DEFAULTS } from "./types";

  interface Props {
    heightPx?: number;
    leading?: Snippet | undefined;
    center?: Snippet | undefined;
    trailing?: Snippet | undefined;
    children?: Snippet | undefined;
    class?: string | undefined;
  }

  let {
    heightPx = FRAME_DEFAULTS.statusBarHeight,
    leading,
    center,
    trailing,
    children,
    class: className,
  }: Props = $props();
</script>

<footer
  aria-label={localization.t("shell.statusBar")}
  style:height="{heightPx}px"
  class={cn(
    "flex shrink-0 items-center justify-between gap-3 border-t border-sidebar-border/60 bg-sidebar px-3 text-xs text-muted-foreground",
    className,
  )}
>
  {#if children}
    {@render children()}
  {:else}
    <div class="flex min-w-0 items-center gap-2">
      {@render leading?.()}
    </div>
    <div class="flex min-w-0 items-center justify-center gap-2 truncate">
      {@render center?.()}
    </div>
    <div class="flex min-w-0 items-center gap-2">
      {@render trailing?.()}
    </div>
  {/if}
</footer>
