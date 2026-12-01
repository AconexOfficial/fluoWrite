<script lang="ts">
  import { onDestroy } from "svelte";
  import { DropdownMenu } from "bits-ui";
  import { localization } from "$lib/shared/i18n/localization.svelte";
  import { createMenuHoverOpen } from "./menu-hover";

  let {
    openProject,
    newProject,
    saveProject,
    closeProject,
    canChangeProject,
    canSave,
    canClose,
    shortcut,
    busy,
    modalOpen,
  }: {
    openProject: () => void;
    newProject: () => void;
    saveProject: () => void;
    closeProject: () => void;
    canChangeProject: boolean;
    canSave: boolean;
    canClose: boolean;
    shortcut: string;
    busy: boolean;
    modalOpen: boolean;
  } = $props();

  let open = $state(false);
  const hoverOpen = createMenuHoverOpen({
    isOpen: () => open,
    isFocused: () => document.hasFocus(),
    open: () => {
      open = true;
    },
  });

  function handleOpenChange(next: boolean): void {
    // Opening by click or keyboard supersedes any pending hover activation.
    if (next) hoverOpen.cancel();
  }

  $effect(() => {
    // A busy transition or a modal takeover must cancel a dwell armed earlier.
    hoverOpen.setBlocked(busy || modalOpen);
  });

  onDestroy(() => {
    hoverOpen.destroy();
  });
</script>

<svelte:window onblur={hoverOpen.cancel} />

<DropdownMenu.Root bind:open onOpenChange={handleOpenChange}>
  <DropdownMenu.Trigger
    disabled={busy}
    class="rounded-md px-2 py-1 text-sidebar-foreground hover:bg-sidebar-accent disabled:opacity-50"
    onpointerenter={hoverOpen.handlePointerEnter}
    onpointermove={hoverOpen.handlePointerMove}
    onpointerleave={hoverOpen.handlePointerLeave}
    onpointerdown={hoverOpen.handlePointerDown}
    onkeydown={hoverOpen.handleKeyDown}
  >
    {localization.t("project.menu")}
  </DropdownMenu.Trigger>
  <DropdownMenu.Portal>
    <DropdownMenu.Content
      align="start"
      sideOffset={5}
      class="z-50 min-w-40 rounded-md border bg-popover p-1 text-sm text-popover-foreground shadow-md"
    >
      <DropdownMenu.Item
        disabled={busy || !canChangeProject}
        onSelect={newProject}
        class="cursor-default rounded-sm px-2 py-1.5 outline-none data-highlighted:bg-accent data-disabled:opacity-50"
      >
        {localization.t("project.new")}
      </DropdownMenu.Item>
      <DropdownMenu.Item
        disabled={busy || !canChangeProject}
        onSelect={openProject}
        class="cursor-default rounded-sm px-2 py-1.5 outline-none data-highlighted:bg-accent data-disabled:opacity-50"
      >
        {localization.t("project.open")}
      </DropdownMenu.Item>
      <DropdownMenu.Item
        disabled={busy || !canSave}
        onSelect={saveProject}
        class="flex cursor-default items-center justify-between gap-4 rounded-sm px-2 py-1.5 outline-none data-highlighted:bg-accent data-disabled:opacity-50"
      >
        {localization.t("project.save")}
        <kbd class="text-xs text-muted-foreground">{shortcut}</kbd>
      </DropdownMenu.Item>
      <DropdownMenu.Item
        disabled={busy || !canClose}
        onSelect={closeProject}
        class="cursor-default rounded-sm px-2 py-1.5 outline-none data-highlighted:bg-accent data-disabled:opacity-50"
      >
        {localization.t("project.close")}
      </DropdownMenu.Item>
    </DropdownMenu.Content>
  </DropdownMenu.Portal>
</DropdownMenu.Root>
