<script lang="ts">
  import { Button } from "$lib/components/ui/button/index.js";
  import * as Dialog from "$lib/components/ui/dialog/index.js";
  import { localization } from "$lib/shared/i18n/localization.svelte";
  import type { SaveDecision } from "./unsaved";

  let {
    open,
    choose,
  }: {
    open: boolean;
    choose: (decision: SaveDecision) => void;
  } = $props();
</script>

<Dialog.Root
  {open}
  onOpenChange={(next) => {
    if (!next) choose("cancel");
  }}
>
  <Dialog.Content showCloseButton={false} interactOutsideBehavior="ignore">
    <Dialog.Header>
      <Dialog.Title>{localization.t("project.unsaved")}</Dialog.Title>
      <Dialog.Description>{localization.t("project.unsavedPrompt")}</Dialog.Description>
    </Dialog.Header>
    <Dialog.Footer>
      <Button
        variant="outline"
        onclick={() => {
          choose("cancel");
        }}
      >
        {localization.t("project.cancel")}
      </Button>
      <Button
        variant="destructive"
        onclick={() => {
          choose("discard");
        }}
      >
        {localization.t("project.discard")}
      </Button>
      <Button
        onclick={() => {
          choose("save");
        }}
      >
        {localization.t("project.save")}
      </Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>
