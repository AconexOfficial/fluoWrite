const MAX_NAME_BYTES = 255;
const encoder = new TextEncoder();
const reservedName = /^(?:con|conin\$|conout\$|prn|aux|nul|(?:com|lpt)[1-9¹²³])$/i;
const invalidCharacter = /[<>:"/\\|?*\p{Cc}]/u;

/** Returns the key used to compare destinations in the cached directory listing. */
export function projectNameKey(name: string, caseInsensitive: boolean): string {
  return caseInsensitive ? name.toLowerCase() : name;
}

/** Checks the portable folder-name rules before submission. Go revalidates on creation. */
export function projectNameProblem(name: string): "tooLong" | "invalid" | undefined {
  if (encoder.encode(name).length > MAX_NAME_BYTES) return "tooLong";
  const base = (name.split(".", 1)[0] ?? "").replace(/ +$/, "");
  if (invalidCharacter.test(name) || name.endsWith(".") || reservedName.test(base)) {
    return "invalid";
  }
  return undefined;
}

/** Recognizes the structured cause attached only to a destination collision. */
export function isProjectNameConflict(error: unknown): boolean {
  if (!(error instanceof Error)) return false;
  const cause = error.cause;
  return (
    typeof cause === "object" && cause !== null && "nameTaken" in cause && cause.nameTaken === true
  );
}
