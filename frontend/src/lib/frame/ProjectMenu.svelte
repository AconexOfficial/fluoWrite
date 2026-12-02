<script lang="ts">
  import { DropdownMenu } from "bits-ui";
  import { localization } from "$lib/shared/i18n/localization.svelte";
  import {
    guardMenuTriggerClick,
    guardMenuTriggerKey,
    guardMenuTriggerPointer,
  } from "./menu-trigger-guard";
  import { createMenuHoverSession } from "./menu-hover-session.svelte";

  let {
    openProject,
    newProject,
    saveProject,
    closeProject,
    quit,
    canChangeProject,
    canSave,
    canClose,
    shortcut,
    busy,
    modalOpen,
    pointerBlocked,
    activationBlocked,
    keyboardBlocked,
  }: {
    openProject: () => void;
    newProject: () => void;
    saveProject: () => void;
    closeProject: () => void;
    quit: () => void;
    canChangeProject: boolean;
    canSave: boolean;
    canClose: boolean;
    shortcut: string;
    busy: boolean;
    modalOpen: boolean;
    pointerBlocked: () => boolean;
    activationBlocked: () => boolean;
    keyboardBlocked: () => boolean;
  } = $props();

  const hover = createMenuHoverSession({
    isBlocked: () => busy || modalOpen || keyboardBlocked(),
  });
</script>

<DropdownMenu.Root bind:open={hover.open} onOpenChange={hover.handleOpenChange}>
  <span
    class="contents"
    onpointerdowncapture={(event) => {
      guardMenuTriggerPointer(event, pointerBlocked());
    }}
    onkeydowncapture={(event) => {
      guardMenuTriggerKey(event, keyboardBlocked());
    }}
    onclickcapture={(event) => {
      guardMenuTriggerClick(event, activationBlocked());
    }}
  >
    <DropdownMenu.Trigger
      bind:ref={hover.triggerEl}
      disabled={busy && !pointerBlocked()}
      class="rounded-md px-2 py-1 text-sidebar-foreground hover:bg-sidebar-accent disabled:opacity-50 aria-expanded:bg-sidebar-accent"
      onpointerenter={hover.handlePointerEnter}
      onpointermove={hover.handlePointerMove}
      onpointerleave={hover.handlePointerLeave}
      onpointerdown={hover.handlePointerDown}
      onkeydown={hover.handleKeyDown}
    >
      {localization.t("project.menu")}
    </DropdownMenu.Trigger>
  </span>
  <DropdownMenu.Portal>
    <DropdownMenu.Content
      bind:ref={hover.contentEl}
      align="start"
      sideOffset={5}
      class="topbar-menu-motion z-50 min-w-40 text-sm text-popover-foreground"
      inert={!hover.open}
      onOpenAutoFocus={hover.handleOpenAutoFocus}
      onCloseAutoFocus={hover.handleCloseAutoFocus}
      onpointerenter={hover.cancelDismiss}
      onpointerdown={hover.takeExplicitOwnership}
      onkeydown={hover.takeExplicitOwnership}
    >
      <div
        role="none"
        class="topbar-menu-surface w-full rounded-md border bg-popover p-1 shadow-md"
      >
        <DropdownMenu.Item
          disabled={busy || !canChangeProject}
          onSelect={newProject}
          class="cursor-default rounded-sm px-2 py-1.5 outline-none not-data-disabled:hover:bg-accent data-highlighted:bg-accent data-disabled:opacity-50"
        >
          {localization.t("project.new")}
        </DropdownMenu.Item>
        <DropdownMenu.Item
          disabled={busy || !canChangeProject}
          onSelect={openProject}
          class="cursor-default rounded-sm px-2 py-1.5 outline-none not-data-disabled:hover:bg-accent data-highlighted:bg-accent data-disabled:opacity-50"
        >
          {localization.t("project.open")}
        </DropdownMenu.Item>
        <DropdownMenu.Item
          disabled={busy || !canSave}
          onSelect={saveProject}
          class="flex cursor-default items-center justify-between gap-4 rounded-sm px-2 py-1.5 outline-none not-data-disabled:hover:bg-accent data-highlighted:bg-accent data-disabled:opacity-50"
        >
          {localization.t("project.save")}
          <kbd class="text-xs text-muted-foreground">{shortcut}</kbd>
        </DropdownMenu.Item>
        <DropdownMenu.Item
          disabled={busy || !canClose}
          onSelect={closeProject}
          class="cursor-default rounded-sm px-2 py-1.5 outline-none not-data-disabled:hover:bg-accent data-highlighted:bg-accent data-disabled:opacity-50"
        >
          {localization.t("project.close")}
        </DropdownMenu.Item>
        <DropdownMenu.Separator class="-mx-1 my-1 h-px bg-border" />
        <DropdownMenu.Item
          disabled={busy}
          onSelect={quit}
          class="cursor-default rounded-sm px-2 py-1.5 outline-none not-data-disabled:hover:bg-accent data-highlighted:bg-accent data-disabled:opacity-50"
        >
          {localization.t("project.quit")}
        </DropdownMenu.Item>
      </div>
    </DropdownMenu.Content>
  </DropdownMenu.Portal>
</DropdownMenu.Root>
