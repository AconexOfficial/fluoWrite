# Code Principles, Architecture, Style & Testing

This document defines engineering principles, architectural boundaries, commenting standards, and testing expectations for both **Go** and **TypeScript + Svelte 5**.

> **Scope Note:** Formatting, unused symbols, strict type rules, and basic static checks are already enforced by `golangci-lint` v2, `eslint`, `svelte-check`, and `lefthook` (see the verification commands in [AGENTS.md](../../AGENTS.md#commands)). This document governs **design, modularity, invariants, commenting, and testing** that linters cannot judge alone.

---

## 1. Core Engineering Philosophy

- **KISS (Keep It Simple, Stupid):** Prefer clear, boring, readable code over clever abstractions or compact one-liners.
- **YAGNI (You Aren't Gonna Need It):** Solve today's concrete requirement cleanly. Do not introduce generic frameworks, plugin layers, or abstract hierarchies for a single implementation.
- **Clean Code & SOLID (Pragmatically Applied):**
  - Keep modules cohesive with a single, clear responsibility.
  - Depend on narrow interfaces at module boundaries so components remain decoupled, replaceable, and easy to test.
  - Keep functions focused on one level of abstraction and readable without excessive scrolling (target ≤ 50–60 lines; split larger routines into cohesive helpers or clearly sectioned steps).

### Synthesized "Power of 10" Rules (Adapted for Go & TypeScript)

1. **Simple, Flat Control Flow:** Favor guard clauses and early returns; keep nesting shallow (≤ 3 levels). Avoid unnecessary recursion; any recursive traversal (e.g., worldbuilding folder walks) **must** enforce an explicit max depth and symlink-cycle guard.
2. **Bounded Loops & Resources:** Put explicit upper bounds on loops, file read sizes, backup counts, and search results so malformed files or runaway directories cannot hang or OOM the app.
3. **Explicit Invariants & Boundary Validation:** Validate inputs and state invariants at module boundaries (e.g., non-empty IDs, resolved paths contained inside the story root, post-save sanity checks).
   - **Go:** Return wrapped `error` values for all recoverable/runtime/input failures; reserve `panic` strictly for impossible programmer bugs or broken startup invariants.
   - **TypeScript:** Throw typed `Error` subclasses for runtime failures; use small `assertInvariant()` and `assertNever()` helpers for internal invariants and exhaustive union handling.
4. **Minimal State Scope:** Avoid global mutable state. Pass dependencies explicitly via constructors/structs (dependency injection).
5. **Check Every Error & Return Value:** Never ignore errors, drop promises, or leave union/enum switches non-exhaustive.
6. **Low Indirection:** Avoid reflection magic, `any`/`unsafe`, implicit side effects, or hidden global registries.

---

## 2. Architecture, Modularity & Language Idioms

### Clean Wails Boundary

- **Go Backend Owns:** Filesystem I/O, atomic chapter writes, `.backups/` management, `story.yaml` manifest handling, folder traversal, search, and exporting.
- **Svelte/TS Frontend Owns:** Editor buffer, Visual ↔ Markdown conversion, organic UI/canvas state, and debounced auto-save scheduling.
- **Thin Service Adapters:** Keep Wails-exposed methods in `backend/services/` thin. Place core Go logic in pure, GUI-independent packages under `backend/internal/` so backend logic is modular and fast to unit test.

### Idiomatic Go vs. TypeScript

- **Go (No Inheritance):** Use **struct composition** and **small, consumer-defined interfaces** (*"accept interfaces, return structs"*). Keep interfaces small (typically 1–3 methods).
- **TypeScript:** Prefer **composition, interfaces, and discriminated unions**. Shallow inheritance or an `abstract class` (max **1 level**) is acceptable **only** when 2+ concrete implementations genuinely share lifecycle or state (e.g., an `EditorAdapter` base for Visual and Markdown modes)—never speculatively.
- **Svelte 5 Headless Separation:** Keep non-trivial state and domain logic in `.ts` or `.svelte.ts` rune modules; keep `.svelte` files focused on declarative rendering and user interaction.

### Preferred Patterns

- **Dependency Injection:** Inject filesystem, clock, and storage interfaces so tests can substitute temp directories or deterministic clocks cleanly.
- **Strategy / Adapter:** Use behind a clean interface for swappable implementations (e.g., Visual vs. Markdown editor views, export targets like `.md`/`.docx`/`.epub`, theme engines).
- **Command / Snapshot Helpers:** Use structured transitions for undoable operations, snapshots, and mode switches.

### Anti-Patterns to Avoid

- **God Modules / God Components:** `.svelte` files mixing raw IPC calls, file/markdown parsing, and complex DOM logic.
- **`$effect` Abuse in Svelte 5:** Never use `$effect` to synchronize derived state—use `$derived` / `$derived.by` instead. Reserve `$effect` strictly for external side effects (DOM/editor mounting, subscriptions, timers).
- **Deep Inheritance & Speculative Abstractions:** Multi-level class hierarchies or "manager/factory" wrappers with only one concrete type.
- **Silent Failure:** Empty `catch {}` blocks, `_ = err`, or discarding unsaved user text when an auto-save fails.
- **Circular Dependencies:** Modules depending on each other in a cycle.
- **Unsolicited UI Filler Copy:** Adding unrequested helper descriptions, placeholder prose, tutorial hints, or boilerplate labels (e.g., `"Ready"`, `"Placeholder slot..."`) to components or views. Keep unspecified surfaces clean and minimal.

---

## 3. Shared Definitions & Single Source of Truth

When errors, constants, strings, types, limits, or pure helper functions are used across **2 or more modules** (or define an app-wide contract), outsource them into dedicated shared modules instead of duplicating literals across files.

### Recommended Shared Categories

| Category | Purpose | Go (`backend/internal/common/`) | Frontend (`frontend/src/lib/shared/`) |
| :--- | :--- | :--- | :--- |
| **Errors** | Canonical sentinel errors / custom `Error` subclasses | `errors.go` | `errors.ts` |
| **Types** | Shared domain DTOs, enums, union types | `types.go` | `types.ts` |
| **Constants & Limits** | App-wide constants, defaults, bounded limits (max file size, max depth, debounce ms, backup retention) | `constants.go` | `constants.ts` |
| **Strings** | Reusable user-facing messages, labels, file/folder names (`story.yaml`, `.backups`) | `strings.go` | `strings.ts` |
| **Functions / Helpers** | Pure, stateless utility functions used across modules | `helpers.go` | `helpers.ts` (or domain-grouped, e.g., `path.ts`) |
| **Invariants / Guards** | Shared assertion helpers, type guards, path containment checks | `guards.go` | `invariants.ts` |
| **Test Fixtures** *(Test-only)* | Reusable dummy values, sample stories, and test builders | `backend/internal/testutil/` | `frontend/src/lib/test/` |

### Rules for Shared Modules

1. **Rule of Two:** Do not move a single-use private constant into shared modules prematurely (YAGNI). Keep module-private values local until shared or promoted to an app-wide contract.
2. **Leaf-Package Rule:** Shared modules must **never** import feature/domain packages (stdlib/built-ins only) to prevent circular dependencies—especially critical in Go.
3. **Keep Test Dummies Out of Production Code:** Shared dummy values and mock fixtures belong exclusively in `backend/internal/testutil/` and `frontend/src/lib/test/`, never in production `constants` or `strings`.

---

## 4. Error Handling, Concurrency & Local-First Safety

### Error Handling

- **Go:** Always wrap errors with actionable context (`fmt.Errorf("save chapter %q: %w", path, err)`) and expose sentinel errors in `backend/internal/common/errors.go` for programmatic checks via `errors.Is` / `errors.As`.
- **TypeScript:** Use custom `Error` subclasses (e.g., `StorageError`, `ValidationError`, `InvariantError` extending `Error`) with `try/catch` and preserve `cause`. Never silently drop an unsaved editor buffer on error—retain in-memory text and surface a clear recovery message.

### Concurrency & Save Safety

- **Serialized Chapter Writes:** Rapid typing, debounced auto-save, manual `Ctrl+S`, and app shutdown can race. Serialize writes per chapter (Go mutex / writer queue) and flush pending saves cleanly on close.
- **Cancellable I/O:** Accept `context.Context` as the first parameter on non-trivial Go I/O, search, and export operations.

### Security & Trust Boundaries

- **Path Traversal Guard:** Canonicalize and verify that every resolved story/chapter/world file path remains strictly within the active story root directory before reading or writing.
- **Safe Rendering:** Never inject untrusted Markdown or file content into Svelte `{@html ...}` without strict sanitization.

---

## 5. Commenting Guidelines

Err on the side of **clarity over ambiguity**, while avoiding comments that merely restate obvious syntax.

### What vs. Why vs. How

- **The *What* (Contract & Structure Level):**
  - Document exported Go types/functions/methods (GoDoc) and exported TypeScript functions/classes/interfaces (TSDoc `/** ... */`) with a concise summary of **what** they do, key preconditions/invariants, and failure behavior.
  - Inside longer multi-step functions, use brief **section comments** (`// 1. Validate path and lock chapter`) to make control flow scannable at a glance.
- **The *Why* & *How* (Implementation Level):**
  - Focus internal comments on **why** a non-obvious decision, constraint, ordering, or edge-case guard exists, and **how** non-trivial logic works (e.g., why temp files are created in the same directory for atomic renames, or how Visual ↔ Markdown scroll positions map).
  - Do **not** narrate trivial operations (`// increment i`, `// return error`).

### Inline vs. Full-Line Placement

- **Inline comments:** Preferred when a short explanation naturally fits beside a single statement, parameter, or constant.

  ```go
  const maxFolderDepth = 16 // Prevents runaway traversal on circular symlinks
  ```

- **Full-line comments (above the block):** Preferred when explaining an entire control block (`for`, `if/else`, lock scope, multi-step transform) or when the rationale needs more than a brief phrase.

  ```go
  // Write to a sibling temp file in the same directory so os.Rename stays on
  // the same filesystem and remains atomic if power is lost mid-save.
  if err := writeTempAndSync(tmpPath, content); err != nil {
      return fmt.Errorf("atomic write %q: %w", targetPath, err)
  }
  ```

---

## 6. Testing & Coverage Strategy

### Coverage Goal

- Aim for **70–80%+ coverage** across core domain logic (`backend/internal/` in Go and pure `.ts` / `.svelte.ts` modules in the frontend). Higher coverage is welcome where valuable, without chasing 100% on boilerplate.
- Exclude thin Wails adapter wiring, generated `frontend/bindings/`, and unmodified `shadcn-svelte` primitives from coverage pressure.

### What to Test (High Signal)

- **Go (`testing` + `t.TempDir()` + `-race`):**
  - Table-driven unit tests for atomic writes, crash/permission failure recovery, `.backups/` creation and pruning, `story.yaml` parsing, path-traversal rejection, and concurrent save safety under `go test -race ./...`.
  - Use Go fuzz tests (`func Fuzz...`) for Markdown/frontmatter/manifest parsers where malformed user files are possible.
- **Frontend (`Vitest`):**
  - Prioritize fast unit tests for pure `.ts` modules and `.svelte.ts` rune logic: Visual ↔ Markdown round-trip fidelity, multi-chapter merging/splitting, debounce/flush scheduling, and shared helpers/guards.
  - Interactive component/browser tests are optional for now—add them selectively only for high-risk UI flows if fast and practical.

### What NOT to Test (Low Signal)

- Do not write trivial tests for simple getters/setters, pass-through wrappers, or static invariants already guaranteed by the Go compiler, `tsc`, or linters.
- Do not duplicate simple boundary-check tests excessively; write one clean test proving each boundary invariant triggers as expected, then focus tests on real behavior, state transitions, and failure edge cases.
- Test **observable behavior**, not brittle internal implementation details or mock call counts.
