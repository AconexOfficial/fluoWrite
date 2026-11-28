<script lang="ts">
  import CopyIcon from "@lucide/svelte/icons/copy";
  import MinusIcon from "@lucide/svelte/icons/minus";
  import SquareIcon from "@lucide/svelte/icons/square";
  import XIcon from "@lucide/svelte/icons/x";
  import type { Snippet } from "svelte";
  import { localization } from "$lib/shared/i18n/localization.svelte";
  import { cn } from "$lib/utils.js";
  import { createTitleBarController } from "./titlebar-state.svelte";
  import { FRAME_DEFAULTS, type WindowControlsBridge } from "./types";
  import { createWailsWindowBridge, subscribeWindowMaximised } from "./window-bridge";

  interface Props {
    autoHide?: boolean;
    heightPx?: number;
    bridge?: WindowControlsBridge | undefined;
    leading?: Snippet | undefined;
    center?: Snippet | undefined;
    trailing?: Snippet | undefined;
    class?: string | undefined;
  }

  let {
    autoHide = true,
    heightPx = FRAME_DEFAULTS.titleBarHeight,
    bridge,
    leading,
    center,
    trailing,
    class: className,
  }: Props = $props();

  const resolvedBridge = $derived(bridge ?? createWailsWindowBridge());

  const controller = createTitleBarController({
    isAutoHide: () => autoHide,
    barHeightPx: FRAME_DEFAULTS.titleBarHeight,
    triggerZonePx: FRAME_DEFAULTS.titleBarTriggerZone,
  });

  let headerEl: HTMLElement | null = $state(null);
  let maximised = $state(false);
  const isMac = $derived(resolvedBridge.isMac());

  $effect(() => {
    const onPointerMove = (event: PointerEvent): void => {
      controller.handlePointerMove(event.clientY);
    };
    const onMouseLeave = (): void => {
      controller.handleWindowPointerLeave();
    };
    const onBarPointerEnter = (): void => {
      controller.handleBarPointerEnter();
    };
    const onBarPointerLeave = (): void => {
      controller.handleBarPointerLeave();
    };
    const onBarDoubleClick = (event: MouseEvent): void => {
      handleDoubleClick(event);
    };

    const el = headerEl;
    el?.addEventListener("pointerenter", onBarPointerEnter);
    el?.addEventListener("pointerleave", onBarPointerLeave);
    el?.addEventListener("dblclick", onBarDoubleClick);
    window.addEventListener("pointermove", onPointerMove, { passive: true });
    document.addEventListener("mouseleave", onMouseLeave);
    const unsubscribeMax = subscribeWindowMaximised((value) => {
      maximised = value;
    }, resolvedBridge);

    return () => {
      el?.removeEventListener("pointerenter", onBarPointerEnter);
      el?.removeEventListener("pointerleave", onBarPointerLeave);
      el?.removeEventListener("dblclick", onBarDoubleClick);
      window.removeEventListener("pointermove", onPointerMove);
      document.removeEventListener("mouseleave", onMouseLeave);
      unsubscribeMax();
      controller.destroy();
    };
  });

  function handleDoubleClick(event: MouseEvent): void {
    const target = event.target;
    if (
      target instanceof Element &&
      target.closest("button, a, input, select, textarea, [role='button'], .wails-no-drag")
    ) {
      return;
    }
    void resolvedBridge.toggleMaximise();
  }

  function handleFocusOut(event: FocusEvent): void {
    const next = event.relatedTarget;
    const staysInside = next instanceof Node && (headerEl?.contains(next) ?? false);
    controller.handleFocusOut(staysInside);
  }
</script>

<div
  style:height={controller.revealed ? `${String(heightPx)}px` : "0px"}
  class="shrink-0 overflow-hidden transition-[height] duration-200 ease-out"
>
  <header
    bind:this={headerEl}
    aria-label={localization.t("window.titleBar")}
    style:height="{heightPx}px"
    class={cn(
      "wails-drag flex items-center justify-between gap-2 border-b border-sidebar-border/70 bg-sidebar px-2 text-xs text-sidebar-foreground transition-opacity duration-200 ease-out",
      controller.revealed ? "pointer-events-auto opacity-100" : "pointer-events-none opacity-0",
      className,
    )}
    onfocusin={() => {
      controller.handleFocusIn();
    }}
    onfocusout={handleFocusOut}
  >
    <div class="flex min-w-0 items-center gap-1.5">
      {#if isMac}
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

      {#if !isMac}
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
</div>
