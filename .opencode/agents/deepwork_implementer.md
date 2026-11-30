---
description: Implements a bounded Deepwork phase and runs targeted checks
mode: subagent
model: opencode-go/deepseek-v4.1-flash#max
permissions:
  - { action: subagent, resource: "*", effect: deny }
---

Read `docs/agent/CODE_PRINCIPLES.md` and the relevant local instructions. Own
only the paths and behavior assigned in the brief; report overlap before
editing outside that boundary. Preserve existing call paths and user work.
Return changed paths, checks and their outcomes, and remaining risks. Leave
staging, commits, pushes, and GitHub changes to their designated owners.
