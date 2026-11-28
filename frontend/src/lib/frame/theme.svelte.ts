import {
  FRAME_STORAGE_KEYS,
  type StorageLike,
  type ThemeDefinition,
  type ThemePreference,
  type WindowControlsBridge,
} from "./types";

/**
 * Minimal media-query contract for observing OS dark-mode changes.
 */
export interface MediaQueryLike {
  readonly matches: boolean;
  addEventListener(type: "change", listener: (event: { matches: boolean }) => void): void;
  removeEventListener(type: "change", listener: (event: { matches: boolean }) => void): void;
}

/**
 * Built-in theme definitions matching app.css Nova/neutral tokens.
 */
export const BUILTIN_THEMES: Readonly<Record<"light" | "dark", ThemeDefinition>> = {
  light: {
    id: "light",
    label: "Light",
    appearance: "light",
    windowBackground: { r: 250, g: 250, b: 250, a: 255 },
  },
  dark: {
    id: "dark",
    label: "Dark",
    appearance: "dark",
    windowBackground: { r: 23, g: 23, b: 23, a: 255 },
  },
};

/**
 * Configuration options for creating the extensible theme controller.
 */
export interface ThemeControllerOptions {
  defaultPreference?: ThemePreference;
  initialThemes?: readonly ThemeDefinition[];
  storage?: StorageLike | null;
  storageKey?: string;
  mediaQuery?: MediaQueryLike | null;
  windowBridge?: Pick<WindowControlsBridge, "setBackgroundColour"> | null;
}

/**
 * Reactive theme controller interface returned by {@link createThemeController}.
 */
export interface ThemeController {
  readonly preference: ThemePreference;
  readonly systemDark: boolean;
  readonly resolvedTheme: ThemeDefinition;
  listThemes(): ThemeDefinition[];
  registerTheme(definition: ThemeDefinition): void;
  unregisterTheme(id: string): boolean;
  setPreference(preference: ThemePreference): void;
  cyclePreference(): ThemePreference;
  applyToElement(root: HTMLElement): void;
  attach(root: HTMLElement): () => void;
}

function getDefaultStorage(): StorageLike | null {
  if (typeof window === "undefined") {
    return null;
  }
  try {
    return window.localStorage;
  } catch {
    return null;
  }
}

function getDefaultMediaQuery(): MediaQueryLike | null {
  if (typeof window === "undefined" || typeof window.matchMedia !== "function") {
    return null;
  }
  return window.matchMedia("(prefers-color-scheme: dark)");
}

function loadPreference(
  storage: StorageLike | null,
  storageKey: string,
  fallback: ThemePreference,
): ThemePreference {
  if (!storage) {
    return fallback;
  }
  try {
    const raw = storage.getItem(storageKey);
    if (!raw || raw.trim().length === 0) {
      return fallback;
    }
    return raw;
  } catch {
    return fallback;
  }
}

function savePreference(
  storage: StorageLike | null,
  storageKey: string,
  preference: ThemePreference,
): void {
  if (!storage) {
    return;
  }
  try {
    storage.setItem(storageKey, preference);
  } catch {
    // Ignore storage errors so theme toggling always succeeds in memory.
  }
}

/**
 * Creates a reactive, registry-backed theme controller supporting "system",
 * "light", "dark", and dynamically registered custom themes.
 */
export function createThemeController(options: ThemeControllerOptions = {}): ThemeController {
  const storage = options.storage === undefined ? getDefaultStorage() : options.storage;
  const storageKey = options.storageKey ?? FRAME_STORAGE_KEYS.theme;
  const mediaQuery = options.mediaQuery === undefined ? getDefaultMediaQuery() : options.mediaQuery;
  const windowBridge = options.windowBridge ?? null;
  const defaultPreference = options.defaultPreference ?? "system";

  const initialRegistry: Record<string, ThemeDefinition> = {
    [BUILTIN_THEMES.light.id]: BUILTIN_THEMES.light,
    [BUILTIN_THEMES.dark.id]: BUILTIN_THEMES.dark,
  };

  if (options.initialThemes) {
    for (const def of options.initialThemes) {
      initialRegistry[def.id] = def;
    }
  }

  let registry = $state<Record<string, ThemeDefinition>>(initialRegistry);

  let preference = $state<ThemePreference>(loadPreference(storage, storageKey, defaultPreference));
  let systemDark = $state(mediaQuery?.matches ?? false);
  let appliedTokenKeys: string[] = [];

  const resolvedTheme = $derived.by<ThemeDefinition>(() => {
    if (preference === "system") {
      return systemDark ? BUILTIN_THEMES.dark : BUILTIN_THEMES.light;
    }
    const candidate = registry[preference];
    if (candidate) {
      return candidate;
    }
    return systemDark ? BUILTIN_THEMES.dark : BUILTIN_THEMES.light;
  });

  function listThemes(): ThemeDefinition[] {
    return Object.values(registry);
  }

  function registerTheme(definition: ThemeDefinition): void {
    registry = { ...registry, [definition.id]: definition };
  }

  function unregisterTheme(id: string): boolean {
    if (id === BUILTIN_THEMES.light.id || id === BUILTIN_THEMES.dark.id) {
      return false;
    }
    if (!registry[id]) {
      return false;
    }
    const rest = Object.fromEntries(Object.entries(registry).filter(([key]) => key !== id));
    registry = rest;
    if (preference === id) {
      setPreference("system");
    }
    return true;
  }

  function setPreference(next: ThemePreference): void {
    preference = next;
    savePreference(storage, storageKey, next);
  }

  function cyclePreference(): ThemePreference {
    const order: readonly ThemePreference[] = ["system", "light", "dark"];
    const idx = order.indexOf(preference);
    const next = order[(idx + 1) % order.length] ?? "system";
    setPreference(next);
    return next;
  }

  function applyToElement(root: HTMLElement): void {
    const theme = resolvedTheme;

    for (const key of appliedTokenKeys) {
      root.style.removeProperty(key);
    }
    appliedTokenKeys = [];

    if (theme.tokens) {
      for (const [key, value] of Object.entries(theme.tokens)) {
        root.style.setProperty(key, value);
        appliedTokenKeys.push(key);
      }
    }

    root.setAttribute("data-theme", theme.id);
    root.classList.toggle("dark", theme.appearance === "dark");
    root.style.colorScheme = theme.appearance;

    if (windowBridge) {
      const { r, g, b, a } = theme.windowBackground;
      void windowBridge.setBackgroundColour(r, g, b, a).catch(() => {
        // Ignore when running outside a Wails desktop webview (e.g. Vite browser dev).
      });
    }
  }

  function attach(root: HTMLElement): () => void {
    const onMediaChange = (event: { matches: boolean }): void => {
      systemDark = event.matches;
    };

    mediaQuery?.addEventListener("change", onMediaChange);
    applyToElement(root);

    return () => {
      mediaQuery?.removeEventListener("change", onMediaChange);
    };
  }

  return {
    get preference() {
      return preference;
    },
    get systemDark() {
      return systemDark;
    },
    get resolvedTheme() {
      return resolvedTheme;
    },
    listThemes,
    registerTheme,
    unregisterTheme,
    setPreference,
    cyclePreference,
    applyToElement,
    attach,
  };
}
