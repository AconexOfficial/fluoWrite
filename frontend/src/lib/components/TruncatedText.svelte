<script lang="ts">
  import { cn } from "$lib/utils.js";
  import { clippedTitle } from "$lib/shared/clipped-title";

  let {
    text,
    side = "end",
    class: className,
  }: {
    text: string;
    side?: "start" | "end";
    class?: string;
  } = $props();
</script>

<span
  dir={side === "start" ? "rtl" : undefined}
  class={cn("block min-w-0 truncate", side === "start" && "text-left", className)}
  use:clippedTitle={text}
>
  <span dir={side === "start" ? "ltr" : undefined}>{text}</span>
</span>
