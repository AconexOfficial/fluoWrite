<script lang="ts">
  import { markdown } from "@codemirror/lang-markdown";
  import { EditorState } from "@codemirror/state";
  import { EditorView, minimalSetup } from "codemirror";
  import { onMount, untrack } from "svelte";

  let { text, label }: { text: string; label: string } = $props();
  let host: HTMLDivElement;
  let view = $state.raw<EditorView>();
  onMount(() => {
    view = new EditorView({
      doc: untrack(() => text),
      parent: host,
      extensions: [
        minimalSetup,
        markdown(),
        EditorState.readOnly.of(true),
        EditorView.editable.of(false),
        EditorView.lineWrapping,
        EditorView.theme({
          "&": { height: "100%", color: "var(--foreground)" },
          ".cm-content": { padding: "1rem" },
          ".cm-scroller": { overflow: "auto" },
        }),
      ],
    });
    return () => view?.destroy();
  });

  $effect(() => {
    view?.contentDOM.setAttribute("aria-label", label);
  });
</script>

<div bind:this={host} class="h-full min-h-0"></div>
