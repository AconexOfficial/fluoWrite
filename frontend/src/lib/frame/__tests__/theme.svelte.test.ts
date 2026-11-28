import { describe, expect, it, vi } from "vitest";
import { BUILTIN_THEMES, createThemeController, type MediaQueryLike } from "../theme.svelte";
import { FRAME_STORAGE_KEYS, type StorageLike, type ThemeDefinition } from "../types";

function createMemoryStorage(initial: Record<string, string> = {}): StorageLike & {
  data: Map<string, string>;
} {
  const data = new Map<string, string>(Object.entries(initial));
  return {
    data,
    getItem: (key) => data.get(key) ?? null,
    setItem: (key, value) => {
      data.set(key, value);
    },
  };
}

function createFakeMediaQuery(initialMatches: boolean): MediaQueryLike & {
  emit(matches: boolean): void;
} {
  let matches = initialMatches;
  const listeners = new Set<(event: { matches: boolean }) => void>();
  return {
    get matches() {
      return matches;
    },
    addEventListener: (_type, listener) => {
      listeners.add(listener);
    },
    removeEventListener: (_type, listener) => {
      listeners.delete(listener);
    },
    emit: (nextMatches: boolean) => {
      matches = nextMatches;
      for (const listener of listeners) {
        listener({ matches: nextMatches });
      }
    },
  };
}

interface FakeElementHandle {
  element: HTMLElement;
  attributes: Map<string, string>;
  classes: Set<string>;
  styles: Map<string, string>;
  colorScheme: string;
}

function createFakeRootElement(): FakeElementHandle {
  const attributes = new Map<string, string>();
  const classes = new Set<string>();
  const styles = new Map<string, string>();
  let colorScheme = "";

  const element = {
    setAttribute: (name: string, value: string) => {
      attributes.set(name, value);
    },
    classList: {
      toggle: (token: string, force?: boolean) => {
        if (force === undefined) {
          if (classes.has(token)) {
            classes.delete(token);
            return false;
          }
          classes.add(token);
          return true;
        }
        if (force) {
          classes.add(token);
        } else {
          classes.delete(token);
        }
        return force;
      },
    },
    style: {
      setProperty: (prop: string, value: string) => {
        styles.set(prop, value);
      },
      removeProperty: (prop: string) => {
        const previous = styles.get(prop) ?? "";
        styles.delete(prop);
        return previous;
      },
      get colorScheme() {
        return colorScheme;
      },
      set colorScheme(value: string) {
        colorScheme = value;
      },
    },
  };

  return {
    element: element as unknown as HTMLElement,
    attributes,
    classes,
    styles,
    get colorScheme() {
      return colorScheme;
    },
  };
}

describe("createThemeController", () => {
  it("resolves system preference dynamically from mediaQuery", () => {
    const storage = createMemoryStorage();
    const mediaQuery = createFakeMediaQuery(true);
    const root = createFakeRootElement();
    const setBackgroundColour = vi.fn().mockResolvedValue(undefined);

    const theme = createThemeController({
      storage,
      mediaQuery,
      windowBridge: { setBackgroundColour },
    });

    expect(theme.preference).toBe("system");
    expect(theme.resolvedTheme.id).toBe("dark");

    const detach = theme.attach(root.element);
    expect(root.classes.has("dark")).toBe(true);
    expect(root.attributes.get("data-theme")).toBe("dark");
    expect(root.colorScheme).toBe("dark");
    expect(setBackgroundColour).toHaveBeenCalledWith(
      BUILTIN_THEMES.dark.windowBackground.r,
      BUILTIN_THEMES.dark.windowBackground.g,
      BUILTIN_THEMES.dark.windowBackground.b,
      BUILTIN_THEMES.dark.windowBackground.a,
    );

    mediaQuery.emit(false);
    theme.applyToElement(root.element);
    expect(theme.resolvedTheme.id).toBe("light");
    expect(root.classes.has("dark")).toBe(false);
    expect(root.attributes.get("data-theme")).toBe("light");
    expect(root.colorScheme).toBe("light");

    detach();
  });

  it("persists preferences, cycles modes, and falls back for unknown persisted ids", () => {
    const storage = createMemoryStorage({
      [FRAME_STORAGE_KEYS.theme]: "unknown-theme",
    });
    const mediaQuery = createFakeMediaQuery(false);
    const theme = createThemeController({ storage, mediaQuery });

    // Unknown ID falls back safely to system appearance.
    expect(theme.resolvedTheme.id).toBe("light");

    theme.setPreference("dark");
    expect(theme.resolvedTheme.id).toBe("dark");
    expect(storage.getItem(FRAME_STORAGE_KEYS.theme)).toBe("dark");

    // Cycle order: dark -> system -> light -> dark
    expect(theme.cyclePreference()).toBe("system");
    expect(theme.cyclePreference()).toBe("light");
    expect(theme.cyclePreference()).toBe("dark");
  });

  it("supports registering and unregistering custom themes with CSS token cleanup", () => {
    const storage = createMemoryStorage();
    const root = createFakeRootElement();
    const sepia: ThemeDefinition = {
      id: "sepia",
      label: "Warm Sepia",
      appearance: "light",
      windowBackground: { r: 244, g: 236, b: 216, a: 255 },
      tokens: {
        "--background": "oklch(0.95 0.02 80)",
        "--sidebar": "oklch(0.92 0.02 80)",
      },
    };

    const theme = createThemeController({ storage });
    theme.registerTheme(sepia);
    expect(theme.listThemes().map((item) => item.id)).toContain("sepia");

    theme.setPreference("sepia");
    theme.applyToElement(root.element);
    expect(root.attributes.get("data-theme")).toBe("sepia");
    expect(root.styles.get("--background")).toBe("oklch(0.95 0.02 80)");
    expect(root.styles.get("--sidebar")).toBe("oklch(0.92 0.02 80)");

    // Built-in themes cannot be unregistered.
    expect(theme.unregisterTheme("light")).toBe(false);
    expect(theme.unregisterTheme("dark")).toBe(false);

    // Unregistering active custom theme resets preference to system and cleans up custom tokens.
    expect(theme.unregisterTheme("sepia")).toBe(true);
    expect(theme.preference).toBe("system");
    theme.applyToElement(root.element);
    expect(root.styles.has("--background")).toBe(false);
    expect(root.styles.has("--sidebar")).toBe(false);
  });
});
