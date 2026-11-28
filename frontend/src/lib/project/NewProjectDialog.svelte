<script lang="ts">
  import * as Dialog from "$lib/components/ui/dialog/index.js";
  import { Button } from "$lib/components/ui/button/index.js";
  import { Input } from "$lib/components/ui/input/index.js";
  import StatusMessage from "$lib/components/StatusMessage.svelte";
  import { stripDisallowedFolderCharacters } from "$lib/shared/folder-name";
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
  let composing = $state(false);
  const name = $derived(title.trim());
  const nameLabel = $derived(localization.t("project.title"));
  const statusID = $props.id();
  const caseInsensitive = $derived(snapshot?.caseInsensitive ?? false);
  const occupied = $derived(
    new Set(snapshot?.occupiedNames?.map((entry) => projectNameKey(entry, caseInsensitive))),
  );
  const status = $derived.by(() => {
    if (!snapshot || !name || composing) return undefined;
    const problem = projectNameProblem(name);
    if (problem === "tooLong") {
      return { category: "error", text: localization.t("project.nameTooLong") } as const;
    }
    if (problem === "reserved") {
      return { category: "warning", text: localization.t("project.nameReserved") } as const;
    }
    if (problem === "finalPeriod") {
      return { category: "warning", text: localization.t("project.nameFinalPeriod") } as const;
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

  function updateTitle(input: HTMLInputElement): void {
    const raw = input.value;
    const filtered = stripDisallowedFolderCharacters(raw);
    if (raw !== filtered) {
      // Keep the caret in place when punctuation is removed mid-name.
      const caret = stripDisallowedFolderCharacters(
        raw.slice(0, input.selectionStart ?? raw.length),
      ).length;
      input.value = filtered;
      input.setSelectionRange(caret, caret);
    }
    title = filtered;
  }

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
    <form onsubmit={submit} class="grid min-w-0 grid-cols-1 gap-4">
      <div class="relative">
        <Input
          aria-label={nameLabel}
          aria-describedby={statusID}
          aria-invalid={status?.category === "error" ? true : undefined}
          placeholder={nameLabel}
          class="pr-9"
          required
          readonly={busy}
          value={title}
          oncompositionstart={() => {
            composing = true;
          }}
          oncompositionend={(event: Event) => {
            composing = false;
            updateTitle(event.currentTarget as HTMLInputElement);
          }}
          oninput={(event: Event) => {
            if (!composing) updateTitle(event.currentTarget as HTMLInputElement);
          }}
        />
        {#if status}
          <span class="pointer-events-none absolute inset-y-0 right-3 flex items-center">
            <StatusMessage category={status.category} />
          </span>
        {/if}
      </div>
      <div class="min-w-0 space-y-1">
        {#if snapshot}
          <Dialog.Description
            dir="rtl"
            class="min-w-0 truncate text-left select-text"
            title={`${snapshot.directory}${name}`}
          >
            <span dir="ltr">{snapshot.directory}{name}</span>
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
