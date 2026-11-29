<script lang="ts">
  import ChevronDownIcon from "@lucide/svelte/icons/chevron-down";
  import PlusIcon from "@lucide/svelte/icons/plus";
  import { DropdownMenu } from "bits-ui";
  import { localization } from "$lib/shared/i18n/localization.svelte";

  let {
    disabled,
    addAtRoot,
    addText,
    startGroup,
  }: {
    disabled: boolean;
    addAtRoot: boolean;
    addText: () => void;
    startGroup: () => void;
  } = $props();

  let openingGroup = false;
  const menuItem = "cursor-default rounded-sm px-2 py-1.5 outline-none data-highlighted:bg-accent";
  const textLabel = $derived(
    localization.t(addAtRoot ? "manuscript.newRootText" : "manuscript.newText"),
  );
</script>

<div class="ml-auto flex items-center rounded-md border border-sidebar-border">
  <button
    type="button"
    aria-label={textLabel}
    title={textLabel}
    {disabled}
    class="flex size-6 items-center justify-center rounded-l-md hover:bg-sidebar-accent disabled:opacity-50"
    onclick={addText}
  >
    <PlusIcon class="size-4" />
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
