<script lang="ts">
  import ChevronDownIcon from "@lucide/svelte/icons/chevron-down";
  import GroupIcon from "@lucide/svelte/icons/group";
  import PlusIcon from "@lucide/svelte/icons/plus";
  import { DropdownMenu } from "bits-ui";
  import StatusMessage from "$lib/components/StatusMessage.svelte";
  import { localization } from "$lib/shared/i18n/localization.svelte";
  import {
    guardMenuTriggerClick,
    guardMenuTriggerKey,
    guardMenuTriggerPointer,
  } from "$lib/frame/menu-trigger-guard";

  let {
    disabled,
    pointerBlocked,
    activationBlocked,
    keyboardBlocked,
    primaryGroups,
    hasSelection,
    canGroup,
    addText,
    startGroup,
    startGrouping,
  }: {
    disabled: boolean;
    pointerBlocked: () => boolean;
    activationBlocked: () => boolean;
    keyboardBlocked: () => boolean;
    primaryGroups: boolean;
    hasSelection: boolean;
    canGroup: boolean;
    addText: () => void;
    startGroup: () => void;
    startGrouping: () => void;
  } = $props();

  let openingCreation = false;
  const groupHintId = $props.id();
  const menuItem = "cursor-default rounded-sm px-2 py-1.5 outline-none data-highlighted:bg-accent";
  const textLabel = $derived(localization.t("manuscript.newText"));
  const groupLabel = $derived(localization.t("manuscript.groupSelection"));
  const groupHint = $derived(localization.t("manuscript.invalidGroupSelection"));

  function selectText(): void {
    openingCreation = true;
    addText();
  }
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
    <span
      class="contents"
      onpointerdowncapture={(event) => {
        guardMenuTriggerPointer(event, pointerBlocked());
      }}
      onkeydowncapture={(event) => {
        guardMenuTriggerKey(event, keyboardBlocked());
      }}
      onclickcapture={(event) => {
        guardMenuTriggerClick(event, activationBlocked());
      }}
    >
      <DropdownMenu.Trigger
        aria-label={localization.t("manuscript.add")}
        {disabled}
        class="flex h-6 w-5 items-center justify-center rounded-r-md border-l border-sidebar-border hover:bg-sidebar-accent disabled:opacity-50"
      >
        <ChevronDownIcon class="size-3" />
      </DropdownMenu.Trigger>
    </span>
    <DropdownMenu.Portal>
      <DropdownMenu.Content
        align="end"
        sideOffset={5}
        class="z-50 min-w-32 rounded-md border bg-popover p-1 text-sm text-popover-foreground shadow-md"
        onCloseAutoFocus={(event) => {
          if (!openingCreation) return;
          event.preventDefault();
          openingCreation = false;
        }}
      >
        <DropdownMenu.Item class={[menuItem, !primaryGroups && "font-bold"]} onSelect={selectText}>
          {textLabel}
        </DropdownMenu.Item>
        {#if hasSelection}
          <DropdownMenu.Item
            onSelect={(event) => {
              if (!canGroup) {
                event.preventDefault();
                return;
              }
              openingCreation = true;
              startGrouping();
            }}
          >
            {#snippet child({ props })}
              <div
                {...props}
                class="{menuItem} group relative aria-disabled:text-muted-foreground"
                class:font-bold={primaryGroups}
                aria-label={groupLabel}
                aria-disabled={!canGroup}
                aria-describedby={canGroup ? undefined : groupHintId}
              >
                <span class="flex items-center gap-2">
                  {groupLabel}
                  {#if !canGroup}
                    <StatusMessage category="info" />
                  {/if}
                </span>
                {#if !canGroup}
                  <div
                    id={groupHintId}
                    role="tooltip"
                    class="invisible absolute top-0 left-full z-10 w-max max-w-52 pl-1 text-xs group-hover:visible group-focus:visible"
                  >
                    <div class="rounded-md border bg-popover px-2 py-1.5 shadow-md">
                      <StatusMessage category="info" text={groupHint} />
                    </div>
                  </div>
                {/if}
              </div>
            {/snippet}
          </DropdownMenu.Item>
        {/if}
        <DropdownMenu.Item
          class={menuItem}
          onSelect={() => {
            openingCreation = true;
            startGroup();
          }}
        >
          {localization.t("manuscript.newGroup")}
        </DropdownMenu.Item>
      </DropdownMenu.Content>
    </DropdownMenu.Portal>
  </DropdownMenu.Root>
</div>
