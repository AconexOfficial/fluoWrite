# Native desktop QA

The coordinator builds a Windows QA candidate and prepares a unique run.
Use the repo root for these commands:

```powershell
wails3 task build EXTRA_TAGS=desktop_qa BIN_DIR=bin/desktop-qa
pwsh -NoProfile -File scripts/qa-app.ps1 prepare fw-20-smoke
pwsh -NoProfile -File scripts/qa-app.ps1 start fw-20-smoke
pwsh -NoProfile -File scripts/qa-app.ps1 status fw-20-smoke
pwsh -NoProfile -File scripts/qa-app.ps1 quit fw-20-smoke
pwsh -NoProfile -File scripts/qa-app.ps1 relaunch fw-20-smoke
```

The tagged binary uses the launcher's disposable project library. Standard
builds still use the normal library. `prepare` verifies the build tag, copies
the binary, creates an empty manuscript directory and refuses to reuse an
existing run ID. The coordinator may add a disposable fixture there when a
task needs one. Each run retains its WebView2 profile and manuscript files
across restarts. Start a fresh run for a different build or a clean first
pass. `quit` and `relaunch` request normal window closure; resolve any dialog
in the app if closure does not complete. `status` reports a null PID when the
app is closed.

Drive the returned PID in a logged-in Windows desktop session. One option is
Python with `pywinauto` installed: connect with
`Application(backend="uia").connect(process=pid, timeout=10)` and inspect
`top_window().print_control_identifiers(depth=12)`. Connect again with the new PID
after relaunch. Before issuing focus-dependent keys, confirm the target window
owns focus. Save screenshots and other evidence under `EvidenceDirectory`.
Check the project location against `ManuscriptDirectory` before creating or
opening a project. Use native dialogs when the task calls for them. Report
surfaces as unverified if the desktop is locked, UI Automation cannot reach
a control, or approval is unavailable.

For persistence smoke coverage, create a project, edit a text block, save it,
quit, confirm the old process is gone, and reopen the candidate. Check through
the UI that the saved text is present. Close the run after testing.
