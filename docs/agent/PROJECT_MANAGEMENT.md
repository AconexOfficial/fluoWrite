# Project Management

Track fluoWrite work in [GitHub Issues](https://github.com/AconexOfficial/fluoWrite/issues) and the [fluoWrite project](https://github.com/users/AconexOfficial/projects/1). Use [Issue Structure](ISSUE_STRUCTURE.md) for titles, templates, and verification, and [Git Hygiene](GIT_HYGIENE.md) for branch, commit, and delivery rules.

## Open and Triage an Issue

1. Check for an existing issue. Give each independently verifiable outcome its own issue, and link related work instead of duplicating it.
2. Use the appropriate issue template and the matching native type. Set relevant repository labels separately from the type.

   | Work | Issue type | Typical label |
   | --- | --- | --- |
   | Unexpected behavior | Bug | `bug` |
   | New or improved user-facing capability | Feature | `enhancement` |
   | Tooling, dependencies, or other upkeep | Task | `maintenance` |

3. Assign the person who owns the work when known. Leave ownership unassigned when it hasn't been agreed.
4. Always set both native issue fields, **Priority** and **Effort**, when creating an issue. Priority describes how soon the work matters; Effort estimates the implementation and verification work.
5. Assign a fitting existing milestone. If none fits, create a milestone that describes a broad capability or outcome.
6. Add the issue to the **fluoWrite** project, assign it to the current iteration, and set its status to **Backlog**.
7. Leave the issue without a development branch until implementation starts.

### Priority and Effort

| Priority | Use when |
| --- | --- |
| Low | Optional polish or work that can wait without affecting planned outcomes. |
| Medium | Useful planned work with no immediate deadline or major impact from waiting. |
| High | Core workflow work, a milestone-critical deliverable, or a substantial problem affecting normal use. |
| Urgent | Immediate action is needed, such as for active data loss or a critical workflow with no practical workaround. |

| Effort | Use when |
| --- | --- |
| Small | A localized change with straightforward verification. |
| Average | A bounded change with multiple steps or meaningful edge cases to verify. |
| Large | Substantial integration across components or layers, with several behaviors to verify. |
| Gigantic | A broad initiative with multiple independently deliverable outcomes; consider splitting it before scheduling. |

Reassess the ratings when scope or impact changes. For historical issues, treat ratings as estimates; don't infer urgency merely because an issue was completed early.

## Start Work on an Issue

Move the issue to **Ready** when it is ready to start. When implementation actually begins, prepare `issue/FW-<N>` from remote `main` as a linked branch in the issue's **Development** section and move the issue to **In progress**. Use the FW number for the branch name and the GitHub issue number for the command:

```powershell
gh issue develop <github-number> --list -R AconexOfficial/fluoWrite
gh issue develop <github-number> --base main --name issue/FW-<N> -R AconexOfficial/fluoWrite
```

Reuse the expected branch if it is already linked. Check the linked branches before creating or retrying, and list them again to verify the link afterward. If the remote branch exists without a link, preserve it and report the pending link if it cannot be attached.

## Relationships and Milestones

- Use **Relates to** for follow-ups and work that builds on completed issues. Use **Blocked by** only when unfinished work elsewhere prevents an issue from progressing or being completed. Don't add retroactive blockers. Use a **Parent** only when the issue is genuinely part of a larger tracked issue.
- Name milestones after broad capabilities, such as **Desktop app foundation**, **Local project workflow**, or **Manuscript sidebar**. Describe what someone can do when the milestone is complete.
- Assign issues to the milestone whose outcome they contribute to, including completed issues when they fit. Don't create a milestone for each implementation phase. Close a milestone when its stated outcome is met; leave the due date unset unless there is an agreed deadline.

## Project Views and Iterations

- Set both the status and iteration on new issues: **Backlog** is the starting status, and the current iteration determines where the issue appears. Project membership alone won't make an issue appear on a board filtered to `iteration:@current` or `iteration:@next`.
- Iterations have date ranges. Adjust the project iteration dates if the schedule changes; the filtered views advance automatically.
- Use native issue fields as the source of truth. To expose an issue field such as **Effort**, add the existing field from a table view using **+ → Add field**, then configure the individual views. A project field with a matching name or options is separate and won't sync automatically.

## Update and Close an Issue

1. Keep scope, acceptance criteria, and project status aligned with the work. If a newly discovered prerequisite prevents progress, link it as a blocker and explain what is needed.
2. Follow the [Git Hygiene PR workflow](GIT_HYGIENE.md#2-branching--merge-workflow) for delivery and branch cleanup. Once issue work is completed and its required verification has passed, the standing completion handoff discovers existing PRs by repository, head, base, and issue linkage across open (including draft), merged, and closed states before creating or retrying. If the discovered implementing PR is merged or closed unmerged, it reports and stops before any mutation, including the issue body update; do not reopen or duplicate it. Otherwise, after readiness passes, it updates the issue **Verification** section with automated and manual results and relevant context, ticks only existing acceptance criteria supported by evidence, and preserves pending checks and unrelated issue content per [Issue Structure](ISSUE_STRUCTURE.md#acceptance-criteria-and-verification); it verifies the saved issue body before opening or reusing the PR. Existing PRs are reused only after that verification, and a failed or unverified update stops later mutations until rechecked. Retry idempotently without duplicating Verification entries or re-ticking criteria. It then opens or reuses the implementing PR for the pushed linked branch, links it to the issue, and moves the issue to **In review** in the **fluoWrite** project. Reuse an open PR instead of creating another; reuse a draft, adding a missing issue link, without promoting it or moving the issue. Stop and report on ambiguous matches or a failed or unavailable required check; alternative evidence must satisfy that check, and any waiver needs an explicit decision outside the handoff. The handoff must not bypass a required check. Ad hoc PR creation outside that handoff requires explicit user permission. A human alone approves the PR; approval, merge, and the PR outcome are not part of the handoff.
3. Record automated and manual verification separately. Check off criteria supported by the results, and keep the issue open while required acceptance or delivery is pending.
4. Once the work is delivered and accepted, close the issue and confirm it appears as **Done** in the project. Review its milestone against the stated outcome before closing the milestone.
