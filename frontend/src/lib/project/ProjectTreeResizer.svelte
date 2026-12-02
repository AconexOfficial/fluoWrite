<script lang="ts">
  import { localization } from "$lib/shared/i18n/localization.svelte";
  import { cn } from "$lib/utils.js";
  import { attachProjectTreeResizer } from "./project-tree-resizer";
  import {
    PROJECT_TREE_WIDTH_DEFAULTS,
    type ProjectTreeWidthController,
  } from "./project-tree-width.svelte";

  interface Props {
    controller: ProjectTreeWidthController;
    controlsId: string;
    class?: string | undefined;
  }

  let { controller, controlsId, class: className }: Props = $props();

  let element = $state<HTMLElement>();

  $effect(() => {
    if (!element) {
      return;
    }
    return attachProjectTreeResizer(element, controller);
  });
</script>

<!-- A focusable separator is the ARIA window-splitter pattern; interactions attach in the component effect. -->
<!-- svelte-ignore a11y_no_noninteractive_tabindex -->
<div
  bind:this={element}
  role="separator"
  aria-label={localization.t("shell.projectTreeWidth")}
  aria-controls={controlsId}
  aria-orientation="vertical"
  aria-valuemin={PROJECT_TREE_WIDTH_DEFAULTS.minWidth}
  aria-valuemax={PROJECT_TREE_WIDTH_DEFAULTS.maxWidth}
  aria-valuenow={controller.width}
  tabindex="0"
  class={cn(
    "pointer-events-auto relative h-full w-full cursor-col-resize touch-none hover:bg-sidebar-border/50 focus-visible:bg-sidebar-primary/15 focus-visible:outline-none",
    className,
  )}
>
  <span
    aria-hidden="true"
    class="pointer-events-none absolute inset-y-0 left-1/2 w-px -translate-x-1/2 bg-sidebar-border/60"
  ></span>
</div>
