import {
  projectTreeWidthForKey,
  type ProjectTreeWidthController,
} from "./project-tree-width.svelte";

/**
 * Minimal pointer-capable element contract used by the resizer. HTMLElement
 * satisfies it in the app; tests can provide a lightweight event target.
 */
export interface ProjectTreeResizerTarget {
  addEventListener(type: string, listener: EventListener): void;
  removeEventListener(type: string, listener: EventListener): void;
  setPointerCapture(pointerId: number): void;
  hasPointerCapture(pointerId: number): boolean;
  releasePointerCapture(pointerId: number): void;
  focus(options?: FocusOptions): void;
}

function addListener(
  target: ProjectTreeResizerTarget,
  type: string,
  listener: EventListener,
): EventListener {
  target.addEventListener(type, listener);
  return listener;
}

/**
 * Wires pointer-captured, keyboard-operable Project Tree resizing to an element.
 * Every pointer event carries the controller gesture token so a delayed event
 * from a previous project cannot claim the next project's width.
 *
 * Returns a cleanup function that removes listeners and cancels an unfinished
 * gesture without persisting it.
 */
export function attachProjectTreeResizer(
  target: ProjectTreeResizerTarget,
  controller: ProjectTreeWidthController,
): () => void {
  let gesture: number | undefined;
  let pointerId: number | undefined;
  let startX = 0;
  let startWidth = 0;
  let detached = false;

  function releaseCapture(id: number | undefined): void {
    if (id === undefined || !target.hasPointerCapture(id)) {
      return;
    }
    target.releasePointerCapture(id);
  }

  function finishGesture(commit: boolean): void {
    const token = gesture;
    const capturedPointer = pointerId;
    gesture = undefined;
    pointerId = undefined;
    if (token !== undefined) {
      if (commit) {
        controller.commitWidth(token);
      } else {
        controller.cancelWidth(token);
      }
    }
    releaseCapture(capturedPointer);
  }

  function handlePointerDown(event: PointerEvent): void {
    if (detached || event.button !== 0 || !event.isPrimary || gesture !== undefined) {
      return;
    }
    const token = controller.beginGesture();
    if (token === undefined) {
      return;
    }
    event.preventDefault();
    gesture = token;
    pointerId = event.pointerId;
    startX = event.clientX;
    startWidth = controller.width;

    // Capture keeps move/up events on the separator while the pointer crosses
    // the writing area. If capture throws or silently fails, cancel the whole
    // gesture so no stale token can later commit against another project.
    try {
      target.setPointerCapture(event.pointerId);
      if (!target.hasPointerCapture(event.pointerId)) {
        finishGesture(false);
        return;
      }
    } catch {
      finishGesture(false);
      return;
    }
    target.focus({ preventScroll: true });
  }

  function handlePointerMove(event: PointerEvent): void {
    if (detached || gesture === undefined || event.pointerId !== pointerId) {
      return;
    }
    controller.previewWidth(gesture, startWidth + event.clientX - startX);
  }

  function handlePointerUp(event: PointerEvent): void {
    if (detached || event.pointerId !== pointerId) {
      return;
    }
    finishGesture(true);
  }

  function handlePointerCancel(event: PointerEvent): void {
    if (detached || event.pointerId !== pointerId) {
      return;
    }
    finishGesture(false);
  }

  function handleLostPointerCapture(event: PointerEvent): void {
    if (detached || event.pointerId !== pointerId) {
      return;
    }
    finishGesture(false);
  }

  function handleKeyDown(event: KeyboardEvent): void {
    if (detached || gesture !== undefined || event.ctrlKey || event.metaKey || event.altKey) {
      return;
    }
    const next = projectTreeWidthForKey(controller.width, event.key, event.shiftKey);
    if (next === undefined) {
      return;
    }
    event.preventDefault();
    controller.resizeTo(next);
  }

  const listeners: [string, EventListener][] = [
    [
      "pointerdown",
      addListener(target, "pointerdown", (event) => {
        handlePointerDown(event as PointerEvent);
      }),
    ],
    [
      "pointermove",
      addListener(target, "pointermove", (event) => {
        handlePointerMove(event as PointerEvent);
      }),
    ],
    [
      "pointerup",
      addListener(target, "pointerup", (event) => {
        handlePointerUp(event as PointerEvent);
      }),
    ],
    [
      "pointercancel",
      addListener(target, "pointercancel", (event) => {
        handlePointerCancel(event as PointerEvent);
      }),
    ],
    [
      "lostpointercapture",
      addListener(target, "lostpointercapture", (event) => {
        handleLostPointerCapture(event as PointerEvent);
      }),
    ],
    [
      "keydown",
      addListener(target, "keydown", (event) => {
        handleKeyDown(event as KeyboardEvent);
      }),
    ],
  ];

  return () => {
    if (detached) {
      return;
    }
    detached = true;
    for (const [type, listener] of listeners) {
      target.removeEventListener(type, listener);
    }
    finishGesture(false);
  };
}
