import { describe, expect, it } from "vitest";
import de from "./de.json";
import en from "./en.json";
import { createLocalization } from "./localization.svelte";

describe("interface localization", () => {
  it("switches reactive translations and restores the choice on startup", async () => {
    const preferences = new Map<string, string>();
    const storage = {
      getItem: (key: string) => preferences.get(key) ?? null,
      setItem: (key: string, value: string) => preferences.set(key, value),
    };
    const root = { lang: "" };
    const localization = createLocalization(storage, root);
    await localization.ready;
    const search = $derived(localization.t("shell.search"));
    const getSearch = (): string => search;

    expect(getSearch()).toBe("Search");
    expect(root.lang).toBe("en");

    localization.setLocale("de");
    expect(getSearch()).toBe("Suche");
    expect(root.lang).toBe("de");
    expect(localization.t("theme.current", { theme: localization.t("theme.dark") })).toBe(
      "Farbschema: Dunkel",
    );

    const relaunched = createLocalization(storage, root);
    await relaunched.ready;
    expect(relaunched.t("shell.search")).toBe("Suche");

    relaunched.setLocale("en");
    expect(relaunched.t("shell.search")).toBe("Search");
    expect(root.lang).toBe("en");
  });

  it("falls back to English for an unsupported preference and switches even if saving fails", async () => {
    const localization = createLocalization(
      {
        getItem: () => "unknown",
        setItem: () => {
          throw new Error("Storage unavailable");
        },
      },
      null,
    );
    await localization.ready;

    expect(localization.locale).toBe("en");
    localization.setLocale("de");
    expect(localization.t("shell.search")).toBe("Suche");
  });

  it("keeps German message keys and interpolation fields in sync with English", () => {
    const messageShape = (messages: Record<string, string>): Record<string, string[]> =>
      Object.fromEntries(
        Object.entries(messages).map(([key, value]) => [
          key,
          (value.match(/{{\w+}}/g) ?? []).sort(),
        ]),
      );

    expect(messageShape(de)).toEqual(messageShape(en));
  });
});
