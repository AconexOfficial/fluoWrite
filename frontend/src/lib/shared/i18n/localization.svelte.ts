import { createInstance, type TFunction } from "i18next";
import de from "./de.json";
import en from "./en.json";

/** Supported interface languages and their native display names. */
export const INTERFACE_LANGUAGES = [
  { id: "en", name: "English" },
  { id: "de", name: "Deutsch" },
] as const;

/** Language code used by the interface and the document's lang attribute. */
export type InterfaceLocale = (typeof INTERFACE_LANGUAGES)[number]["id"];

const DEFAULT_LOCALE = "en";
const STORAGE_KEY = "fluowrite.interface.locale.v1";
const resources = { en: { translation: en }, de: { translation: de } } satisfies Record<
  InterfaceLocale,
  { translation: Record<string, string> }
>;

type LocaleStorage = Pick<Storage, "getItem" | "setItem">;

/** Interface language preference and its reactive translator. */
export interface Localization {
  readonly ready: Promise<TFunction>;
  readonly locale: InterfaceLocale;
  readonly t: TFunction;
  setLocale(next: InterfaceLocale): void;
}

function getLocalStorage(): LocaleStorage | null {
  try {
    return typeof window === "undefined" ? null : window.localStorage;
  } catch {
    return null;
  }
}

function loadLocale(storage: LocaleStorage | null): InterfaceLocale {
  try {
    const saved = storage?.getItem(STORAGE_KEY);
    return INTERFACE_LANGUAGES.find(({ id }) => id === saved)?.id ?? DEFAULT_LOCALE;
  } catch {
    return DEFAULT_LOCALE;
  }
}

/** Creates a reactive translator for plain UI text and restores the saved language. */
export function createLocalization(
  storage: LocaleStorage | null,
  root: Pick<HTMLElement, "lang"> | null,
): Localization {
  const initialLocale = loadLocale(storage);
  let locale = $state(initialLocale);
  const i18n = createInstance();
  const ready = i18n.init({
    resources,
    lng: DEFAULT_LOCALE,
    fallbackLng: DEFAULT_LOCALE,
    keySeparator: false,
    // Svelte escapes these strings when rendering text and attributes.
    interpolation: { escapeValue: false },
  });
  const translate = $derived(i18n.getFixedT(locale));

  if (root) {
    root.lang = initialLocale;
  }

  return {
    ready,
    get locale() {
      return locale;
    },
    get t() {
      return translate;
    },
    setLocale(next: InterfaceLocale): void {
      locale = next;
      if (root) {
        root.lang = next;
      }
      try {
        storage?.setItem(STORAGE_KEY, next);
      } catch {
        // The language still switches for the current session.
      }
    },
  };
}

/** Localization state for the current app window. Await ready before rendering. */
export const localization = createLocalization(
  getLocalStorage(),
  typeof document === "undefined" ? null : document.documentElement,
);
