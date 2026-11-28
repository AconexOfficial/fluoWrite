/**
 * The union of restrictions from Windows (`<>:"/\|?*`), macOS (`:`), and
 * Linux (`/` and NUL), plus control characters. One portable set keeps a
 * project folder valid when it is synced or moved to another system.
 */
const disallowedFolderCharacters = /[<>:"/\\|?*\p{Cc}]/gu;

/** Removes characters blocked by the portable folder-name set. */
export function stripDisallowedFolderCharacters(name: string): string {
  return name.replaceAll(disallowedFolderCharacters, "");
}
