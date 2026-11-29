<script lang="ts">
  import CheckIcon from "@lucide/svelte/icons/check";
  import CircleXIcon from "@lucide/svelte/icons/circle-x";
  import InfoIcon from "@lucide/svelte/icons/info";
  import TriangleAlertIcon from "@lucide/svelte/icons/triangle-alert";
  import type { StatusCategory } from "./status-category";

  const categories = {
    success: { icon: CheckIcon, color: "text-green-700 dark:text-green-400" },
    warning: { icon: TriangleAlertIcon, color: "text-amber-700 dark:text-amber-400" },
    error: { icon: CircleXIcon, color: "text-red-700 dark:text-red-400" },
    info: { icon: InfoIcon, color: "text-blue-700 dark:text-blue-400" },
  };

  let { category, text }: { category: StatusCategory; text?: string } = $props();
  const style = $derived(categories[category]);
  const Icon = $derived(style.icon);
</script>

<span class={["inline-flex", text && "items-start gap-2 leading-5", style.color]}>
  <Icon
    aria-hidden="true"
    class={["size-4 shrink-0", text && (category === "info" ? "mt-[3px]" : "mt-0.5")]
      .filter(Boolean)
      .join(" ")}
  />
  {#if text}<span>{text}</span>{/if}
</span>
