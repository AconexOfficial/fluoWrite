<script lang="ts">
  import { onMount } from "svelte";
  import BookOpenIcon from "@lucide/svelte/icons/book-open";
  import GlobeIcon from "@lucide/svelte/icons/globe";
  import MonitorIcon from "@lucide/svelte/icons/monitor";
  import MoonIcon from "@lucide/svelte/icons/moon";
  import PanelLeftIcon from "@lucide/svelte/icons/panel-left";
  import PanelRightIcon from "@lucide/svelte/icons/panel-right";
  import SearchIcon from "@lucide/svelte/icons/search";
  import SunIcon from "@lucide/svelte/icons/sun";
  import * as Tooltip from "$lib/components/ui/tooltip/index.js";
  import {
    MainFrame,
    createFrameLayout,
    createThemeController,
    createWailsWindowBridge,
    type ActivityRailItem,
  } from "$lib/frame/index.js";

  const railItems: readonly ActivityRailItem[] = [
    { id: "manuscript", label: "Manuscript", icon: BookOpenIcon },
    { id: "world", label: "World", icon: GlobeIcon },
    { id: "search", label: "Search", icon: SearchIcon },
  ];

  const windowBridge = createWailsWindowBridge();
  const layout = createFrameLayout({ defaultActiveRailId: "manuscript" });
  const theme = createThemeController({ windowBridge });

  const activeRailLabel = $derived(
    railItems.find((item) => item.id === layout.activeRailId)?.label ?? "Panel",
  );

  const themeLabel = $derived.by(() => {
    if (theme.preference === "system") {
      return `System (${theme.resolvedTheme.label})`;
    }
    return theme.resolvedTheme.label;
  });

  onMount(() => theme.attach(document.documentElement));

  $effect(() => {
    theme.applyToElement(document.documentElement);
  });
</script>

<MainFrame {layout} {railItems} bridge={windowBridge}>
  {#snippet titleBarLeading()}
    <button
      type="button"
      aria-label="Toggle left sidebar"
      aria-pressed={layout.leftSidebarOpen}
      class="inline-flex size-7 items-center justify-center rounded-md text-muted-foreground transition-colors hover:bg-sidebar-accent hover:text-sidebar-accent-foreground"
      onclick={() => {
        layout.toggleLeftSidebar();
      }}
    >
      <PanelLeftIcon class="size-3.5" />
    </button>
    <span class="px-1 text-xs font-medium tracking-tight text-sidebar-foreground">Fluowrite</span>
  {/snippet}

  {#snippet titleBarCenter()}
    <span class="truncate text-xs text-muted-foreground">Workspace</span>
  {/snippet}

  {#snippet titleBarTrailing()}
    <button
      type="button"
      aria-label="Toggle right sidebar"
      aria-pressed={layout.rightSidebarOpen}
      class="inline-flex size-7 items-center justify-center rounded-md text-muted-foreground transition-colors hover:bg-sidebar-accent hover:text-sidebar-accent-foreground"
      onclick={() => {
        layout.toggleRightSidebar();
      }}
    >
      <PanelRightIcon class="size-3.5" />
    </button>
  {/snippet}

  {#snippet railFooter()}
    <Tooltip.Root>
      <Tooltip.Trigger>
        {#snippet child({ props })}
          <button
            {...props}
            type="button"
            aria-label={`Cycle theme (${themeLabel})`}
            class="inline-flex size-9 items-center justify-center rounded-lg text-muted-foreground transition-colors hover:bg-sidebar-accent/60 hover:text-sidebar-foreground"
            onclick={() => {
              theme.cyclePreference();
            }}
          >
            {#if theme.preference === "system"}
              <MonitorIcon class="size-4" />
            {:else if theme.resolvedTheme.appearance === "dark"}
              <MoonIcon class="size-4" />
            {:else}
              <SunIcon class="size-4" />
            {/if}
          </button>
        {/snippet}
      </Tooltip.Trigger>
      <Tooltip.Content side="right" sideOffset={8}>
        Theme: {themeLabel}
      </Tooltip.Content>
    </Tooltip.Root>
  {/snippet}

  {#snippet leftSidebarHeader()}
    <span class="text-xs font-medium tracking-wide text-muted-foreground uppercase">
      {activeRailLabel}
    </span>
  {/snippet}

  {#snippet leftSidebar()}
    <div class="text-xs leading-relaxed text-muted-foreground">
      Placeholder slot for the <span class="font-medium text-foreground">{activeRailLabel}</span>
      panel.
    </div>
  {/snippet}

  {#snippet mainHeader()}
    <div class="flex items-center justify-between gap-2">
      <span class="text-sm font-medium text-foreground">Main Stage</span>
      <span class="text-xs text-muted-foreground">Ctrl+B / Ctrl+Shift+B</span>
    </div>
  {/snippet}

  <div class="flex h-full min-h-64 items-center justify-center p-6">
    <div class="max-w-md space-y-2 text-center">
      <h1 class="text-lg font-medium tracking-tight text-foreground">Fluowrite</h1>
      <p class="text-sm text-muted-foreground">
        Inset workspace canvas ready. Move the pointer to the top edge to reveal the titlebar.
      </p>
    </div>
  </div>

  {#snippet rightSidebarHeader()}
    <span class="text-xs font-medium tracking-wide text-muted-foreground uppercase">
      Inspector
    </span>
  {/snippet}

  {#snippet rightSidebar()}
    <div class="text-xs leading-relaxed text-muted-foreground">
      Placeholder slot for the right inspector panel.
    </div>
  {/snippet}

  {#snippet statusLeading()}
    <span>{activeRailLabel}</span>
  {/snippet}

  {#snippet statusTrailing()}
    <span>Theme: {themeLabel}</span>
    <span aria-hidden="true">·</span>
    <span>Ready</span>
  {/snippet}
</MainFrame>
