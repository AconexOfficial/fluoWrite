import { readFileSync } from "node:fs";

const messagePath = process.argv[2];
if (!messagePath) {
  console.error("Usage: node scripts/validate-commit-msg.mjs <commit-msg-file>");
  process.exit(1);
}

const message = readFileSync(messagePath, "utf8")
  .replace(/\r\n/g, "\n")
  .split("\n")
  .filter((line) => !line.startsWith("#"))
  .join("\n");
const [subject = "", separator, ...bodyLines] = message.trimEnd().split("\n");
const header = subject.trimEnd();
const errors = [];

if (/^\s*(?:co-authored-by|signed-off-by)\s*:/im.test(message) || /\bgenerated (?:with|by)\b/i.test(message)) {
  errors.push("Attribution trailers and Generated with/by notices are not allowed.");
}

// Git's standard merge messages do not follow the issue commit format.
if (!/^Merge (?:branch|remote-tracking branch) /.test(header)) {
  const types = "FEATURE|FIX|REFACTOR|STYLE|TEST|DOCS|CHORE|PERF";
  const scopes = "EDITOR|UI|STORAGE|WORLD|EXPORT|APP|BUILD|REPO";
  const headerPattern = new RegExp(`^FW-[1-9][0-9]*: \\[(${types})=(${scopes})\\] [A-Z].*$`);

  if (!headerPattern.test(header) || header.endsWith(".")) {
    errors.push(
      "Expected FW-<N>: [<TYPE>=<SCOPE>] <Capitalized summary> without a trailing period.\n" +
        `  Types: ${types.replaceAll("|", ", ")}\n` +
        `  Scopes: ${scopes.replaceAll("|", ", ")}`,
    );
  }

  const contextEnd = bodyLines.findIndex((line) => line.trim() === "");
  if (
    separator?.trim() !== "" ||
    contextEnd < 1 ||
    bodyLines[0]?.startsWith("- ") ||
    bodyLines[0]?.trim() === ""
  ) {
    errors.push("Use one blank line after the header, then a context paragraph and another blank line.");
  }

  const fileList = contextEnd < 1 ? "" : bodyLines.slice(contextEnd + 1).join("\n");
  const fileListPattern = /^(?:- '[^'\\\n]+':\n(?:  - \S[^\n]*(?:\n|$))+)+$/;
  if (!fileListPattern.test(fileList)) {
    errors.push("List each file as - 'path/to/file': followed by at least one indented '  - ' bullet.");
  }
}

if (errors.length > 0) {
  console.error("Commit message rejected (see docs/agent/GIT_HYGIENE.md):");
  for (const error of errors) console.error(`- ${error}`);
  process.exitCode = 1;
}
