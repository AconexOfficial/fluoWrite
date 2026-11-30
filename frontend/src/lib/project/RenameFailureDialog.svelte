<script lang="ts">
  import { Button } from "$lib/components/ui/button/index.js";
  import * as Dialog from "$lib/components/ui/dialog/index.js";
  import StatusMessage from "$lib/components/StatusMessage.svelte";
  import { localization } from "$lib/shared/i18n/localization.svelte";

  let {
    open,
    message,
    acknowledge,
  }: {
    open: boolean;
    message: string;
    acknowledge: () => void;
  } = $props();
</script>

<Dialog.Root
  {open}
  onOpenChange={(next) => {
    if (!next) acknowledge();
  }}
>
  <Dialog.Content
    showCloseButton={false}
    interactOutsideBehavior="ignore"
    escapeKeydownBehavior="ignore"
  >
    <Dialog.Header>
      <Dialog.Title>{localization.t("manuscript.renameFailed")}</Dialog.Title>
      <Dialog.Description>{localization.t("manuscript.renameNotSaved")}</Dialog.Description>
    </Dialog.Header>
    {#if message}
      <StatusMessage category="error" text={message} />
    {/if}
    <Dialog.Footer>
      <Button
        onclick={() => {
          acknowledge();
        }}
      >
        {localization.t("common.ok")}
      </Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>
