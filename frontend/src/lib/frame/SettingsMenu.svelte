<script lang="ts">
  import { DropdownMenu } from "bits-ui";
  import CheckIcon from "@lucide/svelte/icons/check";
  import { INTERFACE_LANGUAGES, localization } from "$lib/shared/i18n/localization.svelte";
  import { createMenuHoverSession } from "./menu-hover-session.svelte";
  import {
    guardMenuTriggerClick,
    guardMenuTriggerKey,
    guardMenuTriggerPointer,
  } from "./menu-trigger-guard";
  import type { ThemeController } from "./theme.svelte";

  let {
    theme,
    modalOpen,
    pointerBlocked,
    activationBlocked,
    keyboardBlocked,
  }: {
    theme: ThemeController;
    modalOpen: boolean;
    pointerBlocked: () => boolean;
    activationBlocked: () => boolean;
    keyboardBlocked: () => boolean;
  } = $props();

  const hover = createMenuHoverSession({
    isBlocked: () => modalOpen || keyboardBlocked(),
  });

  const itemClass =
    "flex cursor-default items-center justify-between gap-4 rounded-sm px-2 py-1.5 outline-none not-data-disabled:hover:bg-accent data-highlighted:bg-accent data-disabled:opacity-50";

  const systemThemeLabel = $derived(
    localization.t("theme.system", {
      theme: theme.systemDark ? localization.t("theme.dark") : localization.t("theme.light"),
    }),
  );

  function setThemePreference(value: string): void {
    theme.setPreference(value);
  }

  function setLocale(value: string): void {
    const language = INTERFACE_LANGUAGES.find(({ id }) => id === value);
    if (language) localization.setLocale(language.id);
  }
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
      class="rounded-md px-2 py-1 text-sidebar-foreground hover:bg-sidebar-accent aria-expanded:bg-sidebar-accent"
      onpointerenter={hover.handlePointerEnter}
      onpointermove={hover.handlePointerMove}
      onpointerleave={hover.handlePointerLeave}
      onpointerdown={hover.handlePointerDown}
      onkeydown={hover.handleKeyDown}
    >
      {localization.t("settings.label")}
    </DropdownMenu.Trigger>
  </span>
  <DropdownMenu.Portal>
    <DropdownMenu.Content
      bind:ref={hover.contentEl}
      align="start"
      sideOffset={5}
      class="topbar-menu-motion z-50 min-w-44 text-sm text-popover-foreground"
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
        <DropdownMenu.Group>
          <DropdownMenu.GroupHeading class="px-2 py-1.5 text-xs font-medium text-muted-foreground">
            {localization.t("theme.label")}
          </DropdownMenu.GroupHeading>
          <DropdownMenu.RadioGroup value={theme.preference} onValueChange={setThemePreference}>
            <DropdownMenu.RadioItem value="system" class={itemClass}>
              <span>{systemThemeLabel}</span>
              {#if theme.preference === "system"}
                <CheckIcon aria-hidden="true" class="size-4" />
              {/if}
            </DropdownMenu.RadioItem>
            <DropdownMenu.RadioItem value="light" class={itemClass}>
              <span>{localization.t("theme.light")}</span>
              {#if theme.preference === "light"}
                <CheckIcon aria-hidden="true" class="size-4" />
              {/if}
            </DropdownMenu.RadioItem>
            <DropdownMenu.RadioItem value="dark" class={itemClass}>
              <span>{localization.t("theme.dark")}</span>
              {#if theme.preference === "dark"}
                <CheckIcon aria-hidden="true" class="size-4" />
              {/if}
            </DropdownMenu.RadioItem>
          </DropdownMenu.RadioGroup>
        </DropdownMenu.Group>
        <DropdownMenu.Separator class="-mx-1 my-1 h-px bg-border" />
        <DropdownMenu.Group>
          <DropdownMenu.GroupHeading class="px-2 py-1.5 text-xs font-medium text-muted-foreground">
            {localization.t("language.label")}
          </DropdownMenu.GroupHeading>
          <DropdownMenu.RadioGroup value={localization.locale} onValueChange={setLocale}>
            {#each INTERFACE_LANGUAGES as language (language.id)}
              <DropdownMenu.RadioItem value={language.id} class={itemClass} lang={language.id}>
                <span>{language.name}</span>
                {#if localization.locale === language.id}
                  <CheckIcon aria-hidden="true" class="size-4" />
                {/if}
              </DropdownMenu.RadioItem>
            {/each}
          </DropdownMenu.RadioGroup>
        </DropdownMenu.Group>
      </div>
    </DropdownMenu.Content>
  </DropdownMenu.Portal>
</DropdownMenu.Root>
