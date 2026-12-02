<script lang="ts">
  import { onDestroy, onMount } from "svelte";
  import { SvelteMap } from "svelte/reactivity";
  import { Events, Window } from "@wailsio/runtime";
  import BookOpenIcon from "@lucide/svelte/icons/book-open";
  import GlobeIcon from "@lucide/svelte/icons/globe";
  import MinusIcon from "@lucide/svelte/icons/minus";
  import PanelLeftIcon from "@lucide/svelte/icons/panel-left";
  import PanelRightIcon from "@lucide/svelte/icons/panel-right";
  import SearchIcon from "@lucide/svelte/icons/search";
  import * as Tooltip from "$lib/components/ui/tooltip/index.js";
  import {
    FRAME_ELEMENT_IDS,
    MainFrame,
    createFrameLayout,
    createFullscreenController,
    createThemeController,
    createWailsWindowBridge,
    handleFullscreenKeydown,
    subscribeWindowFullscreen,
    suppressDefaultContextMenu,
    type ActivityRailItem,
  } from "$lib/frame/index.js";
  import ProjectMenu from "$lib/frame/ProjectMenu.svelte";
  import SettingsMenu from "$lib/frame/SettingsMenu.svelte";
  import AppNotice from "$lib/components/AppNotice.svelte";
  import { localization } from "$lib/shared/i18n/localization.svelte";
  import {
    AddManuscriptBlock,
    CloseProject,
    ConfirmClose,
    CopyManuscriptBlocks,
    DeleteManuscriptBlocks,
    GetProjectNameSnapshot,
    GroupManuscriptBlocks,
    ListProjects,
    MoveManuscriptBlocks,
    NewProject,
    OpenProject,
    PasteManuscriptBlocks,
    ReadChapter,
    RenameManuscriptBlock,
    SaveProject,
  } from "../bindings/fluowrite/backend/services/projectservice";
  import type { ProjectNameSnapshot } from "../bindings/fluowrite/backend/services/models";
  import type {
    LibraryEntry,
    Manifest,
  } from "../bindings/fluowrite/backend/internal/project/models";
  import ManuscriptTree from "$lib/project/ManuscriptTree.svelte";
  import ManuscriptAddMenu from "$lib/project/ManuscriptAddMenu.svelte";
  import ManuscriptDeleteDialog from "$lib/project/ManuscriptDeleteDialog.svelte";
  import MarkdownEditor from "$lib/project/MarkdownEditor.svelte";
  import NewProjectDialog from "$lib/project/NewProjectDialog.svelte";
  import OpenProjectDialog from "$lib/project/OpenProjectDialog.svelte";
  import RenameFailureDialog from "$lib/project/RenameFailureDialog.svelte";
  import ProjectTreeResizer from "$lib/project/ProjectTreeResizer.svelte";
  import UnsavedDialog from "$lib/project/UnsavedDialog.svelte";
  import {
    blockAt,
    blockNameForPath,
    chapterName,
    deserializeManifest,
    firstChapter,
    groupSpan,
    insertionAnchorFor,
    nextBlockAddress,
    type CreationDraft,
    type GroupSpan,
    type ManuscriptBlock,
    type ProjectManifest,
  } from "$lib/project/manuscript";
  import { creationRequest } from "$lib/project/creation";
  import { createNamingInteraction } from "$lib/project/naming.svelte";
  import {
    remapBatchMovedAddress,
    remapDeletedAddress,
    type ManuscriptMove,
  } from "$lib/project/manuscript-move";
  import {
    classifyPasteFailure,
    isInvalidSiblingSelection,
    isPasteOutcomeUncertain,
    planPaste,
    saveBeforePaste,
    type PasteFence,
    type PendingPaste,
  } from "$lib/project/manuscript-clipboard";
  import type { StatusCategory } from "$lib/components/status-category";
  import { chapterDraft, editDraft, type ChapterDraft } from "$lib/project/draft";
  import { confirmTransition, type SaveDecision } from "$lib/project/unsaved";
  import { isProjectNameConflict, projectNameKey } from "$lib/project/project-name";
  import { deferredRenameCloseDecision, normalizeBlockName } from "$lib/project/rename";
  import { createProjectTreeWidth } from "$lib/project/project-tree-width.svelte";
  import {
    ProjectCloseUnconfirmedError,
    createRestoreCloseGuard,
    openAndActivateProject,
    readActiveProjectFolder,
    runApprovedQuit,
    runProjectClose,
    writeActiveProjectFolder,
  } from "$lib/project/session";

  let project = $state<ProjectManifest | null>(null);
  let projectBusy = $state(false);
  let closeUncertain = $state(false);
  let projectError = $state("");
  let projectDialog = $state<"new" | "open">();
  let nameSnapshot = $state<ProjectNameSnapshot>();
  let lateConflicts = $state<string[]>([]);
  let availableProjects = $state<LibraryEntry[]>();
  let activeFolder = $state<string>();
  let chapter = $state<ChapterDraft>();
  let selectedBlocks = $state<number[][]>([]);
  let pendingPaste = $state<PendingPaste>();
  let pasteFence = $state<PasteFence>();
  const insertionAnchor = $derived(insertionAnchorFor(selectedBlocks));
  const multipleSelected = $derived(selectedBlocks.length > 1);
  const grouping = $derived(groupSpan(selectedBlocks));
  let creationDraft = $state<CreationDraft>();
  let creationBusy = $state(false);
  let deletePrompt = $state<{
    count: number;
    includesOpenText: boolean;
    resolve: (confirmed: boolean) => void;
  }>();
  let appNotice = $state<{ show: (category: StatusCategory, text: string) => void }>();
  let tree = $state<{
    cancelRename: (restoreFocus?: boolean) => void;
    expandParent: (address: readonly number[]) => void;
    revealInsertion: (address: readonly number[]) => void;
    revealGrouping: (span: GroupSpan) => void;
    revealPaste: (addresses: readonly number[][]) => void;
    flashInvalidCopy: () => void;
    revealMove: (
      remap: (address: number[]) => number[] | undefined,
      reveal: number[] | undefined,
    ) => void;
  }>();
  let renameBusy = $state(false);
  let renameOpen = $state(false);
  let closeAfterRename = $state(false);
  let renameFailure = $state<string>();
  const namingInteraction = createNamingInteraction();
  const exportChanges = new SvelteMap<string, boolean>();
  const exportTargets = $derived.by(() => {
    const targets = new SvelteMap<string, boolean>();
    function collect(block: ManuscriptBlock): void {
      if (block.type === "markdown") targets.set(block.path, block.export);
      else block.children.forEach(collect);
    }
    if (project) {
      for (const address of selectedBlocks) {
        const block = blockAt(project.manuscript, address);
        if (block) collect(block);
      }
    }
    return targets;
  });
  const includedCount = $derived.by(() => {
    let count = 0;
    for (const [path, original] of exportTargets) {
      if (exportChanges.get(path) ?? original) count++;
    }
    return count;
  });
  const allIncluded = $derived(exportTargets.size > 0 && includedCount === exportTargets.size);
  let decide = $state<((decision: SaveDecision) => void) | undefined>();
  let saveFailed = $state(false);
  let editorKey = $state(0);
  const dirty = $derived(
    (chapter !== undefined && chapter.original !== chapter.text) ||
      exportChanges.size > 0 ||
      saveFailed,
  );
  const clipboardUnsettled = $derived(pendingPaste !== undefined || pasteFence === "uncertain");
  const workspaceLocked = $derived(projectBusy || closeUncertain || clipboardUnsettled);
  // Naming owns recoverable text and may be mid-write; workspace transitions
  // wait until the draft is saved or explicitly canceled.
  const namingUnresolved = $derived(creationDraft !== undefined || creationBusy || renameOpen);
  const namingBusy = $derived(creationBusy || renameBusy);
  // Keep outside pointer targets event-receiving while a naming write is in
  // flight, but still disable them for unrelated project work.
  const outsideInteractionDisabled = $derived(
    closeUncertain || clipboardUnsettled || (projectBusy && !namingBusy),
  );
  // Pointerdown targets are blocked while naming is unresolved or its press is
  // live; click actions are blocked only for unresolved naming or the pointer
  // click currently dispatching from that press. Keyboard activation is gated
  // independently by unresolved naming.
  const namingActivationBlocked = $derived(namingInteraction.activationBlocked(namingUnresolved));

  function blockPointerInteraction(): boolean {
    return namingInteraction.pointerBlocked(namingUnresolved);
  }

  function blockActivationInteraction(): boolean {
    return namingInteraction.activationBlocked(namingUnresolved);
  }

  function blockKeyboardInteraction(): boolean {
    return namingUnresolved;
  }
  // A modal takes focus without moving the pointer off a menu trigger.
  const modalOpen = $derived(
    projectDialog !== undefined ||
      deletePrompt !== undefined ||
      renameFailure !== undefined ||
      decide !== undefined,
  );

  function notifyPasteFence(fence: PasteFence): void {
    appNotice?.show(
      "warning",
      localization.t(
        fence === "historyFull"
          ? "manuscript.pasteHistoryFull"
          : "manuscript.pasteOutcomeUncertain",
      ),
    );
  }

  const editorLabel = $derived.by(() => {
    if (!chapter) return "";
    const name = project ? blockNameForPath(project.manuscript, chapter.path) : undefined;
    if (name !== undefined && name.trim() !== "") return name;
    if (name !== undefined) return localization.t("manuscript.blankTextName");
    return chapterName(chapter.path);
  });

  async function loadChapter(path: string): Promise<void> {
    chapter = chapterDraft(path, await ReadChapter(path));
    editorKey++;
  }

  async function openText(path: string): Promise<void> {
    if (path === chapter?.path || blockActivationInteraction()) return;
    await runProjectOperation(async () => {
      if (!(await allowTransition())) return;
      await loadChapter(path);
      resetPendingChanges();
    });
  }

  function startInsertion(kind: "group" | "text"): void {
    if (!project || workspaceLocked || blockActivationInteraction()) return;
    const anchor = insertionAnchor ? $state.snapshot(insertionAnchor) : undefined;
    creationDraft = {
      kind,
      address: nextBlockAddress(project.manuscript, insertionAnchor, multipleSelected),
      title: "",
      ...(anchor ? { anchor } : {}),
      ...(multipleSelected ? { after: true } : {}),
    };
    tree?.expandParent(creationDraft.address);
  }

  function startGroup(): void {
    startInsertion("group");
  }

  function startText(): void {
    startInsertion("text");
  }

  function startGrouping(): void {
    if (!project || workspaceLocked || blockActivationInteraction() || !grouping) return;
    creationDraft = {
      kind: "group",
      address: grouping.address,
      title: "",
      span: grouping,
      addresses: $state.snapshot(selectedBlocks),
    };
    tree?.expandParent(grouping.address);
  }

  function editCreation(title: string): void {
    if (creationDraft) creationDraft.title = title;
  }

  function cancelCreation(): void {
    if (creationBusy || projectBusy) return;
    creationDraft = undefined;
  }

  async function submitCreation(): Promise<void> {
    if (!project || workspaceLocked || creationBusy || !creationDraft) return;
    const draft = creationDraft;
    if (normalizeBlockName(draft.title).problem) return;
    const submission = creationRequest(draft);

    creationBusy = true;
    try {
      await runProjectOperation(async () => {
        if (submission.kind === "add" && submission.request.type === "markdown") {
          if (!(await allowTransition())) return;
        }
        const added =
          submission.kind === "group"
            ? await GroupManuscriptBlocks(submission.request)
            : await AddManuscriptBlock(submission.request);
        if (!added.address?.length) {
          throw new Error(
            submission.kind === "group"
              ? "Missing manuscript Group address"
              : "Missing new manuscript block address",
          );
        }
        project = deserializeManifest(added.manifest);
        if (submission.kind === "group") {
          tree?.revealGrouping({ address: added.address, indices: draft.span?.indices ?? [] });
        } else {
          tree?.revealInsertion(added.address);
        }
        selectedBlocks = [added.address];
        creationDraft = undefined;
        const block = blockAt(project.manuscript, added.address);
        if (block?.type === "markdown") {
          chapter = chapterDraft(block.path, "");
          editorKey++;
          resetPendingChanges();
        }
      });
    } finally {
      creationBusy = false;
    }
  }

  async function renameBlock(id: string, title: string): Promise<boolean> {
    if (!project || workspaceLocked) return false;
    return runProjectOperation(async () => {
      const renamed = await RenameManuscriptBlock({ id, title });
      project = deserializeManifest(renamed);
    });
  }

  async function moveBlock(
    { target, position }: ManuscriptMove,
    reveal: boolean,
    sources: number[][],
  ): Promise<void> {
    if (!project || workspaceLocked || blockActivationInteraction()) return;
    await runProjectOperation(async () => {
      const moved = await MoveManuscriptBlocks({ sources, target, position });
      const destinations = moved.addresses?.filter(
        (address): address is number[] => address !== null && address.length > 0,
      );
      if (destinations?.length !== sources.length) {
        throw new Error("Missing moved manuscript block addresses");
      }
      const remap = (address: number[]): number[] =>
        remapBatchMovedAddress(address, sources, destinations);
      project = deserializeManifest(moved.manifest);
      selectedBlocks = selectedBlocks.map(remap);
      tree?.revealMove(remap, reveal ? destinations[0] : undefined);
    });
  }

  async function copySelection(): Promise<void> {
    if (
      !project ||
      projectBusy ||
      closeUncertain ||
      projectDialog ||
      blockActivationInteraction() ||
      selectedBlocks.length === 0
    )
      return;
    if (clipboardUnsettled) {
      notifyPasteFence("uncertain");
      return;
    }
    const addresses = $state.snapshot(selectedBlocks);
    const outcome = { invalidSelection: false };
    await runProjectOperation(async () => {
      // Captured Markdown is read from disk, so save pending text first.
      await persistProject();
      try {
        await CopyManuscriptBlocks({ addresses });
      } catch (error) {
        if (isPasteOutcomeUncertain(error)) {
          pendingPaste = undefined;
          pasteFence = "uncertain";
          throw new Error(localization.t("manuscript.pasteOutcomeUncertain"), { cause: error });
        }
        if (!isInvalidSiblingSelection(error)) throw error;
        outcome.invalidSelection = true;
      }
    });
    if (outcome.invalidSelection) {
      appNotice?.show("warning", localization.t("manuscript.invalidCopySelection"));
      tree?.flashInvalidCopy();
    }
  }

  async function pasteSelection(): Promise<void> {
    if (
      !project ||
      projectBusy ||
      closeUncertain ||
      projectDialog ||
      blockActivationInteraction() ||
      selectedBlocks.length === 0
    )
      return;
    if (pasteFence) {
      notifyPasteFence(pasteFence);
      return;
    }
    const addresses = $state.snapshot(selectedBlocks);
    await runProjectOperation(async () => {
      // Save pending text before the request so an unsettled paste can never
      // leave behind a dirty buffer that the fenced project cannot persist.
      const plan = await saveBeforePaste(
        () => persistProject(),
        () => planPaste(pendingPaste, pasteFence, addresses, () => crypto.randomUUID()),
      );
      if (plan.kind === "reopen") {
        notifyPasteFence(plan.fence);
        return;
      }
      if (plan.kind === "destinationConflict") {
        // An unsettled paste may have committed; a different destination could
        // duplicate it or act on an outline this window has not observed.
        pendingPaste = undefined;
        pasteFence = "uncertain";
        throw new Error(localization.t("manuscript.pasteOutcomeUncertain"));
      }
      pendingPaste = { requestId: plan.requestId, addresses };
      let responseReceived = false;
      try {
        const pasted = await PasteManuscriptBlocks({
          requestId: plan.requestId,
          addresses,
        });
        responseReceived = true;
        const inserted =
          pasted.addresses?.filter(
            (address): address is number[] => address !== null && address.length > 0,
          ) ?? [];
        if (inserted.length === 0) throw new Error("Missing pasted manuscript block addresses");
        project = deserializeManifest(pasted.manifest);
        tree?.revealPaste(inserted);
        selectedBlocks = inserted;
        pendingPaste = undefined;
        pasteFence = undefined;
      } catch (error) {
        if (responseReceived) {
          // The paste committed but this window could not apply the result.
          // Do not replay it; require a reopen so the committed outline is
          // reloaded before any further address-based operation.
          pendingPaste = undefined;
          pasteFence = "uncertain";
          throw new Error(localization.t("manuscript.pasteOutcomeUncertain"), { cause: error });
        }
        const outcome = classifyPasteFailure(error);
        if (!outcome.retainPending) pendingPaste = undefined;
        if (outcome.fence) pasteFence = outcome.fence;
        switch (outcome.kind) {
          case "invalid":
            appNotice?.show("warning", localization.t("manuscript.invalidPasteSelection"));
            return;
          case "historyFull":
            notifyPasteFence("historyFull");
            return;
          case "uncertain":
            throw new Error(localization.t("manuscript.pasteOutcomeUncertain"), { cause: error });
          case "transport":
            // Keep the request unsettled and tell the writer how to recover.
            throw new Error(localization.t("manuscript.pasteUnsettled"), { cause: error });
          case "definitive":
            throw error;
        }
      }
    });
  }

  async function deleteSelection(): Promise<void> {
    if (
      !project ||
      workspaceLocked ||
      projectDialog ||
      blockActivationInteraction() ||
      selectedBlocks.length === 0
    )
      return;
    await runProjectOperation(async () => {
      const addresses = $state.snapshot(selectedBlocks);
      const paths = Array.from(exportTargets.keys());
      const current = chapter && exportTargets.has(chapter.path) ? chapter : undefined;
      const confirmed = await new Promise<boolean>((resolve) => {
        deletePrompt = { count: paths.length, includesOpenText: current !== undefined, resolve };
      });
      if (!confirmed) return;
      const deleted = await DeleteManuscriptBlocks({
        addresses,
        changes: {
          ...(current
            ? { chapter: { path: current.path, original: current.original, text: current.text } }
            : {}),
          export: Object.fromEntries(
            exportChanges.entries().filter(([path]) => paths.includes(path)),
          ),
        },
      });
      project = deserializeManifest(deleted.manifest);
      tree?.revealMove((address) => remapDeletedAddress(address, addresses), undefined);
      selectedBlocks = [];
      for (const path of paths) exportChanges.delete(path);
      if (current) {
        chapter = undefined;
        saveFailed = false;
      }
      if (deleted.warning) {
        projectError = localization.t("manuscript.deleteCleanupFailed", { error: deleted.warning });
      }
    });
  }

  function confirmDeletion(confirmed: boolean): void {
    const resolve = deletePrompt?.resolve;
    deletePrompt = undefined;
    resolve?.(confirmed);
  }

  /**
   * Clears every field owned by the active project. Activation passes the newly
   * selected folder so a same-folder reactivation does not discard its width
   * gesture; closing omits it.
   */
  function resetWorkspace(folder?: string): void {
    tree?.cancelRename(false);
    namingInteraction.pointerCancel();
    renameOpen = false;
    renameBusy = false;
    creationBusy = false;
    closeAfterRename = false;
    renameFailure = undefined;
    closeUncertain = false;
    project = null;
    chapter = undefined;
    selectedBlocks = [];
    pendingPaste = undefined;
    pasteFence = undefined;
    creationDraft = undefined;
    resetPendingChanges();
    activeFolder = folder;
    projectTreeWidth.setActiveFolder(folder);
    closeProjectDialog();
  }

  async function activateProject(opened: Manifest, folder: string): Promise<void> {
    resetWorkspace(folder);
    project = deserializeManifest(opened);
    const path = firstChapter(project.manuscript);
    if (path !== undefined) await loadChapter(path);
  }

  async function closeProject(): Promise<void> {
    if (
      !project ||
      projectBusy ||
      renameBusy ||
      renameFailure !== undefined ||
      blockActivationInteraction()
    )
      return;
    tree?.cancelRename(false);
    await runProjectOperation(
      async () => {
        try {
          await runProjectClose({
            transition: allowTransition,
            close: () => CloseProject(),
            reset: (warning) => {
              resetWorkspace();
              writeActiveProjectFolder(undefined);
              if (warning) {
                appNotice?.show(
                  "warning",
                  localization.t("project.closeWarning", { error: warning }),
                );
              }
            },
          });
        } catch (error) {
          // Only an unanswered IPC close means the backend may have committed.
          // Save and reset failures keep the editor editable and saveable.
          if (!(error instanceof ProjectCloseUnconfirmedError)) throw error;
          closeUncertain = true;
          throw error;
        }
      },
      { allowCloseUncertain: true },
    );
  }

  async function switchProject(
    pick: () => Promise<Manifest | null>,
    folder: (opened: Manifest) => string,
    options: { ignoreOpenFailure?: boolean } = {},
  ): Promise<void> {
    if (closeUncertain || renameBusy || renameFailure !== undefined || blockActivationInteraction())
      return;
    await runProjectOperation(async () => {
      if (!(await allowTransition())) return;
      await openAndActivateProject({
        open: pick,
        activate: (opened) => activateProject(opened, folder(opened)),
        quietOpenFailure: options.ignoreOpenFailure ?? false,
      });
    });
  }

  function showNewProject(): void {
    if (closeUncertain || renameBusy || renameFailure !== undefined || blockActivationInteraction())
      return;
    projectDialog = "new";
    nameSnapshot = undefined;
    lateConflicts = [];
    void runProjectOperation(async () => {
      nameSnapshot = await GetProjectNameSnapshot();
    });
  }

  function createLibraryProject(title: string): void {
    void switchProject(
      async () => {
        try {
          return await NewProject(title);
        } catch (error) {
          if (!nameSnapshot || !isProjectNameConflict(error)) throw error;
          lateConflicts.push(projectNameKey(title, nameSnapshot.caseInsensitive));
          return null;
        }
      },
      (opened) => {
        // A newly created folder is a new project even when its name matches a
        // previously deleted project, so it must not inherit that stale width.
        projectTreeWidth.forgetSavedWidth(opened.title);
        return opened.title;
      },
    );
  }

  function showOpenProject(): void {
    if (closeUncertain || renameBusy || renameFailure !== undefined || blockActivationInteraction())
      return;
    projectDialog = "open";
    availableProjects = undefined;
    void runProjectOperation(async () => {
      availableProjects = (await ListProjects()) ?? [];
    });
  }

  function openLibraryProject(folder: string): void {
    if (closeUncertain) return;
    if (folder === activeFolder) {
      closeProjectDialog();
      return;
    }
    void switchProject(
      () => OpenProject(folder),
      () => folder,
    );
  }

  function closeProjectDialog(): void {
    projectDialog = undefined;
    projectError = "";
  }

  function resetPendingChanges(): void {
    exportChanges.clear();
    saveFailed = false;
  }

  function setExport(path: string, original: boolean, include: boolean): void {
    if (workspaceLocked || blockActivationInteraction()) return;
    if (include === original) exportChanges.delete(path);
    else exportChanges.set(path, include);
  }

  function toggleBulkExport(): void {
    if (workspaceLocked || blockActivationInteraction()) return;
    const include = !allIncluded;
    for (const [path, original] of exportTargets) setExport(path, original, include);
  }

  async function persistProject(): Promise<void> {
    if (!project || !dirty) return;
    try {
      const saved = await SaveProject({
        ...(chapter
          ? { chapter: { path: chapter.path, original: chapter.original, text: chapter.text } }
          : {}),
        export: Object.fromEntries(exportChanges),
      });
      project = deserializeManifest(saved);
      if (chapter) chapter.original = chapter.text;
      resetPendingChanges();
    } catch (error) {
      saveFailed = true;
      throw error;
    }
  }

  function allowTransition(): Promise<boolean> {
    return confirmTransition(
      dirty,
      () => new Promise<SaveDecision>((resolve) => (decide = resolve)),
      persistProject,
    );
  }

  function choose(decision: SaveDecision): void {
    const resolve = decide;
    decide = undefined;
    resolve?.(decision);
  }

  async function restoreLastProject(): Promise<void> {
    closeGuard.beginRestore();
    try {
      const folder = readActiveProjectFolder();
      if (folder === undefined) return;
      await switchProject(
        () => OpenProject(folder),
        () => folder,
        { ignoreOpenFailure: true },
      );
    } finally {
      if (closeGuard.finishRestore()) requestClose();
    }
  }

  function handleRenameSettled(saved: boolean): void {
    if (!closeAfterRename) return;
    closeAfterRename = false;
    if (deferredRenameCloseDecision(saved) === "keepDraft") {
      // The close was already deferred by this rename; abort it and leave the
      // failed draft in place for an explicit retry or cancel.
      renameFailure = projectError;
      return;
    }
    tree?.cancelRename(false);
    continueClose();
  }

  function acknowledgeRenameFailure(): void {
    if (renameFailure === undefined) return;
    renameFailure = undefined;
    // The deferred close was aborted with the failed rename. Keep the draft and
    // wait for the writer to retry, cancel, or close again deliberately.
  }

  function requestClose(): void {
    if (closeGuard.shouldDeferClose()) return;
    if (renameFailure !== undefined) return;
    if (renameBusy) {
      closeAfterRename = true;
      return;
    }
    if (namingUnresolved) return;
    continueClose();
  }

  function continueClose(): void {
    if (renameFailure !== undefined || creationDraft !== undefined) return;
    tree?.cancelRename(false);
    if (projectBusy) return;
    if (projectDialog) {
      closeProjectDialog();
      return;
    }
    void runProjectOperation(
      async () => {
        await runApprovedQuit({
          transition: allowTransition,
          rememberActiveProject: () => {
            writeActiveProjectFolder(activeFolder);
          },
          confirmClose: () => ConfirmClose(),
          closeWindow: () => Window.Close(),
        });
      },
      { allowCloseUncertain: true },
    );
  }

  function handleSaveShortcut(event: KeyboardEvent): void {
    if (
      !(windowBridge.isMac() ? event.metaKey : event.ctrlKey) ||
      event.altKey ||
      event.shiftKey ||
      event.key.toLowerCase() !== "s"
    )
      return;
    event.preventDefault();
    if (!projectDialog && !closeUncertain && !clipboardUnsettled && renameFailure === undefined)
      void runProjectOperation(persistProject);
  }

  function handleContextMenu(event: MouseEvent): void {
    suppressDefaultContextMenu(event, windowBridge.isDebug());
  }

  function noteNamingPointerSequence(outsideNaming: boolean): void {
    namingInteraction.pointerSequence(outsideNaming);
  }

  function finishNamingClick(event: MouseEvent): void {
    // Only a trusted pointer-generated click consumes the live pointer sequence.
    // Keyboard clicks have detail 0 and remain independently gated by naming state.
    namingInteraction.beginClick(event.isTrusted, event.detail);
  }

  function recoverNamingPointerCancel(): void {
    namingInteraction.pointerCancel();
  }

  function handleFullscreenShortcut(event: KeyboardEvent): void {
    handleFullscreenKeydown(event, fullscreen, {
      modalOpen,
      canEnter: project !== null,
    });
  }

  async function runProjectOperation(
    operation: () => Promise<void>,
    options: { allowCloseUncertain?: boolean } = {},
  ): Promise<boolean> {
    if (projectBusy || (closeUncertain && !options.allowCloseUncertain)) return false;
    projectBusy = true;
    projectError = "";
    try {
      await operation();
      return true;
    } catch (error) {
      // Any operation can hit the service fence; stop clipboard retries until
      // the project is closed and reopened.
      if (isPasteOutcomeUncertain(error)) {
        pendingPaste = undefined;
        pasteFence = "uncertain";
      }
      projectError = error instanceof Error ? error.message : String(error);
      return false;
    } finally {
      projectBusy = false;
    }
  }

  const railItems = $derived<readonly ActivityRailItem[]>([
    { id: "manuscript", label: localization.t("shell.manuscript"), icon: BookOpenIcon },
    { id: "world", label: localization.t("shell.world"), icon: GlobeIcon },
    { id: "search", label: localization.t("shell.search"), icon: SearchIcon },
  ]);

  const windowBridge = createWailsWindowBridge();
  const fullscreen = createFullscreenController(windowBridge, subscribeWindowFullscreen);
  const layout = createFrameLayout({ defaultActiveRailId: "manuscript" });
  const projectTreeWidth = createProjectTreeWidth();
  const theme = createThemeController({ windowBridge });
  const closeGuard = createRestoreCloseGuard();

  onDestroy(() => {
    fullscreen.dispose();
  });

  const activeRailLabel = $derived(
    railItems.find((item) => item.id === layout.activeRailId)?.label ??
      localization.t("shell.panel"),
  );

  const themeLabel = $derived.by(() => {
    let label = theme.resolvedTheme.label;
    switch (theme.resolvedTheme.id) {
      case "light":
        label = localization.t("theme.light");
        break;
      case "dark":
        label = localization.t("theme.dark");
        break;
    }
    return theme.preference === "system" ? localization.t("theme.system", { theme: label }) : label;
  });

  onMount(() => theme.attach(document.documentElement));
  onMount(() => {
    const unsubscribe = Events.On("project:close-requested", requestClose);
    const onKeyDown = (event: KeyboardEvent): void => {
      handleFullscreenShortcut(event);
    };
    window.addEventListener("keydown", onKeyDown);
    void restoreLastProject();
    return () => {
      window.removeEventListener("keydown", onKeyDown);
      unsubscribe();
    };
  });

  $effect(() => {
    theme.applyToElement(document.documentElement);
  });
</script>

<svelte:window
  onkeydown={handleSaveShortcut}
  onclickcapture={finishNamingClick}
  onpointercancel={recoverNamingPointerCancel}
  oncontextmenu={handleContextMenu}
/>
<AppNotice bind:this={appNotice} />

<MainFrame
  {layout}
  {railItems}
  bridge={windowBridge}
  fullscreen={fullscreen.active}
  railSelectionBlocked={blockActivationInteraction}
  leftSidebarWidth={project && layout.activeRailId === "manuscript"
    ? projectTreeWidth.width
    : undefined}
  leftSidebarResizing={project !== null &&
    layout.activeRailId === "manuscript" &&
    projectTreeWidth.resizing}
>
  {#snippet leftSidebarResizer()}
    {#if project && layout.activeRailId === "manuscript"}
      {#key projectTreeWidth.activeFolder}
        <ProjectTreeResizer
          controller={projectTreeWidth}
          controlsId={FRAME_ELEMENT_IDS.leftSidebar}
        />
      {/key}
    {/if}
  {/snippet}
  {#snippet titleBarLeading()}
    <button
      type="button"
      aria-label={localization.t("shell.toggleLeftSidebar")}
      aria-pressed={layout.leftSidebarOpen}
      class="inline-flex size-7 items-center justify-center rounded-md text-muted-foreground transition-colors hover:bg-sidebar-accent hover:text-sidebar-accent-foreground"
      onclick={() => {
        layout.toggleLeftSidebar();
      }}
    >
      <PanelLeftIcon class="size-3.5" />
    </button>
    <ProjectMenu
      busy={projectBusy}
      pointerBlocked={blockPointerInteraction}
      activationBlocked={blockActivationInteraction}
      keyboardBlocked={blockKeyboardInteraction}
      {modalOpen}
      openProject={showOpenProject}
      newProject={showNewProject}
      saveProject={() => void runProjectOperation(persistProject)}
      closeProject={() => void closeProject()}
      quit={requestClose}
      canChangeProject={!closeUncertain && !namingActivationBlocked}
      canSave={project !== null && !closeUncertain && !clipboardUnsettled}
      canClose={project !== null &&
        !renameBusy &&
        renameFailure === undefined &&
        !namingActivationBlocked}
      shortcut={windowBridge.isMac() ? "⌘S" : "Ctrl+S"}
    />
    <SettingsMenu
      {theme}
      {modalOpen}
      pointerBlocked={blockPointerInteraction}
      activationBlocked={blockActivationInteraction}
      keyboardBlocked={blockKeyboardInteraction}
    />
  {/snippet}

  {#snippet titleBarCenter()}
    {#if project}
      <span class="truncate">{project.title}</span>
      {#if dirty}
        <span
          title={localization.t("project.unsaved")}
          aria-label={localization.t("project.unsaved")}
        >
          ●
        </span>
      {/if}
    {/if}
  {/snippet}

  {#snippet titleBarTrailing()}
    <button
      type="button"
      aria-label={localization.t("shell.toggleRightSidebar")}
      aria-pressed={layout.rightSidebarOpen}
      class="inline-flex size-7 items-center justify-center rounded-md text-muted-foreground transition-colors hover:bg-sidebar-accent hover:text-sidebar-accent-foreground"
      onclick={() => {
        layout.toggleRightSidebar();
      }}
    >
      <PanelRightIcon class="size-3.5" />
    </button>
  {/snippet}

  {#snippet leftSidebarHeader()}
    <span class="text-xs font-medium tracking-wide text-muted-foreground uppercase">
      {activeRailLabel}
    </span>
    {#if layout.activeRailId === "manuscript" && project}
      <ManuscriptAddMenu
        disabled={outsideInteractionDisabled}
        pointerBlocked={blockPointerInteraction}
        activationBlocked={blockActivationInteraction}
        keyboardBlocked={blockKeyboardInteraction}
        primaryGroups={(grouping?.indices.length ?? 0) > 1}
        hasSelection={selectedBlocks.length > 0}
        canGroup={grouping !== undefined}
        addText={startText}
        {startGroup}
        {startGrouping}
      />
      {#if selectedBlocks.length > 0}
        <button
          type="button"
          class="ml-1 flex size-6 shrink-0 items-center justify-center rounded-md border border-sidebar-border hover:bg-sidebar-accent disabled:opacity-50"
          title={localization.t("manuscript.deleteSelection")}
          aria-label={localization.t("manuscript.deleteSelection")}
          disabled={outsideInteractionDisabled}
          onclick={() => void deleteSelection()}
        >
          <MinusIcon class="size-4" />
        </button>
      {/if}
      <input
        type="checkbox"
        class="mx-2 shrink-0"
        title={localization.t("manuscript.bulkExport")}
        aria-label={localization.t("manuscript.bulkExport")}
        disabled={outsideInteractionDisabled || exportTargets.size === 0}
        checked={allIncluded}
        indeterminate={includedCount > 0 && !allIncluded}
        onclick={(event) => {
          if (blockActivationInteraction()) event.preventDefault();
        }}
        onchange={toggleBulkExport}
      />
    {/if}
  {/snippet}

  {#snippet leftSidebar()}
    {#if layout.activeRailId === "manuscript" && project}
      {#key activeFolder}
        <ManuscriptTree
          bind:this={tree}
          blocks={project.manuscript}
          selected={selectedBlocks}
          activePath={chapter?.path}
          busy={workspaceLocked || creationBusy}
          clipboardRetry={clipboardUnsettled &&
            !projectBusy &&
            !closeUncertain &&
            projectDialog === undefined}
          activationBlocked={blockActivationInteraction}
          pointerBlocked={blockPointerInteraction}
          modalPointerBlocked={modalOpen}
          onNamingPointerSequence={noteNamingPointerSequence}
          {creationDraft}
          {editCreation}
          submitCreation={() => void submitCreation()}
          {cancelCreation}
          openText={(path: string) => void openText(path)}
          moveBlock={(move: ManuscriptMove, reveal: boolean, sources: number[][]) =>
            void moveBlock(move, reveal, sources)}
          explainBlockedMove={() => {
            appNotice?.show("warning", localization.t("manuscript.mixedMove"));
          }}
          deleteSelection={() => void deleteSelection()}
          selectMany={(addresses: number[][]) => {
            if (clipboardUnsettled || blockActivationInteraction()) return;
            selectedBlocks = addresses;
          }}
          {copySelection}
          {pasteSelection}
          {exportChanges}
          {setExport}
          {renameBlock}
          onRenameSettled={handleRenameSettled}
          bind:renameOpen
          bind:renameBusy
        />
      {/key}
    {/if}
  {/snippet}

  {#if closeUncertain}
    <div role="alert" class="border-b p-3 text-sm text-destructive">
      {localization.t("project.closeUncertain")}
      {#if projectError}
        <span class="block text-xs">
          {localization.t("project.failed")}: {projectError}
        </span>
      {/if}
    </div>
  {:else if projectError && !projectDialog}
    <div role="alert" class="border-b p-3 text-sm text-destructive">
      {localization.t("project.failed")}: {projectError}
    </div>
  {/if}
  {#if chapter}
    {#key editorKey}
      <MarkdownEditor
        text={chapter.text}
        label={editorLabel}
        locked={workspaceLocked || projectDialog !== undefined}
        edit={(text: string) => {
          if (chapter) chapter.text = editDraft(chapter, text);
        }}
      />
    {/key}
  {:else}
    <div class="flex h-full min-h-64 items-center justify-center p-6">
      <h1 class="text-lg font-medium tracking-tight text-foreground">fluoWrite</h1>
    </div>
  {/if}

  {#snippet rightSidebarHeader()}
    <span class="text-xs font-medium tracking-wide text-muted-foreground uppercase">
      {localization.t("shell.inspector")}
    </span>
  {/snippet}

  {#snippet statusLeading()}
    <span>{activeRailLabel}</span>
  {/snippet}

  {#snippet statusTrailing()}
    <Tooltip.Root>
      <Tooltip.Trigger>
        {#snippet child({ props })}
          <span {...props}>{themeLabel}</span>
        {/snippet}
      </Tooltip.Trigger>
      <Tooltip.Content side="top">
        {localization.t("theme.label")}
      </Tooltip.Content>
    </Tooltip.Root>
  {/snippet}
</MainFrame>

{#if deletePrompt}
  <ManuscriptDeleteDialog
    count={deletePrompt.count}
    includesOpenText={deletePrompt.includesOpenText}
    choose={confirmDeletion}
  />
{/if}

<RenameFailureDialog
  open={renameFailure !== undefined}
  message={renameFailure ?? ""}
  acknowledge={acknowledgeRenameFailure}
/>

{#if projectDialog === "new"}
  <NewProjectDialog
    open={decide === undefined}
    snapshot={nameSnapshot}
    {lateConflicts}
    busy={projectBusy}
    error={projectError}
    close={closeProjectDialog}
    create={createLibraryProject}
  />
{:else if projectDialog === "open"}
  <OpenProjectDialog
    open={decide === undefined}
    projects={availableProjects}
    {activeFolder}
    busy={projectBusy}
    error={projectError}
    close={closeProjectDialog}
    select={openLibraryProject}
  />
{/if}
<UnsavedDialog open={decide !== undefined} {choose} />
