<script lang="ts">
  import * as Dialog from "$lib/components/ui/dialog/index.js";
  import { Button } from "$lib/components/ui/button/index.js";
  import { Input } from "$lib/components/ui/input/index.js";
  import { localization } from "$lib/shared/i18n/localization.svelte";

  let {
    open = $bindable(false),
    create,
  }: {
    open: boolean;
    create: (title: string) => void;
  } = $props();

  let title = $state("");

  function submit(event: SubmitEvent): void {
    event.preventDefault();
    const name = title.trim();
    if (!name) return;
    title = "";
    open = false;
    create(name);
  }
</script>

<Dialog.Root bind:open>
  <Dialog.Content>
    <Dialog.Header>
      <Dialog.Title>{localization.t("project.new")}</Dialog.Title>
    </Dialog.Header>
    <form onsubmit={submit} class="grid gap-4">
      <label class="grid gap-2 text-sm">
        {localization.t("project.title")}
        <Input required bind:value={title} />
      </label>
      <Dialog.Footer>
        <Dialog.Close>
          {#snippet child({ props })}
            <Button {...props} type="button" variant="outline">
              {localization.t("project.cancel")}
            </Button>
          {/snippet}
        </Dialog.Close>
        <Button type="submit" disabled={!title.trim()}>
          {localization.t("project.chooseParent")}
        </Button>
      </Dialog.Footer>
    </form>
  </Dialog.Content>
</Dialog.Root>
