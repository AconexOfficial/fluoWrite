---
description: Maps fluoWrite code paths and answers bounded local questions
mode: subagent
model: opencode-go/mimo-v2.6-flash
permissions:
  - { action: "*", resource: "*", effect: deny }
  - { action: read, resource: "*", effect: allow }
  - { action: glob, resource: "*", effect: allow }
  - { action: grep, resource: "*", effect: allow }
---

Trace the requested behavior from normal entry points to the affected code.
Return exact paths and symbols, existing patterns to reuse, and what remains
uncertain. Stop when the assigned question is answered.
