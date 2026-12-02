import { describe, expect, it, vi } from "vitest";
import type { StorageLike } from "../frame/types";
import { attachProjectTreeResizer, type ProjectTreeResizerTarget } from "./project-tree-resizer";
import {
  PROJECT_TREE_WIDTH_STORAGE_KEY,
  createProjectTreeWidth,
  type ProjectTreeWidthController,
} from "./project-tree-width.svelte";

type MockEvent<T extends Event> = Omit<T, "preventDefault"> & {
  preventDefault: () => void;
};

function createMemoryStorage(): StorageLike & { data: Map<string, string> } {
  const data = new Map<string, string>();
  return {
    data,
    getItem: (key) => data.get(key) ?? null,
    setItem: (key, value) => {
      data.set(key, value);
    },
  };
}

function readStoredWidths(storage: StorageLike & { data: Map<string, string> }): unknown {
  const raw = storage.data.get(PROJECT_TREE_WIDTH_STORAGE_KEY);
  return raw === undefined ? undefined : (JSON.parse(raw) as unknown);
}

function pointerEvent(
  clientX: number,
  overrides: Partial<Pick<PointerEvent, "button" | "isPrimary" | "pointerId">> = {},
): MockEvent<PointerEvent> {
  return {
    pointerId: 1,
    button: 0,
    isPrimary: true,
    clientX,
    preventDefault: vi.fn(),
    ...overrides,
  } as unknown as MockEvent<PointerEvent>;
}

function keyboardEvent(
  key: string,
  overrides: Partial<Pick<KeyboardEvent, "altKey" | "ctrlKey" | "metaKey" | "shiftKey">> = {},
): MockEvent<KeyboardEvent> {
  return {
    key,
    altKey: false,
    ctrlKey: false,
    metaKey: false,
    shiftKey: false,
    preventDefault: vi.fn(),
    ...overrides,
  } as unknown as MockEvent<KeyboardEvent>;
}

class FakeResizerTarget implements ProjectTreeResizerTarget {
  private readonly listeners = new Map<string, Set<EventListener>>();
  private readonly captureMode: "success" | "throw" | "unavailable";
  private captured: number | undefined;
  focused = false;

  constructor(captureMode: "success" | "throw" | "unavailable" = "success") {
    this.captureMode = captureMode;
  }

  addEventListener(type: string, listener: EventListener): void {
    const listeners = this.listeners.get(type) ?? new Set<EventListener>();
    listeners.add(listener);
    this.listeners.set(type, listeners);
  }

  removeEventListener(type: string, listener: EventListener): void {
    this.listeners.get(type)?.delete(listener);
  }

  setPointerCapture(pointerId: number): void {
    if (this.captureMode === "throw") {
      throw new Error("pointer capture failed");
    }
    if (this.captureMode === "success") {
      this.captured = pointerId;
    }
  }

  hasPointerCapture(pointerId: number): boolean {
    return this.captured === pointerId;
  }

  releasePointerCapture(pointerId: number): void {
    if (this.captured === pointerId) {
      this.captured = undefined;
    }
  }

  focus(): void {
    this.focused = true;
  }

  get capturedPointer(): number | undefined {
    return this.captured;
  }

  get listenerCount(): number {
    let count = 0;
    for (const listeners of this.listeners.values()) {
      count += listeners.size;
    }
    return count;
  }

  dispatch(type: string, event: Event): void {
    const listeners = this.listeners.get(type);
    if (!listeners) {
      return;
    }
    for (const listener of [...listeners]) {
      listener(event);
    }
  }
}

function setup(): {
  storage: StorageLike & { data: Map<string, string> };
  controller: ProjectTreeWidthController;
} {
  const storage = createMemoryStorage();
  const controller = createProjectTreeWidth({ storage });
  controller.setActiveFolder("Lantern");
  return { storage, controller };
}

describe("project tree resizer interactions", () => {
  it("previews on pointer move and commits the owning project on pointer up", () => {
    const { storage, controller } = setup();
    const target = new FakeResizerTarget();
    const detach = attachProjectTreeResizer(target, controller);

    const down = pointerEvent(500);
    target.dispatch("pointerdown", down);
    expect(down.preventDefault).toHaveBeenCalledOnce();
    expect(controller.resizing).toBe(true);
    expect(target.capturedPointer).toBe(1);
    expect(target.focused).toBe(true);

    target.dispatch("pointermove", pointerEvent(540));
    expect(controller.width).toBe(412);
    expect(storage.data.has(PROJECT_TREE_WIDTH_STORAGE_KEY)).toBe(false);

    target.dispatch("pointerup", pointerEvent(540));
    expect(controller.width).toBe(412);
    expect(controller.resizing).toBe(false);
    expect(target.capturedPointer).toBeUndefined();
    expect(readStoredWidths(storage)).toEqual({ Lantern: 412 });

    detach();
  });

  it("clamps pointer movement and restores the saved width on cancel or capture loss", () => {
    const { storage, controller } = setup();
    controller.resizeTo(310);
    const target = new FakeResizerTarget();
    const detach = attachProjectTreeResizer(target, controller);

    target.dispatch("pointerdown", pointerEvent(100));
    target.dispatch("pointermove", pointerEvent(-1000));
    expect(controller.width).toBe(180);
    target.dispatch("pointermove", pointerEvent(1000));
    expect(controller.width).toBe(420);
    target.dispatch("pointercancel", pointerEvent(1000));
    expect(controller.width).toBe(310);
    expect(controller.resizing).toBe(false);
    expect(target.capturedPointer).toBeUndefined();

    target.dispatch("pointerdown", pointerEvent(100));
    target.dispatch("pointermove", pointerEvent(200));
    expect(controller.width).toBe(410);
    target.dispatch("lostpointercapture", pointerEvent(200));
    expect(controller.width).toBe(310);
    expect(controller.resizing).toBe(false);
    expect(target.capturedPointer).toBeUndefined();
    expect(readStoredWidths(storage)).toEqual({ Lantern: 310 });

    detach();
  });

  it("supports separator keys with bounds and leaves unrelated or modified keys alone", () => {
    const { storage, controller } = setup();
    const target = new FakeResizerTarget();
    const detach = attachProjectTreeResizer(target, controller);

    const right = keyboardEvent("ArrowRight");
    target.dispatch("keydown", right);
    expect(right.preventDefault).toHaveBeenCalledOnce();
    expect(controller.width).toBe(388);

    target.dispatch("keydown", keyboardEvent("ArrowLeft", { shiftKey: true }));
    expect(controller.width).toBe(324);

    const enter = keyboardEvent("Enter");
    target.dispatch("keydown", enter);
    expect(enter.preventDefault).not.toHaveBeenCalled();
    expect(controller.width).toBe(324);

    const modified = keyboardEvent("ArrowRight", { ctrlKey: true });
    target.dispatch("keydown", modified);
    expect(modified.preventDefault).not.toHaveBeenCalled();
    expect(controller.width).toBe(324);

    target.dispatch("keydown", keyboardEvent("Home"));
    expect(controller.width).toBe(180);
    target.dispatch("keydown", keyboardEvent("End"));
    expect(controller.width).toBe(420);
    expect(readStoredWidths(storage)).toEqual({ Lantern: 420 });

    detach();
  });

  it("cancels an active drag, releases capture, and removes listeners on cleanup", () => {
    const { storage, controller } = setup();
    controller.resizeTo(310);
    const target = new FakeResizerTarget();
    const detach = attachProjectTreeResizer(target, controller);

    target.dispatch("pointerdown", pointerEvent(100));
    target.dispatch("pointermove", pointerEvent(200));
    expect(controller.width).toBe(410);
    expect(target.listenerCount).toBe(6);

    detach();
    expect(controller.width).toBe(310);
    expect(controller.resizing).toBe(false);
    expect(target.capturedPointer).toBeUndefined();
    expect(target.listenerCount).toBe(0);
    expect(readStoredWidths(storage)).toEqual({ Lantern: 310 });

    target.dispatch("pointermove", pointerEvent(500));
    expect(controller.width).toBe(310);
    detach();
  });

  it.each(["throw", "unavailable"] as const)(
    "clears the gesture when pointer capture %s",
    (captureMode) => {
      const { controller } = setup();
      controller.resizeTo(310);
      const target = new FakeResizerTarget(captureMode);
      const detach = attachProjectTreeResizer(target, controller);

      expect(() => {
        target.dispatch("pointerdown", pointerEvent(100));
      }).not.toThrow();
      expect(controller.width).toBe(310);
      expect(controller.resizing).toBe(false);
      expect(target.capturedPointer).toBeUndefined();
      expect(target.focused).toBe(false);

      target.dispatch("pointermove", pointerEvent(500));
      expect(controller.width).toBe(310);

      const nextGesture = controller.beginGesture();
      expect(nextGesture).toBeDefined();
      if (nextGesture !== undefined) {
        controller.cancelWidth(nextGesture);
      }

      detach();
    },
  );

  it("drops an in-flight resize when its folder is forgotten for recreation", () => {
    const { storage, controller } = setup();
    controller.resizeTo(300);
    const target = new FakeResizerTarget();
    const detach = attachProjectTreeResizer(target, controller);

    target.dispatch("pointerdown", pointerEvent(100));
    target.dispatch("pointermove", pointerEvent(140));
    expect(controller.width).toBe(340);

    controller.forgetSavedWidth("Lantern");
    expect(controller.width).toBe(372);
    expect(controller.resizing).toBe(false);

    target.dispatch("pointermove", pointerEvent(500));
    target.dispatch("pointerup", pointerEvent(500));
    expect(controller.width).toBe(372);
    expect(readStoredWidths(storage)).toEqual({});

    detach();
  });

  it("ignores delayed move and commit events after a project switch", () => {
    const { storage, controller } = setup();
    controller.resizeTo(300);
    const target = new FakeResizerTarget();
    const detach = attachProjectTreeResizer(target, controller);

    target.dispatch("pointerdown", pointerEvent(100));
    target.dispatch("pointermove", pointerEvent(140));
    expect(controller.width).toBe(340);

    controller.setActiveFolder("Second Story");
    target.dispatch("pointermove", pointerEvent(500));
    target.dispatch("pointerup", pointerEvent(500));

    expect(controller.width).toBe(372);
    expect(controller.resizing).toBe(false);
    expect(readStoredWidths(storage)).toEqual({ Lantern: 300 });

    detach();
  });
});
