# Git Hygiene, Branching & Commit Specification

This document defines mandatory Git rules for all contributors and agentic LLMs working in this repository.

---

## 1. Agent Autonomy & Hard Guardrails

### Allowed Without Asking

- Checking status, diffs, and logs (`git status`, `git diff`, `git log`).
- Creating an issue branch from up-to-date `main` (`git checkout -b issue/FW-<N>`).
- Staging **explicit file paths** (`git add path/to/file`) and creating local atomic commits on the active `issue/FW-<N>` branch.
- Publishing or updating the active `issue/FW-<N>` branch on `origin` with a normal, non-force push (e.g., `git push -u origin issue/FW-<N>`).
- Opening or reusing the implementing PR after issue work is completed and its required verification has passed; this includes updating the issue **Verification** section and ticking only evidenced existing acceptance criteria, verifying the saved issue body, adding a missing issue link to an existing draft without promoting it, and linking the issue and moving it to **In review** (see [the PR workflow](#2-branching--merge-workflow) and [Issue Structure](ISSUE_STRUCTURE.md#acceptance-criteria-and-verification)).

### Strictly Forbidden Without Explicit User Permission

- **Never** push to any other branch or remote.
- **Never** open a pull request outside the completed-and-verified handoff in [the PR workflow](#2-branching--merge-workflow); ad hoc PR creation still requires explicit user permission.
- **Never** open a pull request while a required verification has failed or is unavailable; alternative evidence must satisfy that check, and any exception requires an explicit decision outside the standing handoff. The handoff itself must not bypass a required check.
- **Never** tick an acceptance criterion without supporting evidence, invent or remove criteria, or change unrelated issue content during the completion handoff.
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
   - **Standing completion handoff:** Once issue work is completed, its required verification has passed, and the readiness check clears, update and verify the issue **Verification** section, then open or reuse the implementing PR against `main` for the pushed linked `issue/FW-<N>` branch, link it to the issue, and move the issue to **In review**.
   - **Readiness check:** Before acting, confirm the issue is complete, every verification required by the issue and repository has passed, the linked branch is pushed, and existing PRs have been discovered by repository, head, base, and issue linkage across open (including draft), merged, and closed states. Stop and report if any condition fails, including a failed or unavailable required check, or if matches are ambiguous. If a merged or closed-unmerged implementing PR is found, stop and report before any mutation, including the issue body update; do not reopen or duplicate it. Alternative evidence must satisfy the required check; otherwise obtain an explicit decision outside this handoff. Do not bypass or waive a required check within this handoff.
   - **Issue body update:** After readiness passes and no merged or closed implementing PR was found, update the issue **Verification** section with automated and manual results and relevant context, and tick only existing acceptance criteria supported by evidence. Preserve pending checks and unrelated issue content, following [Issue Structure](ISSUE_STRUCTURE.md#acceptance-criteria-and-verification). Fetch the saved issue body and verify the update; only then open or reuse the PR. A failed or unverified update stops all later mutations until the body is rechecked.
   - **Ad hoc PRs:** Creating one outside this handoff requires explicit user permission.
   - **Reuse, do not duplicate:** Existing open PRs may be reused only after the saved issue body update is verified. Reuse one instead of creating another. Add a missing issue link to a draft within this handoff, but never mark it ready or move the issue to **In review**.
   - When opening the PR, title it `[FW-<N>] <Summary>` (e.g., `[FW-8] Add manuscript outline controls`). Use the [PR template](../../.github/pull_request_template.md) to summarize the change, link the issue, and record automated and manual verification separately. Use `Closes #N` only if merging completes the issue.
   - When you open or reuse a non-draft PR, link it to the issue and move the linked issue to **In review** in the **fluoWrite** project. If it is already there, leave it unchanged.
   - On Windows, pass issue and PR descriptions to `gh` with `--body-file <path>` using a UTF-8 file. Avoid piping text between PowerShell and `gh`: mismatched console encodings can corrupt non-ASCII characters. Verify the saved description on GitHub.
   - Add a **Review notes** section only when there's a specific decision or behavior the reviewer should check.
   - Run every verification required by the issue and repository before the handoff and record the results. A failed or unavailable required check blocks the handoff; alternative evidence must satisfy that check, and any waiver requires an explicit decision outside this handoff. Resolve conflicts and rerun affected checks if the branch changes; rebase only with explicit user permission.
   - **Human-only approval:** A human alone approves the PR and decides its outcome; approval and merge are not part of the automatic handoff. Once required checks and acceptance pass, merge on GitHub only with explicit user approval. Use **Create a merge commit** to preserve the issue's atomic commits. The `main` ruleset requires PRs and blocks force pushes and deletion.
   - After a partial failure, recheck the branch and saved issue body, rediscover the PR by repository, head, base, and issue linkage across states, and check the issue link and board; retry only the missing authorized steps. Retry idempotently: do not duplicate **Verification** entries or re-tick criteria. If PR creation succeeded but linking failed, discover and reuse that PR only after the saved body update is verified, add the link, and continue; never create a duplicate. A failed or unverified issue body update stops later mutations until it is rechecked.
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
