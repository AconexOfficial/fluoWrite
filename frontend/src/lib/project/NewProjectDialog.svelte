<script lang="ts">
  import * as Dialog from "$lib/components/ui/dialog/index.js";
  import { Button } from "$lib/components/ui/button/index.js";
  import { Input } from "$lib/components/ui/input/index.js";
  import StatusMessage from "$lib/components/StatusMessage.svelte";
  import { localization } from "$lib/shared/i18n/localization.svelte";
  import type { ProjectNameSnapshot } from "../../../bindings/fluowrite/backend/services/models";
  import { projectNameKey, projectNameProblem } from "./project-name";

  let {
    open,
    snapshot,
    lateConflicts,
    busy,
    error,
    close,
    create,
  }: {
    open: boolean;
    snapshot: ProjectNameSnapshot | undefined;
    lateConflicts: readonly string[];
    busy: boolean;
    error: string;
    close: () => void;
    create: (title: string) => void;
  } = $props();

  let title = $state("");
  const name = $derived(title.trim());
  const nameLabel = $derived(localization.t("project.title"));
  const statusID = $props.id();
  const caseInsensitive = $derived(snapshot?.caseInsensitive ?? false);
  const occupied = $derived(
    new Set(snapshot?.occupiedNames?.map((entry) => projectNameKey(entry, caseInsensitive))),
  );
  const status = $derived.by(() => {
    if (!snapshot || !name) return undefined;
    const problem = projectNameProblem(name);
    if (problem === "tooLong") {
      return { category: "error", text: localization.t("project.nameTooLong") } as const;
    }
    if (problem === "invalid") {
      return { category: "error", text: localization.t("project.nameInvalid") } as const;
    }
    const key = projectNameKey(name, caseInsensitive);
    if (lateConflicts.includes(key)) {
      return { category: "error", text: localization.t("project.nameExists") } as const;
    }
    if (occupied.has(key)) {
      return { category: "warning", text: localization.t("project.nameExists") } as const;
    }
    return { category: "success", text: localization.t("project.nameAvailable") } as const;
  });
  const canCreate = $derived(!busy && status?.category === "success");

  function submit(event: SubmitEvent): void {
    event.preventDefault();
    if (canCreate) create(name);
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
      <Dialog.Title>{localization.t("project.newTitle")}</Dialog.Title>
    </Dialog.Header>
    <form onsubmit={submit} class="grid gap-4">
      <div class="relative">
        <Input
          aria-label={nameLabel}
          aria-describedby={statusID}
          aria-invalid={status && status.category !== "success" ? true : undefined}
          placeholder={nameLabel}
          class="pr-9"
          required
          readonly={busy}
          bind:value={title}
        />
        {#if status}
          <span class="pointer-events-none absolute inset-y-0 right-3 flex items-center">
            <StatusMessage category={status.category} />
          </span>
        {/if}
      </div>
      <div class="space-y-1">
        {#if snapshot}
          <Dialog.Description class="break-all select-text">
            {snapshot.directory}{name}
          </Dialog.Description>
        {/if}
        <div id={statusID} role="status" aria-atomic="true" class="min-h-5 text-sm">
          {#if status}
            <StatusMessage category={status.category} text={status.text} />
          {/if}
        </div>
      </div>
      {#if error}
        <div role="alert">
          <StatusMessage category="error" text={`${localization.t("project.failed")}: ${error}`} />
        </div>
      {/if}
      <Dialog.Footer>
        <Dialog.Close>
          {#snippet child({ props })}
            <Button {...props} type="button" variant="outline" disabled={busy}>
              {localization.t("project.cancel")}
            </Button>
          {/snippet}
        </Dialog.Close>
        <Button type="submit" disabled={!canCreate}>
          {localization.t("project.create")}
        </Button>
      </Dialog.Footer>
    </form>
  </Dialog.Content>
</Dialog.Root>
