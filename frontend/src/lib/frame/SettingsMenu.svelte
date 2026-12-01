<script lang="ts">
  import { onDestroy } from "svelte";
  import { DropdownMenu } from "bits-ui";
  import CheckIcon from "@lucide/svelte/icons/check";
  import { INTERFACE_LANGUAGES, localization } from "$lib/shared/i18n/localization.svelte";
  import { createMenuHoverOpen } from "./menu-hover";
  import type { ThemeController } from "./theme.svelte";

  let { theme, modalOpen }: { theme: ThemeController; modalOpen: boolean } = $props();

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
    // A modal takeover must cancel a dwell armed earlier.
    hoverOpen.setBlocked(modalOpen);
  });

  onDestroy(() => {
    hoverOpen.destroy();
  });

  const itemClass =
    "flex cursor-default items-center justify-between gap-4 rounded-sm px-2 py-1.5 outline-none data-highlighted:bg-accent data-disabled:opacity-50";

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

<svelte:window onblur={hoverOpen.cancel} />

<DropdownMenu.Root bind:open onOpenChange={handleOpenChange}>
  <DropdownMenu.Trigger
    class="rounded-md px-2 py-1 text-sidebar-foreground hover:bg-sidebar-accent"
    onpointerenter={hoverOpen.handlePointerEnter}
    onpointermove={hoverOpen.handlePointerMove}
    onpointerleave={hoverOpen.handlePointerLeave}
    onpointerdown={hoverOpen.handlePointerDown}
    onkeydown={hoverOpen.handleKeyDown}
  >
    {localization.t("settings.label")}
  </DropdownMenu.Trigger>
  <DropdownMenu.Portal>
    <DropdownMenu.Content
      align="start"
      sideOffset={5}
      class="z-50 min-w-44 rounded-md border bg-popover p-1 text-sm text-popover-foreground shadow-md"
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
    </DropdownMenu.Content>
  </DropdownMenu.Portal>
</DropdownMenu.Root>
