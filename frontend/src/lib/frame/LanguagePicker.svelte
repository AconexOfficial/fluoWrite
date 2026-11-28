<script lang="ts">
  import CheckIcon from "@lucide/svelte/icons/check";
  import LanguagesIcon from "@lucide/svelte/icons/languages";
  import * as Popover from "$lib/components/ui/popover/index.js";
  import { INTERFACE_LANGUAGES, localization } from "$lib/shared/i18n/localization.svelte";

  let open = $state(false);
  const label = $derived(localization.t("language.label"));
</script>

<Popover.Root bind:open>
  <Popover.Trigger
    aria-label={label}
    title={label}
    class="inline-flex size-9 items-center justify-center rounded-lg text-muted-foreground transition-colors hover:bg-sidebar-accent/60 hover:text-sidebar-foreground"
  >
    <LanguagesIcon aria-hidden="true" class="size-4" />
  </Popover.Trigger>
  <Popover.Content aria-label={label} side="right" align="end" sideOffset={8} class="w-40 gap-1">
    {#each INTERFACE_LANGUAGES as language (language.id)}
      {@const selected = localization.locale === language.id}
      <button
        type="button"
        lang={language.id}
        aria-pressed={selected}
        class="flex items-center justify-between gap-2 rounded-md px-2 py-1.5 text-start hover:bg-accent hover:text-accent-foreground focus-visible:bg-accent focus-visible:text-accent-foreground"
        onclick={() => {
          localization.setLocale(language.id);
          open = false;
        }}
      >
        {language.name}
        {#if selected}
          <CheckIcon aria-hidden="true" class="size-4" />
        {/if}
      </button>
    {/each}
  </Popover.Content>
</Popover.Root>
