import { beforeAll, describe, expect, it, vi } from "vitest";
import { createRawSnippet, type Snippet } from "svelte";
import { render } from "svelte/server";
import { localization } from "$lib/shared/i18n/localization.svelte";
import TitleBar from "../TitleBar.svelte";
import { shouldToggleMaximiseOnDoubleClick } from "../title-bar";
import type { WindowControlsBridge } from "../types";

vi.mock("@wailsio/runtime", () => ({
  Events: {
    On: vi.fn(),
    Types: {
      Common: {
        WindowMaximise: "common:maximise",
        WindowUnMaximise: "common:unmaximise",
        WindowRestore: "common:restore",
        WindowDidResize: "common:resize",
        WindowFullscreen: "common:fullscreen",
        WindowUnFullscreen: "common:unfullscreen",
      },
      Windows: {
        WindowFullscreen: "windows:fullscreen",
        WindowUnFullscreen: "windows:unfullscreen",
      },
      Mac: {
        WindowDidEnterFullScreen: "mac:enter-fullscreen",
        WindowDidExitFullScreen: "mac:exit-fullscreen",
      },
    },
  },
  System: {
    IsWindows: () => false,
    IsMac: () => false,
    IsDebug: () => false,
  },
  Window: {},
}));

function createBridge(isMac: boolean): WindowControlsBridge {
  return {
    minimise: vi.fn(() => Promise.resolve()),
    toggleMaximise: vi.fn(() => Promise.resolve()),
    isMaximised: vi.fn(() => Promise.resolve(false)),
    toggleFullscreen: vi.fn(() => Promise.resolve()),
    isFullscreen: vi.fn(() => Promise.resolve(false)),
    close: vi.fn(() => Promise.resolve()),
    setBackgroundColour: vi.fn(() => Promise.resolve()),
    isMac: () => isMac,
    isDebug: () => false,
  };
}

function slot(text: string): Snippet {
  return createRawSnippet(() => ({ render: () => `<span>${text}</span>` }));
}

function renderTitleBar(isMac: boolean, fullscreen: boolean): string {
  return render(TitleBar, {
    props: {
      bridge: createBridge(isMac),
      fullscreen,
      leading: slot("workspace-leading"),
      center: slot("workspace-center"),
      trailing: slot("workspace-trailing"),
    },
  }).body;
}

beforeAll(async () => {
  await localization.ready;
});

describe("TitleBar fullscreen layout", () => {
  it.each([false, true])(
    "hides all three custom controls in the Mac layout when fullscreen is %s",
    (fullscreen) => {
      const body = renderTitleBar(true, fullscreen);
      const closeButton = body.includes('aria-label="Close window"');
      const minimiseButton = body.includes('aria-label="Minimise window"');
      const maximiseButton =
        body.includes('aria-label="Maximise window"') ||
        body.includes('aria-label="Restore window"');

      if (fullscreen) {
        expect(closeButton).toBe(false);
        expect(minimiseButton).toBe(false);
        expect(maximiseButton).toBe(false);
      } else {
        expect(closeButton).toBe(true);
        expect(minimiseButton).toBe(true);
        expect(maximiseButton).toBe(true);
      }
    },
  );

  it.each([false, true])(
    "hides all three custom controls in the standard layout when fullscreen is %s",
    (fullscreen) => {
      const body = renderTitleBar(false, fullscreen);
      const closeButton = body.includes('aria-label="Close window"');
      const minimiseButton = body.includes('aria-label="Minimise window"');
      const maximiseButton =
        body.includes('aria-label="Maximise window"') ||
        body.includes('aria-label="Restore window"');

      if (fullscreen) {
        expect(closeButton).toBe(false);
        expect(minimiseButton).toBe(false);
        expect(maximiseButton).toBe(false);
      } else {
        expect(closeButton).toBe(true);
        expect(minimiseButton).toBe(true);
        expect(maximiseButton).toBe(true);
      }
    },
  );

  it("preserves leading, center, and trailing workspace slots in fullscreen", () => {
    const body = renderTitleBar(false, true);

    expect(body).toContain("workspace-leading");
    expect(body).toContain("workspace-center");
    expect(body).toContain("workspace-trailing");
  });
});

describe("shouldToggleMaximiseOnDoubleClick", () => {
  it("toggles for bare title-bar targets in normal window state", () => {
    expect(shouldToggleMaximiseOnDoubleClick(null, false)).toBe(true);
  });

  it("keeps interactive descendants and fullscreen presses inert", () => {
    const interactive = {
      closest: () => ({}),
    } as unknown as Element;

    expect(shouldToggleMaximiseOnDoubleClick(interactive, false)).toBe(false);
    expect(shouldToggleMaximiseOnDoubleClick(null, true)).toBe(false);
    expect(shouldToggleMaximiseOnDoubleClick(interactive, true)).toBe(false);
  });
});
