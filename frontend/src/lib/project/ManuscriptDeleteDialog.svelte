<script lang="ts">
  import { Button } from "$lib/components/ui/button/index.js";
  import * as Dialog from "$lib/components/ui/dialog/index.js";
  import { localization } from "$lib/shared/i18n/localization.svelte";

  let {
    count,
    includesOpenText,
    choose,
  }: {
    count: number;
    includesOpenText: boolean;
    choose: (confirmed: boolean) => void;
  } = $props();
</script>

<Dialog.Root
  open
  onOpenChange={(open) => {
    if (!open) choose(false);
  }}
>
  <Dialog.Content showCloseButton={false} interactOutsideBehavior="ignore">
    <Dialog.Header>
      <Dialog.Title>{localization.t("manuscript.deleteSelection")}</Dialog.Title>
      <Dialog.Description>
        {localization.t("manuscript.deletePrompt", { count })}
        {#if includesOpenText}
          {localization.t("manuscript.deleteOpenText")}
        {/if}
      </Dialog.Description>
    </Dialog.Header>
    <Dialog.Footer>
      <Button
        variant="outline"
        onclick={() => {
          choose(false);
        }}
      >
        {localization.t("project.cancel")}
      </Button>
      <Button
        variant="destructive"
        onclick={() => {
          choose(true);
        }}
      >
        {localization.t("manuscript.delete")}
      </Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>
