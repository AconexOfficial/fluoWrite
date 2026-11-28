<script lang="ts">
  import { markdown } from "@codemirror/lang-markdown";
  import { Compartment, EditorState, type Extension } from "@codemirror/state";
  import { EditorView, minimalSetup } from "codemirror";
  import { onMount, untrack } from "svelte";

  let {
    text,
    label,
    locked,
    edit,
  }: {
    text: string;
    label: string;
    locked: boolean;
    edit: (text: string) => void;
  } = $props();
  let host: HTMLDivElement;
  let view = $state.raw<EditorView>();
  const editing = new Compartment();

  function editingExtensions(readOnly: boolean): Extension {
    return [EditorState.readOnly.of(readOnly), EditorView.editable.of(!readOnly)];
  }

  onMount(() => {
    view = new EditorView({
      doc: untrack(() => text),
      parent: host,
      extensions: [
        minimalSetup,
        markdown(),
        editing.of(editingExtensions(untrack(() => locked))),
        EditorView.lineWrapping,
        EditorView.updateListener.of((update) => {
          if (update.docChanged) edit(update.state.doc.toString());
        }),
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

  $effect(() => {
    view?.dispatch({ effects: editing.reconfigure(editingExtensions(locked)) });
  });
</script>

<div bind:this={host} class="h-full min-h-0"></div>
