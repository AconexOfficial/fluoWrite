<script lang="ts">
  import CheckIcon from "@lucide/svelte/icons/check";
  import LanguagesIcon from "@lucide/svelte/icons/languages";
  import { Input } from "$lib/components/ui/input/index.js";
  import * as Popover from "$lib/components/ui/popover/index.js";
  import { INTERFACE_LANGUAGES, localization } from "$lib/shared/i18n/localization.svelte";

  const displayNames = INTERFACE_LANGUAGES.map(
    ({ id }) => new Intl.DisplayNames(id, { type: "language" }),
  );
  const searchableLanguages = INTERFACE_LANGUAGES.map((language) => ({
    ...language,
    names: [language.name, ...displayNames.map((names) => names.of(language.id) ?? "")].map(
      (name) => name.toLowerCase(),
    ),
  }));

  let open = $state(false);
  let query = $state("");
  const label = $derived(localization.t("language.label"));
  const searchLabel = $derived(localization.t("language.search"));
  const searchTerm = $derived(query.trim().toLowerCase());
  const filteredLanguages = $derived(
    searchableLanguages.filter(({ names }) => names.some((name) => name.includes(searchTerm))),
  );
</script>

<Popover.Root
  bind:open
  onOpenChange={(next) => {
    if (next) query = "";
  }}
>
  <Popover.Trigger
    aria-label={label}
    title={label}
    class="inline-flex size-9 items-center justify-center rounded-lg text-muted-foreground transition-colors hover:bg-sidebar-accent/60 hover:text-sidebar-foreground"
  >
    <LanguagesIcon aria-hidden="true" class="size-4" />
  </Popover.Trigger>
  <Popover.Content aria-label={label} side="right" align="end" sideOffset={8} class="w-56 gap-2">
    <Input
      type="search"
      aria-label={searchLabel}
      placeholder={localization.t("language.searchPlaceholder")}
      bind:value={query}
    />
    <div class="flex max-h-56 flex-col gap-1 overflow-y-auto">
      {#each filteredLanguages as language (language.id)}
        {@const selected = localization.locale === language.id}
        <button
          type="button"
          lang={language.id}
          aria-pressed={selected}
          class="flex items-center justify-between gap-2 rounded-md border border-transparent px-2 py-1.5 text-start hover:bg-accent hover:text-accent-foreground focus-visible:bg-accent focus-visible:text-accent-foreground aria-pressed:border-border"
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
      {:else}
        <p role="status" class="px-2 py-1.5 text-muted-foreground">
          {localization.t("language.noResults")}
        </p>
      {/each}
    </div>
  </Popover.Content>
</Popover.Root>
