<script lang="ts">
  import * as Dialog from "$lib/components/ui/dialog/index.js";
  import { Button } from "$lib/components/ui/button/index.js";
  import { Input } from "$lib/components/ui/input/index.js";
  import { localization } from "$lib/shared/i18n/localization.svelte";

  let {
    open,
    directory,
    busy,
    error,
    close,
    create,
  }: {
    open: boolean;
    directory: string;
    busy: boolean;
    error: string;
    close: () => void;
    create: (title: string) => void;
  } = $props();

  let title = $state("");
  const name = $derived(title.trim());

  function submit(event: SubmitEvent): void {
    event.preventDefault();
    if (!busy && directory && name) create(name);
  }
</script>

<Dialog.Root
  {open}
  onOpenChange={(next) => {
    if (!next && !busy) close();
  }}
>
  <Dialog.Content showCloseButton={!busy}>
    <Dialog.Header>
      <Dialog.Title>{localization.t("project.new")}</Dialog.Title>
    </Dialog.Header>
    <form onsubmit={submit} class="grid gap-4">
      <label class="grid gap-2 text-sm">
        {localization.t("project.title")}
        <Input required readonly={busy} bind:value={title} />
      </label>
      {#if directory}
        <Dialog.Description class="break-all select-text">{directory}{name}</Dialog.Description>
      {/if}
      {#if error}
        <p role="alert" class="text-destructive">{localization.t("project.failed")}: {error}</p>
      {/if}
      <Dialog.Footer>
        <Dialog.Close>
          {#snippet child({ props })}
            <Button {...props} type="button" variant="outline" disabled={busy}>
              {localization.t("project.cancel")}
            </Button>
          {/snippet}
        </Dialog.Close>
        <Button type="submit" disabled={!name || !directory || busy}>
          {localization.t("project.create")}
        </Button>
      </Dialog.Footer>
    </form>
  </Dialog.Content>
</Dialog.Root>
