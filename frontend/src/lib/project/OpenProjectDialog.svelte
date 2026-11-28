<script lang="ts">
  import { Button } from "$lib/components/ui/button/index.js";
  import * as Dialog from "$lib/components/ui/dialog/index.js";
  import TruncatedText from "$lib/components/TruncatedText.svelte";
  import { localization } from "$lib/shared/i18n/localization.svelte";
  import type { LibraryEntry } from "../../../bindings/fluowrite/backend/internal/project/models";

  let {
    open,
    projects,
    activeFolder,
    busy,
    error,
    close,
    select,
  }: {
    open: boolean;
    projects: readonly LibraryEntry[] | undefined;
    activeFolder: string | undefined;
    busy: boolean;
    error: string;
    close: () => void;
    select: (folder: string) => void;
  } = $props();
</script>

<Dialog.Root
  {open}
  onOpenChange={(next) => {
    if (!next && !busy) close();
  }}
>
  <Dialog.Content showCloseButton={!busy}>
    <Dialog.Header>
      <Dialog.Title>{localization.t("project.openTitle")}</Dialog.Title>
    </Dialog.Header>
    {#if error}
      <p role="alert" class="text-destructive">{localization.t("project.failed")}: {error}</p>
    {/if}
    {#if projects === undefined && busy}
      <p role="status" class="text-muted-foreground">{localization.t("project.loading")}</p>
    {:else if projects?.length === 0}
      <p role="status" class="text-muted-foreground">{localization.t("project.empty")}</p>
    {:else if projects}
      <ul class="max-h-[45vh] space-y-1 overflow-auto p-1">
        {#each projects as entry (entry.folder)}
          <li>
            <button
              type="button"
              class="grid w-full min-w-0 grid-cols-1 gap-0.5 rounded-md px-2 py-1.5 text-left hover:bg-accent focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none aria-[current=true]:bg-accent"
              aria-current={entry.folder === activeFolder ? "true" : undefined}
              disabled={busy}
              onclick={() => {
                select(entry.folder);
              }}
            >
              <TruncatedText text={entry.title} />
              {#if entry.folder !== entry.title}
                <TruncatedText
                  text={entry.folder}
                  side="start"
                  class="text-xs text-muted-foreground"
                />
              {/if}
            </button>
          </li>
        {/each}
      </ul>
    {/if}
    <Dialog.Footer>
      <Dialog.Close>
        {#snippet child({ props })}
          <Button {...props} type="button" variant="outline" disabled={busy}>
            {localization.t("project.cancel")}
          </Button>
        {/snippet}
      </Dialog.Close>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>
