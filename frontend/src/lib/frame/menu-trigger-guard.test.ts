import { describe, expect, it, vi } from "vitest";
import {
  guardMenuTriggerClick,
  guardMenuTriggerKey,
  guardMenuTriggerPointer,
} from "./menu-trigger-guard";

function pointerEvent(): { stopPropagation: () => void } {
  return { stopPropagation: vi.fn<() => void>() };
}

function keyEvent(key: string): {
  key: string;
  preventDefault: () => void;
  stopPropagation: () => void;
} {
  return { key, preventDefault: vi.fn<() => void>(), stopPropagation: vi.fn<() => void>() };
}

describe("menu trigger naming guard", () => {
  it("stops blocked pointer activation without cancelling pointer delivery", () => {
    const blocked = pointerEvent();
    guardMenuTriggerPointer(blocked, true);
    expect(blocked.stopPropagation).toHaveBeenCalledOnce();

    const allowed = pointerEvent();
    guardMenuTriggerPointer(allowed, false);
    expect(allowed.stopPropagation).not.toHaveBeenCalled();
  });

  it("stops blocked synthetic clicks from opening the menu", () => {
    const blocked = pointerEvent();
    guardMenuTriggerClick(blocked, true);
    expect(blocked.stopPropagation).toHaveBeenCalledOnce();
  });

  it.each(["Enter", " ", "ArrowDown"])("blocks %s activation", (key) => {
    const event = keyEvent(key);
    guardMenuTriggerKey(event, true);
    expect(event.preventDefault).toHaveBeenCalledOnce();
    expect(event.stopPropagation).toHaveBeenCalledOnce();
  });

  it("leaves unrelated keys and unblocked activation alone", () => {
    const typing = keyEvent("a");
    guardMenuTriggerKey(typing, true);
    expect(typing.preventDefault).not.toHaveBeenCalled();
    expect(typing.stopPropagation).not.toHaveBeenCalled();

    const allowed = keyEvent("Enter");
    guardMenuTriggerKey(allowed, false);
    expect(allowed.preventDefault).not.toHaveBeenCalled();
    expect(allowed.stopPropagation).not.toHaveBeenCalled();
  });
});
