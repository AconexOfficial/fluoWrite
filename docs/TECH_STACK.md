# Fluowrite Tech Stack

Fluowrite is a local-first desktop app for writing novels. The planned storage format is a folder of Markdown files with a `story.yaml` manifest, so stories remain readable outside the app and can be synced or versioned with Git.

| Layer | Technology | Role |
| --- | --- | --- |
| Desktop and backend | Go 1.26, Wails v3 | `main.go` starts the desktop app and embeds the frontend build. Code under `backend/` handles application logic and will own filesystem access. Wails generates the TypeScript bindings in `frontend/bindings/`. |
| Frontend | Svelte 5, TypeScript, Vite, npm | Builds the UI and provides the local development server. npm and `frontend/package-lock.json` are the current dependency workflow. |
| UI | Tailwind CSS v4, shadcn-svelte (Nova/neutral), Bits UI, Lucide | Styling, reusable UI primitives, and icons. |
| Editors | Milkdown Crepe and CodeMirror 6 | Dependencies for the planned visual and raw Markdown editing modes. Neither is wired into the starter UI yet. |
| Tests and coverage | Go `testing` and `go tool cover`; Vitest with V8 | Backend race checks and coverage reports; frontend unit tests and coverage. |
| Quality checks | golangci-lint, gofumpt, goimports, govulncheck, ESLint, Prettier, svelte-check, `tsc`, Lefthook | Formatting, static checks, dependency scanning for Go, and local pre-commit checks. |