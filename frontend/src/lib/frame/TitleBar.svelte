<script lang="ts">
  import CopyIcon from "@lucide/svelte/icons/copy";
  import MinusIcon from "@lucide/svelte/icons/minus";
  import SquareIcon from "@lucide/svelte/icons/square";
  import XIcon from "@lucide/svelte/icons/x";
  import type { Snippet } from "svelte";
  import { localization } from "$lib/shared/i18n/localization.svelte";
  import { cn } from "$lib/utils.js";
  import { shouldToggleMaximiseOnDoubleClick } from "./title-bar";
  import { FRAME_DEFAULTS, type WindowControlsBridge } from "./types";
  import { createWailsWindowBridge, subscribeWindowMaximised } from "./window-bridge";

  interface Props {
    heightPx?: number;
    bridge?: WindowControlsBridge | undefined;
    fullscreen?: boolean | undefined;
    leading?: Snippet | undefined;
    center?: Snippet | undefined;
    trailing?: Snippet | undefined;
    class?: string | undefined;
  }

  let {
    heightPx = FRAME_DEFAULTS.titleBarHeight,
    bridge,
    fullscreen = false,
    leading,
    center,
    trailing,
    class: className,
  }: Props = $props();

  const resolvedBridge = $derived(bridge ?? createWailsWindowBridge());

  let headerEl: HTMLElement | null = $state(null);
  let maximised = $state(false);
  const isMac = $derived(resolvedBridge.isMac());

  $effect(() => {
    const el = headerEl;
    el?.addEventListener("dblclick", handleDoubleClick);
    const unsubscribeMax = subscribeWindowMaximised((value) => {
      maximised = value;
    }, resolvedBridge);

    return () => {
      el?.removeEventListener("dblclick", handleDoubleClick);
      unsubscribeMax();
    };
  });

  function handleDoubleClick(event: MouseEvent): void {
    const target = event.target instanceof Element ? event.target : null;
    if (!shouldToggleMaximiseOnDoubleClick(target, fullscreen)) {
      return;
    }
    void resolvedBridge.toggleMaximise();
  }
</script>

<header
  bind:this={headerEl}
  aria-label={localization.t("window.titleBar")}
  style:height="{heightPx}px"
  class={cn(
    "wails-drag flex shrink-0 items-center justify-between gap-2 border-b border-sidebar-border/70 bg-sidebar px-2 text-xs text-sidebar-foreground",
    className,
  )}
>
  <div class="flex min-w-0 items-center gap-1.5">
    {#if isMac && !fullscreen}
      <div class="wails-no-drag mr-1 flex items-center gap-1.5 px-1">
        <button
          type="button"
          aria-label={localization.t("window.close")}
          class="size-3 rounded-full bg-red-500/85 transition-opacity hover:opacity-100"
          onclick={() => void resolvedBridge.close()}
        ></button>
        <button
          type="button"
          aria-label={localization.t("window.minimise")}
          class="size-3 rounded-full bg-amber-400/85 transition-opacity hover:opacity-100"
          onclick={() => void resolvedBridge.minimise()}
        ></button>
        <button
          type="button"
          aria-label={localization.t(maximised ? "window.restore" : "window.maximise")}
          class="size-3 rounded-full bg-emerald-500/85 transition-opacity hover:opacity-100"
          onclick={() => void resolvedBridge.toggleMaximise()}
        ></button>
      </div>
    {/if}
    {#if leading}
      <div class="wails-no-drag flex items-center gap-1">
        {@render leading()}
      </div>
    {/if}
  </div>

  <div class="flex min-w-0 flex-1 items-center justify-center truncate">
    {#if center}
      <div class="wails-no-drag flex max-w-full items-center gap-2 truncate">
        {@render center()}
      </div>
    {/if}
  </div>

  <div class="flex min-w-0 items-center gap-1">
    {#if trailing}
      <div class="wails-no-drag flex items-center gap-1">
        {@render trailing()}
      </div>
    {/if}

    {#if !isMac && !fullscreen}
      <div class="wails-no-drag ml-1 flex items-center">
        <button
          type="button"
          aria-label={localization.t("window.minimise")}
          class="inline-flex size-7 items-center justify-center rounded-md text-muted-foreground transition-colors hover:bg-sidebar-accent hover:text-sidebar-accent-foreground"
          onclick={() => void resolvedBridge.minimise()}
        >
          <MinusIcon class="size-3.5" />
        </button>
        <button
          type="button"
          aria-label={localization.t(maximised ? "window.restore" : "window.maximise")}
          class="inline-flex size-7 items-center justify-center rounded-md text-muted-foreground transition-colors hover:bg-sidebar-accent hover:text-sidebar-accent-foreground"
          onclick={() => void resolvedBridge.toggleMaximise()}
        >
          {#if maximised}
            <CopyIcon class="size-3" />
          {:else}
            <SquareIcon class="size-3" />
          {/if}
        </button>
        <button
          type="button"
          aria-label={localization.t("window.close")}
          class="inline-flex size-7 items-center justify-center rounded-md text-muted-foreground transition-colors hover:bg-destructive hover:text-white"
          onclick={() => void resolvedBridge.close()}
        >
          <XIcon class="size-3.5" />
        </button>
      </div>
    {/if}
  </div>
</header>
