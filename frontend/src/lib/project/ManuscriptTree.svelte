<script lang="ts">
  import ChevronRightIcon from "@lucide/svelte/icons/chevron-right";
  import FileTextIcon from "@lucide/svelte/icons/file-text";
  import FolderIcon from "@lucide/svelte/icons/folder";
  import TriangleAlertIcon from "@lucide/svelte/icons/triangle-alert";
  import { onDestroy, tick } from "svelte";
  import { SvelteSet } from "svelte/reactivity";
  import StatusMessage from "$lib/components/StatusMessage.svelte";
  import {
    blockAt,
    blockName,
    shiftCollapsedKeys,
    type CreationDraft,
    type GroupSpan,
    type ManuscriptBlock,
  } from "./manuscript";
  import { localization } from "$lib/shared/i18n/localization.svelte";
  import { dragMoveSources, keyboardMove, type ManuscriptMove } from "./manuscript-move";
  import { boundaryMove, outsideSource } from "./manuscript-drop";
  import { creationPointerAction } from "./creation";
  import {
    normalizeBlockName,
    renameBlurAction,
    renamePointerAction,
    renameTargets,
    type BlockNameProblem,
    type RenameTarget,
  } from "./rename";

  let {
    blocks,
    selected,
    activePath,
    busy,
    clipboardRetry,
    activationBlocked,
    pointerBlocked,
    modalPointerBlocked,
    onNamingPointerSequence,
    creationDraft,
    editCreation,
    submitCreation,
    cancelCreation,
    openText,
    moveBlock,
    explainBlockedMove,
    deleteSelection,
    selectMany,
    copySelection,
    pasteSelection,
    exportChanges,
    setExport,
    renameBlock,
    onRenameSettled,
    renameOpen = $bindable(false),
    renameBusy = $bindable(false),
  }: {
    blocks: ManuscriptBlock[];
    selected: number[][];
    activePath: string | undefined;
    busy: boolean;
    clipboardRetry: boolean;
    activationBlocked: () => boolean;
    pointerBlocked: () => boolean;
    modalPointerBlocked: boolean;
    onNamingPointerSequence: (outsideNaming: boolean) => void;
    creationDraft: CreationDraft | undefined;
    editCreation: (title: string) => void;
    submitCreation: () => void;
    cancelCreation: () => void;
    openText: (path: string) => void;
    moveBlock: (move: ManuscriptMove, reveal: boolean, sources: number[][]) => void;
    explainBlockedMove: () => void;
    deleteSelection: () => void;
    selectMany: (addresses: number[][]) => void;
    copySelection: () => Promise<void>;
    pasteSelection: () => Promise<void>;
    exportChanges: ReadonlyMap<string, boolean>;
    setExport: (path: string, original: boolean, include: boolean) => void;
    renameBlock: (id: string, title: string) => Promise<boolean>;
    onRenameSettled: (saved: boolean) => void;
    renameOpen?: boolean;
    renameBusy?: boolean;
  } = $props();

  const collapsed = new SvelteSet<string>();
  // Pointer targets stay enabled during naming so an outside press still
  // reaches the window handler; their actions check rowsLocked before changing
  // the tree.
  const rowsLocked = $derived(busy || creationDraft !== undefined || renameOpen);
  const selectedKeys = $derived(new Set(selected.map((address) => address.join("."))));
  const visible = $derived(visibleAddresses(blocks, []));
  const firstVisibleKey = $derived(visible[0]?.join("."));
  const lastVisibleKey = $derived(visible.at(-1)?.join("."));
  const indentationEdges = $derived(
    Object.fromEntries(
      visible.map((address, index) => {
        const previous = visible[index - 1];
        const next = visible[index + 1];
        return [
          address.join("."),
          {
            top: previous !== undefined && previous.length > address.length,
            bottom: next !== undefined && next.length > address.length,
          },
        ];
      }),
    ),
  );
  let outlineRoot = $state<HTMLDivElement>();
  let rangeAnchor: string | undefined;
  let highlighted = $state<string>();
  let lastHighlighted: string | undefined;
  let dragSources: number[][] | undefined;
  let blockedDrag = $state(false);
  let copyWarning = $state(false);
  let copyWarningTimer: ReturnType<typeof setTimeout> | undefined;
  const treeWarning = $derived(blockedDrag || copyWarning);
  let dropPreview = $state<{ move: ManuscriptMove; top: number }>();

  const copyWarningDuration = 500; // Long enough to notice without delaying input.

  onDestroy(() => {
    clearTimeout(copyWarningTimer);
    // If the tree unmounts, do not leave App-level transition guards latched
    // after the field no longer exists.
    renameOpen = false;
    renameBusy = false;
  });

  const renameStatusID = $props.id();
  const creationStatusID = `${renameStatusID}-creation`;
  let renameQueue = $state.raw<RenameTarget[]>([]);
  let renameIndex = $state(0);
  let renameTitle = $state("");
  let renameField = $state<HTMLLabelElement>();
  let creationField = $state<HTMLLabelElement>();
  let pointerDownInRename = false;
  let pointerOutsideRename = false;
  let renameFailed = false;
  let finishAfterSubmit = false;
  let focusAfterFinish = true;
  let renameSwitching = false;

  const renameTarget = $derived(renameQueue[renameIndex]);
  const normalizedRename = $derived(normalizeBlockName(renameTitle));
  const renameProblem = $derived(normalizedRename.problem);
  const renameMessage = $derived(nameProblemMessage(renameProblem));
  const normalizedCreation = $derived(
    creationDraft ? normalizeBlockName(creationDraft.title) : undefined,
  );
  const creationProblem = $derived(normalizedCreation?.problem);
  const creationMessage = $derived(nameProblemMessage(creationProblem));

  function nameProblemMessage(problem: BlockNameProblem | undefined): string {
    if (problem === "control") return localization.t("manuscript.renameControl");
    if (problem === "tooLong") return localization.t("manuscript.renameTooLong");
    return "";
  }
  const renameKey = $derived(renameTarget?.address.join("."));

  function startDrag(event: DragEvent): void {
    const key = rowKey(event.target);
    if (rowsLocked || pointerBlocked() || key === undefined || !event.dataTransfer) {
      event.preventDefault();
      return;
    }
    dragSources = dragMoveSources(key.split(".").map(Number), selected);
    blockedDrag = dragSources === undefined;
    event.dataTransfer.effectAllowed = "move";
    event.dataTransfer.setData("application/x-fluowrite-manuscript", key);
    if (selectedKeys.has(key) && selected.length > 1) setSelectionDragImage(event.dataTransfer);
  }

  function setSelectionDragImage(transfer: DataTransfer): void {
    const preview = document.createElement("div");
    preview.setAttribute("aria-hidden", "true");
    preview.className =
      "pointer-events-none fixed top-0 right-full w-max max-w-64 rounded-md border bg-popover px-3 py-2 text-sm text-popover-foreground shadow-md";
    const ordered = selected.toSorted((left, right) =>
      left.join(".").localeCompare(right.join("."), undefined, { numeric: true }),
    );
    const baseDepth = Math.min(...ordered.map((address) => address.length));
    for (const address of ordered) {
      const block = blockAt(blocks, address);
      if (!block) continue;
      const row = document.createElement("div");
      row.className = "truncate";
      row.style.paddingInlineStart = `${String((address.length - baseDepth) * 0.75)}rem`;
      row.textContent = blockName(block);
      preview.append(row);
    }
    document.body.append(preview);
    transfer.setDragImage(preview, 12, 12);
    requestAnimationFrame(() => {
      preview.remove();
    });
  }

  function endDrag(): void {
    dragSources = undefined;
    blockedDrag = false;
    dropPreview = undefined;
  }

  function previewDrop(event: DragEvent): void {
    dropPreview = undefined;
    if (!outlineRoot || rowsLocked) return;
    if (blockedDrag) {
      // Receive the drop so we can explain why no move was performed.
      event.preventDefault();
      if (event.dataTransfer) event.dataTransfer.dropEffect = "move";
      return;
    }
    const dragSource = dragSources?.[0];
    if (!dragSources || !dragSource) return;
    const row = event.target instanceof Element ? event.target.closest("[data-row-address]") : null;
    const key = rowKey(row);
    const index = visible.findIndex((address) => address.join(".") === key);
    const address = visible[index];
    if (!row || !address) return;
    const rect = row.getBoundingClientRect();
    const root = outlineRoot.getBoundingClientRect();
    const fraction = (event.clientY - rect.top) / rect.height;
    const block = blockAt(blocks, address);
    let move: ManuscriptMove | undefined;
    let top = rect.top;
    if (block?.type === "group" && fraction >= 0.25 && fraction <= 0.75) {
      move = { source: dragSource, target: address, position: "inside" };
    } else if (fraction < 0.5) {
      move = { source: dragSource, target: address, position: "before" };
    } else {
      const indent = parseFloat(getComputedStyle(document.documentElement).fontSize) * 1.3125;
      const depth = Math.floor((event.clientX - root.left) / indent) + 1;
      move = boundaryMove(dragSource, address, visible[index + 1], depth);
      top = rect.bottom;
    }
    if (!move) return;
    const destination = move;
    if (dragSources.some((source) => !outsideSource({ ...destination, source }))) return;
    event.preventDefault();
    if (event.dataTransfer) event.dataTransfer.dropEffect = "move";
    dropPreview = { move, top: top - root.top };
  }

  function dropBlock(event: DragEvent): void {
    if (blockedDrag) {
      event.preventDefault();
      endDrag();
      explainBlockedMove();
      return;
    }
    previewDrop(event);
    const move = dropPreview?.move;
    const sources = dragSources;
    endDrag();
    if (move && sources) moveBlock(move, false, sources);
  }

  function highlight(key: string): void {
    highlighted = key;
    lastHighlighted = key;
  }

  function handlePointerMove(event: PointerEvent): void {
    if (!(event.target instanceof Element)) return;
    const key = rowKey(event.target);
    if (key !== undefined) highlight(key);
    else highlighted = undefined;
  }

  function rowKey(target: EventTarget | null): string | undefined {
    return target instanceof Element
      ? (target.closest("[data-row-address]")?.getAttribute("data-row-address") ?? undefined)
      : undefined;
  }

  function navigationIndex(): number {
    let key = highlighted ?? lastHighlighted;
    while (key !== undefined) {
      const index = visible.findIndex((row) => row.join(".") === key);
      if (index !== -1) return index;
      const separator = key.lastIndexOf(".");
      key = separator === -1 ? undefined : key.slice(0, separator);
    }
    return -1;
  }

  function visibleAddresses(children: ManuscriptBlock[], parent: number[]): number[][] {
    return children.flatMap((block, index) => {
      const address = [...parent, index];
      if (block.type === "group" && !collapsed.has(address.join("."))) {
        return [address, ...visibleAddresses(block.children, address)];
      }
      return [address];
    });
  }

  function activateRow(event: MouseEvent | KeyboardEvent, address: number[]): void {
    if (rowsLocked || activationBlocked()) return;
    if (event instanceof MouseEvent && event.detail > 1) return;
    const key = address.join(".");
    if (event.shiftKey) {
      const anchor = rangeAnchor ?? selected[0]?.join(".");
      const start = visible.findIndex((row) => row.join(".") === anchor);
      const end = visible.findIndex((row) => row.join(".") === key);
      const from = start === -1 ? end : start;
      rangeAnchor = visible[from]?.join(".");
      selectMany(visible.slice(Math.min(from, end), Math.max(from, end) + 1));
    } else if (event.ctrlKey || event.metaKey) {
      rangeAnchor = key;
      selectMany(
        selectedKeys.has(key)
          ? selected.filter((row) => row.join(".") !== key)
          : [...selected, address],
      );
    } else {
      rangeAnchor = undefined;
      selectMany(selected.length === 1 && selectedKeys.has(key) ? [] : [address]);
    }
  }

  function clearSelection(): void {
    rangeAnchor = undefined;
    selectMany([]);
  }

  function handlePanelClick(event: MouseEvent): void {
    pointerDownInRename = false;
    if (!outlineRoot) return;
    if (event.target === outlineRoot || event.target === outlineRoot.parentElement) {
      if (rowsLocked || activationBlocked()) return;
      clearSelection();
      outlineRoot.focus();
    }
  }

  export function expandParent(address: readonly number[]): void {
    for (let depth = 1; depth < address.length; depth++) {
      collapsed.delete(address.slice(0, depth).join("."));
    }
  }

  function remapCollapsed(parent: readonly number[], start: number, count: number): void {
    const keys = shiftCollapsedKeys(collapsed, parent, start, count);
    collapsed.clear();
    for (const key of keys) collapsed.add(key);
  }

  export function revealInsertion(address: readonly number[]): void {
    rangeAnchor = undefined;
    remapCollapsed(address.slice(0, -1), address.at(-1) ?? 0, 1);
    expandParent(address);
  }

  export function revealPaste(addresses: readonly number[][]): void {
    const first = addresses[0];
    if (!first?.length) return;
    rangeAnchor = undefined;
    remapCollapsed(first.slice(0, -1), first.at(-1) ?? 0, addresses.length);
    expandParent(first);
    if (outlineRoot?.contains(document.activeElement)) {
      outlineRoot.focus({ preventScroll: true });
    }
    showRow(first);
  }

  /** Briefly warns in place without locking input or moving focus. */
  export function flashInvalidCopy(): void {
    copyWarning = true;
    clearTimeout(copyWarningTimer);
    copyWarningTimer = setTimeout(() => {
      copyWarning = false;
    }, copyWarningDuration);
  }

  export function revealGrouping({ address, indices }: GroupSpan): void {
    rangeAnchor = undefined;
    const parent = address.slice(0, -1);
    const start = address.at(-1) ?? 0;
    const shifted: string[] = [];
    for (const key of collapsed) {
      const current = key.split(".").map(Number);
      const index = current[parent.length];
      if (index === undefined || index < start) continue;
      if (!parent.every((part, depth) => current[depth] === part)) continue;
      collapsed.delete(key);
      const offset = indices.findIndex((selectedIndex) => selectedIndex >= index);
      if (offset !== -1 && indices[offset] === index) {
        shifted.push([...address, offset, ...current.slice(address.length)].join("."));
      } else {
        current[parent.length] = index - (offset === -1 ? indices.length : offset) + 1;
        shifted.push(current.join("."));
      }
    }
    for (const key of shifted) collapsed.add(key);
    expandParent(address);
  }

  function focusCreationInput(input: HTMLInputElement): void {
    requestAnimationFrame(() => {
      if (input.isConnected) input.focus();
    });
  }

  export function revealMove(
    remapAddress: (address: number[]) => number[] | undefined,
    reveal: number[] | undefined,
  ): void {
    const remap = (key: string): string | undefined =>
      remapAddress(key.split(".").map(Number))?.join(".");
    const keys = Array.from(collapsed, remap);
    collapsed.clear();
    for (const key of keys) {
      if (key !== undefined) collapsed.add(key);
    }
    if (rangeAnchor !== undefined) rangeAnchor = remap(rangeAnchor);
    if (lastHighlighted !== undefined) lastHighlighted = remap(lastHighlighted);
    if (highlighted !== undefined) highlighted = remap(highlighted);
    if (reveal) {
      expandParent(reveal);
      if (outlineRoot?.contains(document.activeElement)) showRow(reveal);
    }
  }

  function toggleGroup(key: string, expanded: boolean): void {
    if (rowsLocked || activationBlocked()) return;
    if (!expanded) {
      collapsed.delete(key);
      return;
    }
    collapsed.add(key);
  }

  function isBlankName(block: ManuscriptBlock): boolean {
    return blockName(block).trim() === "";
  }

  function accessibleName(block: ManuscriptBlock): string {
    if (!isBlankName(block)) return blockName(block);
    return localization.t(
      block.type === "group" ? "manuscript.blankGroupName" : "manuscript.blankTextName",
    );
  }

  function beginRename(): void {
    if (rowsLocked || selected.length === 0) return;
    const targets = renameTargets(blocks, selected);
    const first = targets[0];
    if (!first) return;
    for (const target of targets) expandParent(target.address);
    renameQueue = targets;
    renameIndex = 0;
    renameTitle = first.name;
    finishAfterSubmit = false;
    focusAfterFinish = true;
    pointerDownInRename = false;
    pointerOutsideRename = false;
    renameFailed = false;
    renameSwitching = false;
    renameOpen = true;
    void tick().then(() => {
      showRow(first.address);
    });
  }

  function focusRenameInput(input: HTMLInputElement): void {
    requestAnimationFrame(() => {
      if (!input.isConnected || !renameOpen) return;
      input.focus();
      const end = input.value.length;
      input.setSelectionRange(end, end);
    });
  }

  function restoreTreeFocus(address: readonly number[] | undefined): void {
    if (!address) return;
    void tick().then(() => {
      outlineRoot?.focus({ preventScroll: true });
      showRow([...address]);
    });
  }

  function stopRename(restoreFocus: boolean, address = renameTarget?.address): void {
    if (!renameOpen && renameQueue.length === 0) return;
    const focusAddress = address;
    renameOpen = false;
    renameQueue = [];
    renameIndex = 0;
    renameTitle = "";
    finishAfterSubmit = false;
    pointerDownInRename = false;
    pointerOutsideRename = false;
    renameFailed = false;
    renameSwitching = false;
    if (restoreFocus) restoreTreeFocus(focusAddress);
  }

  /** Cancels the current edit without saving and ends the rename sequence. */
  export function cancelRename(restoreFocus = false): void {
    if (renameBusy) {
      finishAfterSubmit = true;
      focusAfterFinish = false;
      return;
    }
    stopRename(restoreFocus);
  }

  function finishRename(restoreFocus: boolean): void {
    stopRename(restoreFocus);
  }

  function advanceRename(): void {
    const nextIndex = renameIndex + 1;
    const next = renameQueue[nextIndex];
    if (!next) {
      finishRename(true);
      return;
    }
    renameSwitching = true;
    renameIndex = nextIndex;
    renameTitle = next.name;
    expandParent(next.address);
    const nextKey = next.address.join(".");
    void tick().then(() => {
      if (!renameOpen || renameKey !== nextKey) {
        renameSwitching = false;
        return;
      }
      const input = renameField?.querySelector<HTMLInputElement>("input");
      if (input) {
        input.focus();
        input.setSelectionRange(input.value.length, input.value.length);
      }
      showRow(next.address);
      requestAnimationFrame(() => {
        renameSwitching = false;
      });
    });
  }

  function completeRenameStep(mode: "advance" | "finish", restoreFocus: boolean): void {
    if (mode === "advance") advanceRename();
    else finishRename(restoreFocus);
  }

  function finishWasRequested(): boolean {
    return finishAfterSubmit;
  }

  async function submitRename(mode: "advance" | "finish", restoreFocus = true): Promise<void> {
    const target = renameTarget;
    if (!renameOpen || busy || renameBusy || !target || renameProblem) return;
    const title = normalizedRename.title;
    if (title === target.name) {
      completeRenameStep(mode, restoreFocus);
      return;
    }

    renameBusy = true;
    renameFailed = false;
    finishAfterSubmit = false;
    focusAfterFinish = mode === "finish" && restoreFocus;
    const saved = await renameBlock(target.id, title).finally(() => {
      renameBusy = false;
    });
    if (!saved) {
      renameFailed = true;
      finishAfterSubmit = false;
      // Keep the field and its text available for retry, including when an
      // outside press interrupted an in-flight Tab or Enter save.
      onRenameSettled(false);
      return;
    }
    renameFailed = false;
    if (mode === "finish" || finishWasRequested()) finishRename(focusAfterFinish);
    else advanceRename();
    onRenameSettled(true);
  }

  function handleRenameKeydown(event: KeyboardEvent): void {
    if (event.isComposing || event.altKey || event.ctrlKey || event.metaKey) return;
    if (busy || renameBusy) {
      if (event.key === "Tab" || event.key === "Enter" || event.key === "Escape") {
        event.preventDefault();
      }
      return;
    }
    switch (event.key) {
      case "Escape":
        event.preventDefault();
        cancelRename(true);
        return;
      case "Tab":
        event.preventDefault();
        void submitRename("advance");
        return;
      case "Enter":
        event.preventDefault();
        void submitRename("finish");
        return;
    }
  }

  function handleRenameBlur(event: FocusEvent): void {
    if (!renameOpen) return;
    const next = event.relatedTarget;
    if (next instanceof Node && renameField?.contains(next)) return;
    const action = renameBlurAction(
      pointerDownInRename,
      pointerOutsideRename,
      renameBusy,
      renameSwitching,
      renameProblem !== undefined,
      renameFailed,
      modalPointerBlocked,
    );
    if (action === "cancel") cancelRename(false);
  }

  function handleWindowPointerDown(event: PointerEvent): void {
    if (event.button !== 0) return;
    if (modalPointerBlocked) {
      onNamingPointerSequence(false);
      return;
    }
    if (renameOpen) {
      const inside =
        renameField !== undefined &&
        event.target instanceof Node &&
        renameField.contains(event.target);
      onNamingPointerSequence(!inside);
      pointerDownInRename = inside;
      pointerOutsideRename = !inside;
      const action = renamePointerAction(inside, renameBusy, renameProblem !== undefined);
      if (action === "finishAfterSubmit") {
        finishAfterSubmit = true;
        focusAfterFinish = false;
      } else if (action === "submit") {
        focusAfterFinish = false;
        void submitRename("finish", false);
      }
      return;
    }
    if (creationDraft) {
      const inside =
        creationField !== undefined &&
        event.target instanceof Node &&
        creationField.contains(event.target);
      onNamingPointerSequence(!inside);
      const action = creationPointerAction(inside, busy, creationProblem !== undefined);
      if (action === "submit") submitCreation();
      return;
    }
    onNamingPointerSequence(false);
  }

  async function runClipboardCommand(
    command: () => Promise<void>,
    restoreFocus: boolean,
  ): Promise<void> {
    const focused = document.activeElement;
    // Row controls are disabled while the operation runs, so hold focus on the
    // container to keep the shortcut target and keyboard navigation alive.
    outlineRoot?.focus({ preventScroll: true });
    try {
      await command();
    } finally {
      // Only return focus when the operation left it on the container; a user
      // who moved focus elsewhere during the save keeps their new target.
      if (
        restoreFocus &&
        document.activeElement === outlineRoot &&
        focused instanceof HTMLElement &&
        focused.isConnected
      ) {
        focused.focus({ preventScroll: true });
      }
    }
  }

  function handleClipboardShortcut(event: KeyboardEvent): boolean {
    if (!(event.ctrlKey || event.metaKey) || event.altKey || event.shiftKey) return false;
    const key = event.key.toLowerCase();
    if (key !== "c" && key !== "v") return false;
    // Editable controls keep their native clipboard behavior.
    if (
      event.target instanceof Element &&
      event.target.closest("input, textarea, select, [contenteditable]")
    )
      return false;
    if (rowsLocked && !(key === "v" && clipboardRetry)) return false;
    if (selected.length === 0) return false;
    event.preventDefault();
    if (event.repeat) return true;
    if (key === "c") void runClipboardCommand(copySelection, true);
    else void runClipboardCommand(pasteSelection, false);
    return true;
  }

  function navigate(event: KeyboardEvent): void {
    if (!(event.target instanceof Node) || !outlineRoot?.contains(event.target)) return;
    if (event.isComposing || event.defaultPrevented) return;
    if (event.key === "Escape" && !busy && !renameBusy) {
      if (renameOpen) {
        event.preventDefault();
        cancelRename(true);
        return;
      }
      if (creationDraft) {
        event.preventDefault();
        cancelCreation();
        return;
      }
    }
    // The paste retry shortcut stays available while the clipboard is fenced.
    if (handleClipboardShortcut(event)) return;
    if (rowsLocked) return;
    if (event.key === "Escape") {
      clearSelection();
      return;
    }
    if (event.altKey) return;
    if (event.key === "F2") {
      if (selected.length === 0) return;
      event.preventDefault();
      if (!event.repeat) beginRename();
      return;
    }
    if (event.key === "Delete" && !event.ctrlKey && !event.metaKey && !event.shiftKey) {
      if (selected.length === 0 || event.repeat) return;
      if (
        event.target instanceof Element &&
        event.target.closest("input, textarea, [contenteditable]")
      )
        return;
      event.preventDefault();
      deleteSelection();
      return;
    }
    const index = navigationIndex();
    const current = visible[index];
    if (event.key === " " || event.key === "Enter") {
      const control =
        event.target instanceof Element && event.target.closest("input, [aria-expanded]");
      if (control || !current) return;
      event.preventDefault();
      if (event.repeat) return;
      if (event.key === " " || event.ctrlKey || event.metaKey || event.shiftKey) {
        activateRow(event, current);
      } else {
        const block = blockAt(blocks, current);
        if (block?.type === "markdown") openText(block.path);
      }
      return;
    }
    if (!event.key.startsWith("Arrow")) return;
    if (event.ctrlKey || event.metaKey) {
      if (event.shiftKey) return;
      event.preventDefault();
      if (!current || event.repeat) return;
      const move = keyboardMove(blocks, current, event.key);
      if (move) {
        outlineRoot.focus({ preventScroll: true });
        moveBlock(move, true, [move.source]);
      }
      return;
    }
    let next = current;
    switch (event.key) {
      case "ArrowUp":
      case "ArrowDown": {
        const up = event.key === "ArrowUp";
        if (!current) {
          next = blocks.length ? [up ? blocks.length - 1 : 0] : undefined;
          break;
        }
        const sibling = [...current.slice(0, -1), (current.at(-1) ?? 0) + (up ? -1 : 1)];
        if (blockAt(blocks, sibling)) next = sibling;
        break;
      }
      case "ArrowLeft":
        if (current && current.length > 1) next = current.slice(0, -1);
        break;
      case "ArrowRight": {
        if (!current) break;
        const block = blockAt(blocks, current);
        if (block?.type === "group") {
          collapsed.delete(current.join("."));
          if (block.children.length) next = [...current, 0];
        }
        break;
      }
    }
    event.preventDefault();
    if (!next) return;
    outlineRoot.focus({ preventScroll: true });
    showRow(next);
  }

  function showRow(address: number[]): void {
    const key = address.join(".");
    highlight(key);
    void tick().then(() => {
      outlineRoot
        ?.querySelector(`[data-row-address="${key}"]`)
        ?.scrollIntoView({ block: "nearest" });
    });
  }

  function handleSelectAll(event: KeyboardEvent): void {
    if (
      rowsLocked ||
      event.defaultPrevented ||
      event.isComposing ||
      !(event.ctrlKey || event.metaKey) ||
      event.altKey ||
      event.key.toLowerCase() !== "a"
    )
      return;
    const panel = outlineRoot?.closest("aside");
    if (!panel?.matches(":hover, :focus-within")) return;
    event.preventDefault();
    event.stopPropagation();
    rangeAnchor = undefined;
    selectMany(visible);
  }
</script>

<svelte:window
  onkeydowncapture={handleSelectAll}
  onkeydown={navigate}
  onpointerdowncapture={handleWindowPointerDown}
  onclick={handlePanelClick}
/>

{#snippet creationInput()}
  {#if creationDraft}
    <label class="relative block" data-creation-field bind:this={creationField}>
      <input
        type="text"
        aria-label={localization.t(
          creationDraft.kind === "group" ? "manuscript.groupName" : "manuscript.textName",
        )}
        aria-invalid={creationProblem ? true : undefined}
        aria-describedby={creationProblem ? creationStatusID : undefined}
        aria-busy={busy || undefined}
        class="w-full min-w-0 rounded bg-background px-2 py-1 pr-8 text-sm ring-1 ring-ring ring-inset"
        readonly={busy}
        value={creationDraft.title}
        use:focusCreationInput
        oninput={(event) => {
          editCreation(event.currentTarget.value);
        }}
        onkeydown={(event) => {
          if (busy || event.isComposing) return;
          if (event.key === "Escape") {
            event.preventDefault();
            cancelCreation();
          }
          if (event.key === "Enter") {
            event.preventDefault();
            submitCreation();
          }
        }}
      />
      {#if creationProblem}
        <span class="pointer-events-none absolute inset-y-0 right-2 flex items-center">
          <StatusMessage category="warning" />
        </span>
      {/if}
    </label>
  {/if}
{/snippet}

{#snippet renameInput(block: ManuscriptBlock)}
  <label class="relative min-w-0 flex-1" data-rename-field bind:this={renameField}>
    <input
      type="text"
      class="w-full min-w-0 rounded bg-background px-2 py-1 pr-8 text-sm ring-1 ring-ring ring-inset"
      aria-label={localization.t("manuscript.renameBlock", { name: accessibleName(block) })}
      aria-invalid={renameProblem ? true : undefined}
      aria-describedby={renameProblem ? renameStatusID : undefined}
      aria-busy={busy || renameBusy || undefined}
      readonly={busy || renameBusy}
      value={renameTitle}
      use:focusRenameInput
      oninput={(event) => {
        renameTitle = event.currentTarget.value;
      }}
      onfocus={() => {
        pointerOutsideRename = false;
      }}
      onkeydown={handleRenameKeydown}
      onblur={handleRenameBlur}
    />
    {#if renameProblem}
      <span class="pointer-events-none absolute inset-y-0 right-2 flex items-center">
        <StatusMessage category="warning" />
      </span>
    {/if}
  </label>
{/snippet}

{#snippet outline(children: ManuscriptBlock[], parent: number[])}
  {@const draftKey = creationDraft?.address.join(".")}
  {@const span = creationDraft?.span}
  {@const start =
    span?.address.slice(0, -1).join(".") === parent.join(".") ? span.address.at(-1) : undefined}
  {@const groupedIndices = new Set(start === undefined ? [] : span?.indices)}
  <ul>
    {#each children as block, index (block.type === "markdown" ? block.path : index)}
      {@const address = [...parent, index]}
      {@const key = address.join(".")}
      {#if span && groupedIndices.has(index)}
        {#if index === start}
          <li>
            {@render creationInput()}
            <ul class="ml-3 border-l border-sidebar-border pl-2">
              {#each span.indices as childIndex (childIndex)}
                {@const child = children[childIndex]}
                {#if child}
                  {@render row(child, [...parent, childIndex])}
                {/if}
              {/each}
            </ul>
          </li>
        {/if}
      {:else}
        {#if !span && draftKey === key}
          <li>{@render creationInput()}</li>
        {/if}
        {@render row(block, address)}
      {/if}
    {/each}
    {#if !span && draftKey === [...parent, children.length].join(".")}
      <li>{@render creationInput()}</li>
    {/if}
  </ul>
{/snippet}

{#snippet row(block: ManuscriptBlock, address: number[])}
  {@const key = address.join(".")}
  {@const isSelected = selectedKeys.has(key)}
  {@const renaming = renameKey === key}
  <li>
    {#if block.type === "group"}
      {@const expanded = !collapsed.has(key)}
      <div
        class="flex items-center data-drop-group:ring-2 data-drop-group:ring-sidebar-ring data-drop-group:ring-inset data-highlighted:bg-sidebar-accent/40 data-selected:bg-sidebar-accent"
        class:rounded-t={key === firstVisibleKey}
        class:rounded-b={key === lastVisibleKey}
        class:rounded-tl={indentationEdges[key]?.top}
        class:rounded-bl={indentationEdges[key]?.bottom}
        data-selected={isSelected ? "" : undefined}
        data-row-address={key}
        draggable={!rowsLocked}
        data-drop-group={dropPreview?.move.position === "inside" &&
        dropPreview.move.target.join(".") === key
          ? ""
          : undefined}
        data-highlighted={highlighted === key ? "" : undefined}
      >
        <button
          type="button"
          aria-disabled={rowsLocked || undefined}
          aria-label={localization.t("manuscript.toggleGroup", { group: accessibleName(block) })}
          aria-expanded={expanded}
          class="group flex size-7 shrink-0 items-center justify-center rounded"
          onclick={() => {
            toggleGroup(key, expanded);
          }}
        >
          <ChevronRightIcon class="size-4 group-aria-expanded:rotate-90" />
        </button>
        {#if renaming}
          {@render renameInput(block)}
        {:else}
          <button
            type="button"
            aria-disabled={rowsLocked || undefined}
            aria-label={isBlankName(block) ? accessibleName(block) : undefined}
            aria-pressed={isSelected}
            class="flex min-w-0 flex-1 items-center gap-1.5 rounded py-1 pr-2 text-left text-sm"
            onclick={(event) => {
              activateRow(event, address);
            }}
          >
            <FolderIcon aria-hidden="true" class="size-4 shrink-0" />
            <span class="min-w-0 truncate">{blockName(block)}</span>
          </button>
        {/if}
      </div>
      {#if expanded && (block.children.length > 0 || (!creationDraft?.span && creationDraft?.address.join(".") === `${key}.0`))}
        <div class="ml-3 border-l border-sidebar-border pl-2">
          {@render outline(block.children, address)}
        </div>
      {/if}
    {:else}
      <div
        class="flex items-center gap-1 pr-2 pl-7 data-highlighted:bg-sidebar-accent/40 data-selected:bg-sidebar-accent data-open:ring-1 data-open:ring-sidebar-ring data-open:ring-inset"
        class:rounded-t={key === firstVisibleKey}
        class:rounded-b={key === lastVisibleKey}
        class:rounded-tl={indentationEdges[key]?.top}
        class:rounded-bl={indentationEdges[key]?.bottom}
        data-open={activePath === block.path ? "" : undefined}
        data-selected={isSelected ? "" : undefined}
        data-row-address={key}
        draggable={!rowsLocked}
        data-highlighted={highlighted === key ? "" : undefined}
      >
        {#if renaming}
          {@render renameInput(block)}
        {:else}
          <button
            type="button"
            aria-disabled={rowsLocked || undefined}
            aria-current={activePath === block.path ? "true" : undefined}
            aria-label={isBlankName(block) ? accessibleName(block) : undefined}
            aria-pressed={isSelected}
            title={block.path}
            class="flex min-w-0 flex-1 items-center gap-1.5 rounded py-1 text-left text-sm aria-current:font-semibold"
            onclick={(event) => {
              activateRow(event, address);
            }}
            ondblclick={(event) => {
              if (!event.ctrlKey && !event.metaKey && !event.shiftKey) openText(block.path);
            }}
          >
            <FileTextIcon aria-hidden="true" class="size-4 shrink-0" />
            <span class="min-w-0 truncate">{blockName(block)}</span>
          </button>
        {/if}
        <input
          type="checkbox"
          class="shrink-0"
          title={localization.t("project.export", { chapter: accessibleName(block) })}
          aria-label={localization.t("project.export", { chapter: accessibleName(block) })}
          aria-disabled={rowsLocked || undefined}
          checked={exportChanges.get(block.path) ?? block.export}
          onclick={(event) => {
            if (rowsLocked || activationBlocked()) event.preventDefault();
          }}
          onchange={(event) => {
            if (rowsLocked || activationBlocked()) {
              event.currentTarget.checked = exportChanges.get(block.path) ?? block.export;
              return;
            }
            setExport(block.path, block.export, event.currentTarget.checked);
          }}
        />
      </div>
    {/if}
  </li>
{/snippet}

<div
  role="group"
  aria-label={localization.t("shell.manuscript")}
  tabindex="-1"
  class="relative min-h-full"
  bind:this={outlineRoot}
  ondragstart={startDrag}
  ondragend={endDrag}
  ondragover={previewDrop}
  ondragleave={(event) => {
    if (!(event.relatedTarget instanceof Node) || !outlineRoot?.contains(event.relatedTarget)) {
      dropPreview = undefined;
    }
  }}
  ondrop={dropBlock}
  onpointermove={handlePointerMove}
  onpointerleave={() => (highlighted = undefined)}
  onfocusin={(event) => {
    const key = rowKey(event.target);
    if (key !== undefined) highlight(key);
  }}
  onfocusout={(event) => {
    if (!(event.relatedTarget instanceof Node) || !outlineRoot?.contains(event.relatedTarget)) {
      highlighted = undefined;
    }
  }}
>
  {#if renameOpen}
    <div id={renameStatusID} role="status" aria-atomic="true" class="sr-only">
      {renameMessage}
    </div>
  {/if}
  {#if creationDraft}
    <div id={creationStatusID} role="status" aria-atomic="true" class="sr-only">
      {creationMessage}
    </div>
  {/if}
  {#if treeWarning}
    <div aria-hidden="true" class="pointer-events-none sticky top-1/2 z-10 flex h-0 justify-center">
      <TriangleAlertIcon
        class="size-14 shrink-0 -translate-y-1/2 text-amber-700 dark:text-amber-400"
      />
    </div>
  {/if}
  <div class={treeWarning ? "opacity-50 blur-[1px] grayscale" : undefined}>
    {@render outline(blocks, [])}
  </div>
  {#if dropPreview && dropPreview.move.position !== "inside"}
    <div
      aria-hidden="true"
      class="pointer-events-none absolute right-0 z-10 h-0.5 -translate-y-1/2 bg-sidebar-ring"
      style:top={`${String(dropPreview.top)}px`}
      style:left={`${String((dropPreview.move.target.length - 1) * 1.3125)}rem`}
    ></div>
  {/if}
</div>
