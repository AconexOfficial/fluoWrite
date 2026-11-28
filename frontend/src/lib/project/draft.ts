export interface ChapterDraft {
  path: string;
  original: string;
  text: string;
  separator: "\n" | "\r\n" | "\r";
}

export function chapterDraft(path: string, text: string): ChapterDraft {
  const firstBreak = /\r\n|\r|\n/.exec(text)?.[0];
  const separator = firstBreak === "\r\n" || firstBreak === "\r" ? firstBreak : "\n";
  return { path, original: text, text, separator };
}

export function editDraft(draft: ChapterDraft, text: string): string {
  // CodeMirror uses LF internally. Undo back to the baseline preserves the original bytes.
  if (text === draft.original.replace(/\r\n?/g, "\n")) return draft.original;
  return text.replaceAll("\n", draft.separator);
}
