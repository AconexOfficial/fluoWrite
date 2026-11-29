# GitHub Issue Structure

Use a title like `[FW-8] Add manuscript outline controls`. Lead with what the reader needs to understand the issue and decide whether the work is done. Use the headings below as a starting point and omit optional sections that have nothing useful to add.

## Conventions

- Use `[FW-<N>] <summary>`, with the issue's FW number and a short, sentence-case summary. For bugs, name the symptom and where it occurs; for features and maintenance, start with an action verb.
- Use `##` headings in the issue body and keep the order shown in the templates. Keep each issue focused on one outcome. Link related issues instead of repeating their descriptions.
- Write in plain language and include concrete details that affect the outcome. Name the screen, action, or command instead of relying on phrases like “works correctly.” Include implementation details when they explain a constraint, decision, or confirmed cause.
- Remove template comments and unused optional headings before posting. If a required fact is unknown, say what is unknown rather than filling it in from memory.

## Bug

- **Problem:** Describe the observable behavior, who it affects, and why it matters.
- **Reproduction:** Give any relevant setup, OS, and app version, then list numbered steps. State the actual and expected results. If reproduction is intermittent or unknown, say so.
- **Acceptance criteria:** List the observable outcomes that would show the bug is fixed, including relevant cases that should keep working.
- **Investigation** (optional): Record findings and distinguish confirmed causes from hypotheses.
- **Resolution** (once fixed): Explain what changed and why it resolves the problem.

## Feature

- **Goal:** Describe what the user should be able to do and why it matters.
- **Scope:** Describe the behaviors and relevant edge cases. Name exclusions when they help distinguish this issue from future work.
- **Acceptance criteria:** List outcomes someone can verify. Give independently testable phases their own issues and link them.
- **Proposed approach** (optional): Record a design decision, constraint, or open question that matters to the work.

## Maintenance

- **Context:** Explain why the work is needed.
- **Scope:** Describe what changes, what constraints apply, and what existing behavior should be preserved.
- **Acceptance criteria:** List observable checks, such as a command succeeding or an existing workflow remaining usable.
- **Proposed approach** (optional): Explain a technical choice when it helps a reader understand or review the work.

## Acceptance Criteria and Verification

Use Markdown task lists (`- [ ]`) for acceptance criteria. Write each item so a reader can tell whether it passed.

For example:

- Too vague: “The manuscript tree works correctly.”
- Verifiable: “With a Group selected, adding a Text places it inside that Group and reveals the new row.”

Add a **Verification** section when checks have been run or when a specific check is waiting on someone. Record the action or command, the result, and relevant context such as OS or build. Mark pending checks explicitly. Check off an acceptance criterion only when the available evidence covers it; passing automated checks does not imply that a separate manual check passed.

## Copyable Templates

### Bug

```markdown
## Problem
<!-- What happens, who is affected, and what is the impact? -->

## Reproduction
**Setup:** <!-- Relevant OS, app version, and starting state. -->

1. <!-- First action. -->
2. <!-- Next action. -->

**Actual:** <!-- What happened? -->
**Expected:** <!-- What should have happened? -->

## Acceptance criteria
- [ ] <!-- Observable result that demonstrates the fix. -->
- [ ] <!-- Relevant regression case, if any. -->

## Investigation
<!-- Optional: confirmed findings and separately labeled hypotheses. -->

## Resolution
<!-- Once fixed: what changed and why it resolves the problem. -->

## Verification
<!-- Checks run, results, and any pending manual checks. -->

## Related work
<!-- Labeled links to the cause, fix, or related issues. -->
```

### Feature

```markdown
## Goal
<!-- What should the user be able to do, and why? -->

## Scope
- <!-- Behavior included in this issue. -->
- <!-- Relevant edge case or explicit exclusion. -->

## Acceptance criteria
- [ ] <!-- User action and observable result. -->

## Proposed approach
<!-- Optional: meaningful design choices, constraints, or open questions. -->

## Verification
<!-- Checks run, results, and any pending manual checks. -->

## Related work
<!-- Labeled links to prerequisites, the implementation, or later phases. -->
```

### Maintenance

```markdown
## Context
<!-- What needs to change, and why now? -->

## Scope
- <!-- Change and any constraints. -->
- <!-- Existing behavior to preserve, where relevant. -->

## Acceptance criteria
- [ ] <!-- Observable result, report, or command outcome. -->

## Proposed approach
<!-- Optional: technical choice or trade-off worth recording. -->

## Verification
<!-- Checks run, results, and any pending manual checks. -->

## Related work
<!-- Labeled links to earlier decisions, dependencies, or the implementation. -->
```

## Updating and Backfilling Issues

- **When opening:** Capture the problem or goal, the reproduction or scope, and how to tell the work is done. Include the technical approach only if it helps resolve a decision or explain a constraint.
- **While working:** Update the issue when the agreed scope changes or a finding changes how someone should understand it. Keep investigation notes separate from the original reproduction and proposed approaches separate from what shipped.
- **After implementation:** Record the actual resolution for bugs or any meaningful departure from the proposed approach for other issues. Link the implementation, add verification results, and leave pending acceptance criteria visible.
- **When backfilling:** Use commits, PRs, and recorded checks as evidence. Label inferred intent as such, and leave verification explicitly unrecorded when there is no evidence it happened. A commit can show what changed without proving the original cause or that someone manually tested it.

## Related Work

Add a **Related work** section when links help explain the history or scope. Label each relationship:

- Use GitHub's **Relates to** for follow-ups and work that builds on completed issues. Use **Blocked by** only when unfinished work in another issue must be completed before this issue can proceed or be finished. Do not backfill blockers for already-completed work.

- **Related to #8**, **Follow-up to #2**, or **Followed up in #8**: Explain the connection briefly if it is unclear.
- **Introduced by**: Link the exact commit only when the cause is confirmed. Otherwise use **Suspected since**, or record the last known good and first affected versions.
- **Fixed in**: Link the PR or the full GitHub commit URL. If the commit is still local, give the short SHA and say it is local.

Ordinary issue references do not close issues. Use `Closes #N` in a PR targeting `main` when merging that PR should close the issue. See [GitHub’s guide to linking pull requests to issues](https://docs.github.com/en/issues/tracking-your-work-with-issues/using-issues/linking-a-pull-request-to-an-issue).
