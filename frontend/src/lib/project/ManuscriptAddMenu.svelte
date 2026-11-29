<script lang="ts">
  import ChevronDownIcon from "@lucide/svelte/icons/chevron-down";
  import GroupIcon from "@lucide/svelte/icons/group";
  import PlusIcon from "@lucide/svelte/icons/plus";
  import TriangleAlertIcon from "@lucide/svelte/icons/triangle-alert";
  import { DropdownMenu } from "bits-ui";
  import { localization } from "$lib/shared/i18n/localization.svelte";

  let {
    disabled,
    addAtRoot,
    hasSelection,
    canGroup,
    addText,
    startGroup,
    startGrouping,
  }: {
    disabled: boolean;
    addAtRoot: boolean;
    hasSelection: boolean;
    canGroup: boolean;
    addText: () => void;
    startGroup: () => void;
    startGrouping: () => void;
  } = $props();

  let openingGroup = false;
  const groupHintId = $props.id();
  const menuItem = "cursor-default rounded-sm px-2 py-1.5 outline-none data-highlighted:bg-accent";
  const textLabel = $derived(
    localization.t(addAtRoot ? "manuscript.newRootText" : "manuscript.newText"),
  );
  const primaryGroups = $derived(addAtRoot && canGroup);
  const groupLabel = $derived(localization.t("manuscript.groupSelection"));
  const groupHint = $derived(localization.t("manuscript.invalidGroupSelection"));
</script>

<div class="ml-auto flex items-center rounded-md border border-sidebar-border">
  <button
    type="button"
    aria-label={primaryGroups ? groupLabel : textLabel}
    title={primaryGroups ? groupLabel : textLabel}
    {disabled}
    class="flex size-6 items-center justify-center rounded-l-md hover:bg-sidebar-accent disabled:opacity-50"
    onclick={primaryGroups ? startGrouping : addText}
  >
    {#if primaryGroups}
      <GroupIcon class="size-4" />
    {:else}
      <PlusIcon class="size-4" />
    {/if}
  </button>
  <DropdownMenu.Root>
    <DropdownMenu.Trigger
      aria-label={localization.t("manuscript.add")}
      {disabled}
      class="flex h-6 w-5 items-center justify-center rounded-r-md border-l border-sidebar-border hover:bg-sidebar-accent disabled:opacity-50"
    >
      <ChevronDownIcon class="size-3" />
    </DropdownMenu.Trigger>
    <DropdownMenu.Portal>
      <DropdownMenu.Content
        align="end"
        sideOffset={5}
        class="z-50 min-w-32 rounded-md border bg-popover p-1 text-sm text-popover-foreground shadow-md"
        onCloseAutoFocus={(event) => {
          if (!openingGroup) return;
          event.preventDefault();
          openingGroup = false;
        }}
      >
        <DropdownMenu.Item class={menuItem} onSelect={addText}>
          {textLabel}
        </DropdownMenu.Item>
        {#if hasSelection}
          <DropdownMenu.Item
            onSelect={(event) => {
              if (!canGroup) {
                event.preventDefault();
                return;
              }
              openingGroup = true;
              startGrouping();
            }}
          >
            {#snippet child({ props })}
              <div
                {...props}
                class="{menuItem} group aria-disabled:text-muted-foreground"
                aria-label={groupLabel}
                aria-disabled={!canGroup}
                aria-describedby={canGroup ? undefined : groupHintId}
              >
                <span class="flex items-center gap-2">
                  {groupLabel}
                  {#if !canGroup}
                    <TriangleAlertIcon class="size-4" aria-hidden="true" />
                  {/if}
                </span>
                {#if !canGroup}
                  <span
                    id={groupHintId}
                    class="sr-only max-w-52 text-xs group-hover:not-sr-only group-focus:not-sr-only"
                  >
                    {groupHint}
                  </span>
                {/if}
              </div>
            {/snippet}
          </DropdownMenu.Item>
        {/if}
        <DropdownMenu.Item
          class={menuItem}
          onSelect={() => {
            openingGroup = true;
            startGroup();
          }}
        >
          {localization.t(addAtRoot ? "manuscript.newRootGroup" : "manuscript.newGroup")}
        </DropdownMenu.Item>
      </DropdownMenu.Content>
    </DropdownMenu.Portal>
  </DropdownMenu.Root>
</div>
