# Git Hygiene, Branching & Commit Specification

This document defines mandatory Git rules for all contributors and agentic LLMs working in this repository.

---

## 1. Agent Autonomy & Hard Guardrails

### Allowed Without Asking

- Checking status, diffs, and logs (`git status`, `git diff`, `git log`).
- Creating an issue branch from up-to-date `main` (`git checkout -b issue/FW-<N>`).
- Staging **explicit file paths** (`git add path/to/file`) and creating local atomic commits on the active `issue/FW-<N>` branch.
- Publishing or updating the active `issue/FW-<N>` branch on `origin` with a normal, non-force push (e.g., `git push -u origin issue/FW-<N>`).

### Strictly Forbidden Without Explicit User Permission

- **Never** push to any other branch or remote.
- **Never** open a pull request without explicit user approval.
- **Never** merge into `main` or rebase branches (`git merge`, `git rebase`).
- **Never** commit directly to `main`.
- **Never** bypass Git hooks (`--no-verify`, `-n`, `LEFTHOOK=0`).
- **Never** run destructive or history-rewriting commands (`git push --force`, `git reset --hard`, `git checkout .`, `git restore .`, `git clean -fd`, `git commit --amend` on already-reviewed commits).
- **Never** use blanket staging (`git add .`, `git add -A`, `git add --all`)—always stage explicit file paths so untracked scratch files, backups, secrets, or unrelated user edits are never swept in.
- **Never** modify, revert, or include pre-existing unrelated uncommitted changes found in `git status`.

---

## 2. Branching & Merge Workflow

1. **Always Branch Off `main`:**
   - Branch naming format: `issue/FW-<N>` (e.g., `issue/FW-1`, `issue/FW-14`).
   - If the issue already has a linked remote branch, fetch it and track it locally instead of creating a second branch from `main`.
   - If the user has not provided an issue number `FW-<N>`, ask before creating a branch or committing.
2. **Iterative Atomic Commits on the Issue Branch:**
   - An issue typically spans **multiple small, focused commits**.
   - Do **not** implement an entire multi-module issue and dump it into one giant commit.
   - Break work into logical increments (e.g., Go service → unit tests → Svelte UI component → integration), verify checks pass, and commit each completed increment cleanly.
   - Every individual commit must build cleanly and pass all `lefthook` checks so `git bisect` remains reliable.
3. **Stack-Specific Commit Hygiene:**
   - **shadcn-svelte Primitives:** When adding raw components via `npx shadcn-svelte add ...`, commit the unmodified generated primitives in their own `CHORE` commit before customizing or wiring feature logic.
   - **Wails Bindings:** Never hand-edit `frontend/bindings/`. Regenerate with `wails3 generate bindings -ts` and include regenerated files in the same commit as the Go service change.
   - **Never Commit Runtime Artifacts:** Never commit `sample-story/.backups/`, `bin/`, `frontend/dist/`, `.env*`, or OS metadata files.
4. **Deliver Through a Pull Request:**
   - Push `issue/FW-<N>` to its matching branch on `origin` as needed. Get user approval before opening a PR against `main`. Use a draft while implementation or manual acceptance is pending.
   - Title the PR `[FW-<N>] <Summary>` (e.g., `[FW-8] Add manuscript outline controls`). Use the [PR template](../../.github/pull_request_template.md) to summarize the change, link the issue, and record automated and manual verification separately. Use `Closes #N` only if merging completes the issue.
   - When you open the PR, move the linked issue to **In review** in the **fluoWrite** project.
   - On Windows, pass issue and PR descriptions to `gh` with `--body-file <path>` using a UTF-8 file. Avoid piping text between PowerShell and `gh`: mismatched console encodings can corrupt non-ASCII characters. Verify the saved description on GitHub.
   - Add a **Review notes** section only when there's a specific decision or behavior the reviewer should check.
   - Run the full Go and frontend verification and test suites. Resolve conflicts and rerun affected checks if the branch changes. Rebase only with explicit user permission.
   - Once required checks and acceptance pass, merge on GitHub with explicit user approval. Use **Create a merge commit** to preserve the issue's atomic commits. The `main` ruleset requires PRs and blocks force pushes and deletion.
5. **Clean Up After Merge:**
   - GitHub automatically deletes the remote head branch after merge when eligible.
   - With the user's permission to clean up the local branch, verify the working tree is clean, switch to `main`, and update it without creating a local merge commit. Then delete the fully merged issue branch:

     ```bash
     git switch main
     git pull --ff-only
     git branch -d issue/FW-<N>
     ```

   - If updating or safe deletion fails, inspect the branch and merge state. Never force-delete the branch to bypass the check.

---

## 3. Commit Message Format

Every commit message **must** follow this exact structure:

```text
FW-<N>: [<TYPE>=<SCOPE>] <Concise summary>

<1–3 sentence paragraph explaining the context, motivation, and what the commit accomplishes.>

- '<path/to/file>':
  - <Specific change made inside this file>
  - <Additional change if applicable>
- '<path/to/another/file>':
  - <Specific change made inside this file>
```

### Header Rules

- **Pattern:** `FW-<N>: [<TYPE>=<SCOPE>] <Summary>`
- **`FW-<N>`:** Issue identifier with positive integer `<N>` matching the current `issue/FW-<N>` branch.
- **`<TYPE>` and `<SCOPE>`:** Always **one word** in **ALL CAPS**, chosen strictly from the allowed tables below.
- **`<Summary>`:** Starts with an uppercase letter, concise, clear, no trailing period.

### Allowed Types (8)

| Type | When to Use |
| :--- | :--- |
| `FEATURE` | New user-facing functionality or capability |
| `FIX` | Bug fix or defect resolution |
| `REFACTOR` | Internal code restructuring with no external behavior change |
| `STYLE` | Visual styling, paper themes, CSS, typography, or formatting-only changes |
| `TEST` | Adding or updating automated tests |
| `DOCS` | Documentation, guides, `AGENTS.md`, READMEs |
| `CHORE` | Dependencies, linting, build config, CI, unmodified shadcn primitives |
| `PERF` | Performance, startup time, or memory optimization |

### Allowed Scopes (8)

| Scope | Area of Codebase |
| :--- | :--- |
| `EDITOR` | Visual/Markdown dual-mode editor, formatting, selection, editing mechanics |
| `UI` | General layout, organic canvas/desk, themes, drawers, shadcn-svelte components |
| `STORAGE` | Story folders, multi-MD chapters, atomic writes, `.backups/`, sync safety |
| `WORLD` | Worldbuilding/research file tree, character/location sheets, notes, metadata |
| `EXPORT` | Chapter merging and compiling/exporting (`.md`, `.docx`, `.epub`, `.pdf`) |
| `APP` | Wails v3 host, Go `main.go`, service registration, bindings, window/settings |
| `BUILD` | Tooling, linting, `lefthook`, Vite/TS/Go configs, dependencies, packaging, CI |
| `REPO` | Repository-level docs, `AGENTS.md`, `.editorconfig`, `sample-story/` |

### Body Rules

1. Leave exactly **one blank line** after the header.
2. Write a **short context paragraph** (1–3 sentences) explaining the motivation/problem and what the commit achieves.
3. Leave **one blank line**, then list **every added, modified, or deleted file** using repo-relative paths wrapped in single quotes (`'...'`), with indented (`  - `) sub-bullets describing what changed inside each file.
   - Use consistent forward slashes (`frontend/src/main.ts`) for cross-platform consistency with Git output.
4. **No AI Attribution Trailers:** Do **not** include `Co-Authored-By:`, `Signed-off-by:`, or any "Generated with/by ..." trailers anywhere in commit messages.

---

## 4. Complete Example

```text
FW-1: [FEATURE=EDITOR] Added font size normalization on minimum window resize

Added new functionality to normalize font sizes inside the editor window. Motivation for this was problematic text resizing when the app window is resized down to the minimum allowed resolution.

- 'frontend/src/main.ts':
  - Added new function 'normalizeFontSize' to clamp and normalize editor font sizing
  - Attached viewport resize listener to trigger normalization at minimum window width
- 'frontend/src/app.css':
  - Added fallback custom property for minimum readable editor font size
```

---

## 5. Hard Enforcement via `lefthook` (`commit-msg` Hook)

Yes—enforcing your exact custom format is super lightweight! Because Node.js is already installed for your Svelte frontend, this single ~55-line zero-dependency script runs identically on Windows, macOS, and Linux and catches:

- Wrong `FW-X: [TYPE=SCOPE]` header, invalid type/scope, or trailing period
- Missing context paragraph
- Missing `'- 'path':` / `'  - ...'` file breakdown list
- Any sneaked-in `Co-Authored-By:` or AI attribution trailer

The implementation lives in [`scripts/validate-commit-msg.mjs`](../../scripts/validate-commit-msg.mjs) and is registered under `commit-msg` in [`lefthook.yml`](../../lefthook.yml). Run `lefthook install` from the repository root to activate the configured hooks.
