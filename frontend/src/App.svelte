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
  import LanguagePicker from "$lib/frame/LanguagePicker.svelte";
  import ProjectMenu from "$lib/frame/ProjectMenu.svelte";
  import { localization } from "$lib/shared/i18n/localization.svelte";
  import {
    NewProject,
    OpenProject,
    ReadChapter,
  } from "../bindings/fluowrite/backend/services/projectservice";
  import type { Manifest } from "../bindings/fluowrite/backend/internal/project/models";
  import ManuscriptTree from "$lib/project/ManuscriptTree.svelte";
  import MarkdownEditor from "$lib/project/MarkdownEditor.svelte";
  import NewProjectDialog from "$lib/project/NewProjectDialog.svelte";
  import {
    chapterName,
    deserializeManifest,
    firstChapter,
    type ProjectManifest,
  } from "$lib/project/manuscript";

  let project = $state<ProjectManifest | null>(null);
  let projectBusy = $state(false);
  let projectError = $state("");
  let newProjectOpen = $state(false);
  let chapter = $state<{ path: string; text: string }>();
  let editorKey = $state(0);
  async function loadChapter(path: string): Promise<void> {
    chapter = { path, text: await ReadChapter(path) };
    editorKey++;
  }

  async function selectChapter(path: string): Promise<void> {
    if (path === chapter?.path) return;
    await runProjectOperation(async () => {
      await loadChapter(path);
    });
  }

  async function switchProject(pick: () => Promise<Manifest | null>): Promise<void> {
    await runProjectOperation(async () => {
      const opened = await pick();
      if (!opened) return;
      project = deserializeManifest(opened);
      chapter = undefined;
      const path = firstChapter(project.manuscript);
      if (path !== undefined) await loadChapter(path);
    });
  }

  async function runProjectOperation(operation: () => Promise<void>): Promise<void> {
    if (projectBusy) return;
    projectBusy = true;
    projectError = "";
    try {
      await operation();
    } catch (error) {
      projectError = error instanceof Error ? error.message : String(error);
    } finally {
      projectBusy = false;
    }
  }

  const railItems = $derived<readonly ActivityRailItem[]>([
    { id: "manuscript", label: localization.t("shell.manuscript"), icon: BookOpenIcon },
    { id: "world", label: localization.t("shell.world"), icon: GlobeIcon },
    { id: "search", label: localization.t("shell.search"), icon: SearchIcon },
  ]);

  const windowBridge = createWailsWindowBridge();
  const layout = createFrameLayout({ defaultActiveRailId: "manuscript" });
  const theme = createThemeController({ windowBridge });

  const activeRailLabel = $derived(
    railItems.find((item) => item.id === layout.activeRailId)?.label ??
      localization.t("shell.panel"),
  );

  const themeLabel = $derived.by(() => {
    let label = theme.resolvedTheme.label;
    switch (theme.resolvedTheme.id) {
      case "light":
        label = localization.t("theme.light");
        break;
      case "dark":
        label = localization.t("theme.dark");
        break;
    }
    return theme.preference === "system" ? localization.t("theme.system", { theme: label }) : label;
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
      aria-label={localization.t("shell.toggleLeftSidebar")}
      aria-pressed={layout.leftSidebarOpen}
      class="inline-flex size-7 items-center justify-center rounded-md text-muted-foreground transition-colors hover:bg-sidebar-accent hover:text-sidebar-accent-foreground"
      onclick={() => {
        layout.toggleLeftSidebar();
      }}
    >
      <PanelLeftIcon class="size-3.5" />
    </button>
    <ProjectMenu
      busy={projectBusy}
      openProject={() => void switchProject(() => OpenProject(localization.t("project.open")))}
      newProject={() => (newProjectOpen = true)}
    />
  {/snippet}

  {#snippet titleBarCenter()}
    {#if project}
      <span class="truncate">{project.title}</span>
    {/if}
  {/snippet}

  {#snippet titleBarTrailing()}
    <button
      type="button"
      aria-label={localization.t("shell.toggleRightSidebar")}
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
    <LanguagePicker />
    <Tooltip.Root>
      <Tooltip.Trigger>
        {#snippet child({ props })}
          <button
            {...props}
            type="button"
            aria-label={localization.t("theme.cycle", { theme: themeLabel })}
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
        {localization.t("theme.label")}
      </Tooltip.Content>
    </Tooltip.Root>
  {/snippet}

  {#snippet leftSidebarHeader()}
    <span class="text-xs font-medium tracking-wide text-muted-foreground uppercase">
      {activeRailLabel}
    </span>
  {/snippet}

  {#snippet leftSidebar()}
    {#if layout.activeRailId === "manuscript" && project}
      <ManuscriptTree
        blocks={project.manuscript}
        selected={chapter?.path}
        busy={projectBusy}
        select={(path: string) => void selectChapter(path)}
      />
    {/if}
  {/snippet}

  {#if projectError}
    <div role="alert" class="border-b p-3 text-sm text-destructive">
      {localization.t("project.failed")}: {projectError}
    </div>
  {/if}
  {#if chapter}
    {#key editorKey}
      <MarkdownEditor text={chapter.text} label={chapterName(chapter.path)} />
    {/key}
  {:else}
    <div class="flex h-full min-h-64 items-center justify-center p-6">
      <h1 class="text-lg font-medium tracking-tight text-foreground">fluoWrite</h1>
    </div>
  {/if}

  {#snippet rightSidebarHeader()}
    <span class="text-xs font-medium tracking-wide text-muted-foreground uppercase">
      {localization.t("shell.inspector")}
    </span>
  {/snippet}

  {#snippet statusLeading()}
    <span>{activeRailLabel}</span>
  {/snippet}

  {#snippet statusTrailing()}
    <Tooltip.Root>
      <Tooltip.Trigger>
        {#snippet child({ props })}
          <span {...props}>{themeLabel}</span>
        {/snippet}
      </Tooltip.Trigger>
      <Tooltip.Content side="top">
        {localization.t("theme.label")}
      </Tooltip.Content>
    </Tooltip.Root>
  {/snippet}
</MainFrame>

<NewProjectDialog
  bind:open={newProjectOpen}
  create={(title: string) =>
    void switchProject(() => NewProject(title, localization.t("project.chooseParent")))}
/>
