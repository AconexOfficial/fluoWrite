<script lang="ts">
  import { DropdownMenu } from "bits-ui";
  import { localization } from "$lib/shared/i18n/localization.svelte";

  let {
    openProject,
    newProject,
    busy,
  }: {
    openProject: () => void;
    newProject: () => void;
    busy: boolean;
  } = $props();
</script>

<DropdownMenu.Root>
  <DropdownMenu.Trigger
    class="rounded-md px-2 py-1 text-sidebar-foreground hover:bg-sidebar-accent"
  >
    {localization.t("project.menu")}
  </DropdownMenu.Trigger>
  <DropdownMenu.Portal>
    <DropdownMenu.Content
      align="start"
      sideOffset={5}
      class="z-50 min-w-40 rounded-md border bg-popover p-1 text-sm text-popover-foreground shadow-md"
    >
      <DropdownMenu.Item
        disabled={busy}
        onSelect={newProject}
        class="cursor-default rounded-sm px-2 py-1.5 outline-none data-highlighted:bg-accent data-disabled:opacity-50"
      >
        {localization.t("project.new")}
      </DropdownMenu.Item>
      <DropdownMenu.Item
        disabled={busy}
        onSelect={openProject}
        class="cursor-default rounded-sm px-2 py-1.5 outline-none data-highlighted:bg-accent data-disabled:opacity-50"
      >
        {localization.t("project.open")}
      </DropdownMenu.Item>
    </DropdownMenu.Content>
  </DropdownMenu.Portal>
</DropdownMenu.Root>
