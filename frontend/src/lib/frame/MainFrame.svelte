<script lang="ts">
  import type { Snippet } from "svelte";
  import * as Tooltip from "$lib/components/ui/tooltip/index.js";
  import { cn } from "$lib/utils.js";
  import type { FrameLayoutController } from "./layout.svelte";
  import LeftSidebar from "./LeftSidebar.svelte";
  import MainStage from "./MainStage.svelte";
  import RightSidebar from "./RightSidebar.svelte";
  import StatusBar from "./StatusBar.svelte";
  import TitleBar from "./TitleBar.svelte";
  import type { ActivityRailItem, WindowControlsBridge } from "./types";

  interface Props {
    layout: FrameLayoutController;
    railItems?: readonly ActivityRailItem[];
    bridge?: WindowControlsBridge | undefined;
    fullscreen?: boolean | undefined;
    railSelectionBlocked?: () => boolean;
    mainScrollable?: boolean;
    titleBarLeading?: Snippet | undefined;
    titleBarCenter?: Snippet | undefined;
    titleBarTrailing?: Snippet | undefined;
    railHeader?: Snippet | undefined;
    railFooter?: Snippet | undefined;
    leftSidebarWidth?: number | undefined;
    leftSidebarResizing?: boolean;
    leftSidebarResizer?: Snippet | undefined;
    leftSidebarHeader?: Snippet | undefined;
    leftSidebar?: Snippet | undefined;
    mainHeader?: Snippet | undefined;
    children?: Snippet | undefined;
    rightSidebarHeader?: Snippet | undefined;
    rightSidebar?: Snippet | undefined;
    statusLeading?: Snippet | undefined;
    statusCenter?: Snippet | undefined;
    statusTrailing?: Snippet | undefined;
    class?: string | undefined;
  }

  let {
    layout,
    railItems = [],
    bridge,
    fullscreen = false,
    railSelectionBlocked = () => false,
    mainScrollable = true,
    titleBarLeading,
    titleBarCenter,
    titleBarTrailing,
    railHeader,
    railFooter,
    leftSidebarWidth,
    leftSidebarResizing = false,
    leftSidebarResizer,
    leftSidebarHeader,
    leftSidebar,
    mainHeader,
    children,
    rightSidebarHeader,
    rightSidebar,
    statusLeading,
    statusCenter,
    statusTrailing,
    class: className,
  }: Props = $props();

  let frameEl: HTMLElement | null = $state(null);

  $effect(() => {
    const syncViewportWidth = (): void => {
      const width = frameEl?.clientWidth ?? window.innerWidth;
      layout.applyViewportWidth(width);
    };

    syncViewportWidth();

    let resizeObserver: ResizeObserver | null = null;
    if (frameEl && typeof ResizeObserver !== "undefined") {
      resizeObserver = new ResizeObserver(syncViewportWidth);
      resizeObserver.observe(frameEl);
    } else {
      window.addEventListener("resize", syncViewportWidth, { passive: true });
    }

    const onKeyDown = (event: KeyboardEvent): void => {
      if (!(event.ctrlKey || event.metaKey) || event.altKey) {
        return;
      }
      if (event.key.toLowerCase() !== "b") {
        return;
      }
      event.preventDefault();
      if (event.shiftKey) {
        layout.toggleRightSidebar();
        return;
      }
      layout.toggleLeftSidebar();
    };

    window.addEventListener("keydown", onKeyDown);

    return () => {
      resizeObserver?.disconnect();
      window.removeEventListener("resize", syncViewportWidth);
      window.removeEventListener("keydown", onKeyDown);
    };
  });
</script>

<Tooltip.Provider delayDuration={300}>
  <div
    bind:this={frameEl}
    class={cn(
      "relative flex h-screen w-screen flex-col overflow-hidden bg-sidebar text-foreground select-none",
      className,
    )}
  >
    <TitleBar
      {bridge}
      {fullscreen}
      leading={titleBarLeading}
      center={titleBarCenter}
      trailing={titleBarTrailing}
    />

    <div class="flex min-h-0 flex-1 overflow-hidden">
      <LeftSidebar
        open={layout.leftSidebarOpen}
        widthPx={leftSidebarWidth ?? layout.leftSidebarWidth}
        {railItems}
        activeRailId={layout.activeRailId}
        selectionBlocked={railSelectionBlocked}
        onSelectRailItem={(id: string) => {
          if (railSelectionBlocked()) return;
          layout.selectRailItem(id);
        }}
        resizing={leftSidebarResizing}
        resizer={leftSidebarResizer}
        {railHeader}
        {railFooter}
        header={leftSidebarHeader}
      >
        {@render leftSidebar?.()}
      </LeftSidebar>

      <MainStage header={mainHeader} scrollable={mainScrollable}>
        {@render children?.()}
      </MainStage>

      <RightSidebar
        open={layout.rightSidebarOpen}
        widthPx={layout.rightSidebarWidth}
        header={rightSidebarHeader}
      >
        {@render rightSidebar?.()}
      </RightSidebar>
    </div>

    <StatusBar leading={statusLeading} center={statusCenter} trailing={statusTrailing} />
  </div>
</Tooltip.Provider>
