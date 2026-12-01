import { afterEach, describe, expect, it, vi } from "vitest";
import { suppressDefaultContextMenu } from "../context-menu";
import { createWailsWindowBridge } from "../window-bridge";

describe("suppressDefaultContextMenu", () => {
  it("calls preventDefault and returns true when not in debug mode", () => {
    const event = new Event("contextmenu", { cancelable: true });
    const preventSpy = vi.spyOn(event, "preventDefault");

    const suppressed = suppressDefaultContextMenu(event, false);

    expect(suppressed).toBe(true);
    expect(preventSpy).toHaveBeenCalledTimes(1);
    expect(event.defaultPrevented).toBe(true);
  });

  it("leaves defaultPrevented false and returns false in debug mode", () => {
    const event = new Event("contextmenu", { cancelable: true });
    const preventSpy = vi.spyOn(event, "preventDefault");

    const suppressed = suppressDefaultContextMenu(event, true);

    expect(suppressed).toBe(false);
    expect(preventSpy).not.toHaveBeenCalled();
    expect(event.defaultPrevented).toBe(false);
  });

  it("returns false without altering state when defaultPrevented is already true", () => {
    const event = new Event("contextmenu", { cancelable: true });
    event.preventDefault();
    const preventSpy = vi.spyOn(event, "preventDefault");

    const suppressed = suppressDefaultContextMenu(event, false);

    expect(suppressed).toBe(false);
    expect(preventSpy).not.toHaveBeenCalled();
    expect(event.defaultPrevented).toBe(true);
  });
});

describe("createWailsWindowBridge().isDebug", () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it("degrades safely to false outside a Wails host", () => {
    const bridge = createWailsWindowBridge();

    expect(bridge.isDebug()).toBe(false);
  });

  it("returns true when window._wails.environment.Debug is true", () => {
    vi.stubGlobal("window", {
      _wails: {
        environment: {
          Debug: true,
        },
      },
    });
    const bridge = createWailsWindowBridge();

    expect(bridge.isDebug()).toBe(true);
  });
});
