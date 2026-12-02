<script lang="ts">
  import type { Snippet } from "svelte";
  import * as Tooltip from "$lib/components/ui/tooltip/index.js";
  import { localization } from "$lib/shared/i18n/localization.svelte";
  import { cn } from "$lib/utils.js";
  import { FRAME_DEFAULTS, FRAME_ELEMENT_IDS, type ActivityRailItem } from "./types";

  interface Props {
    open: boolean;
    widthPx?: number;
    railWidthPx?: number;
    headerHeightPx?: number;
    railItems?: readonly ActivityRailItem[];
    activeRailId: string;
    selectionBlocked?: () => boolean;
    onSelectRailItem: (id: string) => void;
    resizing?: boolean;
    railHeader?: Snippet | undefined;
    railFooter?: Snippet | undefined;
    header?: Snippet | undefined;
    resizer?: Snippet | undefined;
    children?: Snippet | undefined;
    class?: string | undefined;
  }

  let {
    open,
    widthPx = FRAME_DEFAULTS.leftSidebarWidth,
    railWidthPx = FRAME_DEFAULTS.railWidth,
    headerHeightPx = FRAME_DEFAULTS.sidebarHeaderHeight,
    railItems = [],
    activeRailId,
    selectionBlocked = () => false,
    onSelectRailItem,
    resizing = false,
    railHeader,
    railFooter,
    header,
    resizer,
    children,
    class: className,
  }: Props = $props();
</script>

<div class={cn("flex h-full min-h-0 shrink-0 bg-sidebar text-sidebar-foreground", className)}>
  <nav
    aria-label={localization.t("shell.activityRail")}
    style:width="{railWidthPx}px"
    class="flex h-full shrink-0 flex-col border-r border-sidebar-border/60"
  >
    <div
      style:height="{headerHeightPx}px"
      class="flex w-full shrink-0 items-center justify-center border-b border-sidebar-border/60"
    >
      {@render railHeader?.()}
    </div>

    <div class="flex min-h-0 flex-1 flex-col items-center justify-between pt-1.5 pb-2">
      <div class="flex flex-col items-center gap-1.5">
        {#each railItems as item (item.id)}
          {@const Icon = item.icon}
          {@const isActive = item.id === activeRailId && open}
          <Tooltip.Root>
            <Tooltip.Trigger>
              {#snippet child({ props })}
                <button
                  {...props}
                  type="button"
                  aria-label={item.label}
                  aria-pressed={isActive}
                  aria-disabled={selectionBlocked() || undefined}
                  class={cn(
                    "relative inline-flex size-9 items-center justify-center rounded-lg transition-colors",
                    isActive
                      ? "bg-sidebar-accent text-sidebar-accent-foreground"
                      : "text-muted-foreground hover:bg-sidebar-accent/60 hover:text-sidebar-foreground",
                  )}
                  onclick={() => {
                    if (selectionBlocked()) return;
                    onSelectRailItem(item.id);
                  }}
                >
                  {#if isActive}
                    <span
                      aria-hidden="true"
                      class="absolute top-2 bottom-2 left-0 w-0.5 rounded-r bg-sidebar-primary"
                    ></span>
                  {/if}
                  <Icon class="size-4" />
                </button>
              {/snippet}
            </Tooltip.Trigger>
            <Tooltip.Content side="right" sideOffset={8}>
              {item.label}
            </Tooltip.Content>
          </Tooltip.Root>
        {/each}
      </div>

      {#if railFooter}
        <div class="flex flex-col items-center gap-1.5">
          {@render railFooter()}
        </div>
      {/if}
    </div>
  </nav>

  <div class="relative h-full min-h-0 shrink-0">
    <aside
      id={FRAME_ELEMENT_IDS.leftSidebar}
      aria-label={localization.t("shell.leftSidebar")}
      aria-hidden={!open}
      style:width={open ? `${String(widthPx)}px` : "0px"}
      class={cn(
        "flex h-full min-h-0 shrink-0 flex-col overflow-hidden",
        resizing
          ? "transition-none"
          : "transition-[width,opacity,visibility] duration-200 ease-out",
        open
          ? "pointer-events-auto visible border-r border-sidebar-border/60 opacity-100"
          : "pointer-events-none invisible opacity-0",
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

    {#if open && resizer}
      <div class="pointer-events-none absolute inset-y-0 left-full z-20 w-3 -translate-x-1/2">
        {@render resizer()}
      </div>
    {/if}
  </div>
</div>
