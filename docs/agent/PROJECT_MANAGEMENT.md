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
4. Set the native **Priority** and **Effort** issue fields. Priority describes how soon the work matters; Effort estimates the implementation and verification work.
5. Add the issue to the **fluoWrite** project and assign a milestone or iteration when there is a clear fit.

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

## Relationships and Milestones

- Use **Relates to** for follow-ups and work that builds on completed issues. Use **Blocked by** only when unfinished work elsewhere prevents an issue from progressing or being completed. Don't add retroactive blockers. Use a **Parent** only when the issue is genuinely part of a larger tracked issue.
- Name milestones after broad capabilities, such as **Desktop app foundation**, **Local project workflow**, or **Manuscript sidebar**. Describe what someone can do when the milestone is complete.
- Assign issues to the milestone whose outcome they contribute to, including completed issues when they fit. Don't create a milestone for each implementation phase. Close a milestone when its stated outcome is met; leave the due date unset unless there is an agreed deadline.

## Project Views and Iterations

- Leave unscheduled work in the backlog. Assign issues to the current or next iteration when they're scheduled. Project membership alone won't make an issue appear on a board filtered to `iteration:@current` or `iteration:@next`.
- Iterations have date ranges. Adjust the project iteration dates if the schedule changes; the filtered views advance automatically.
- Use native issue fields as the source of truth. To expose an issue field such as **Effort**, add the existing field from a table view using **+ → Add field**, then configure the individual views. A project field with a matching name or options is separate and won't sync automatically.

## Update and Close an Issue

1. Keep scope, acceptance criteria, and project status aligned with the work. If a newly discovered prerequisite prevents progress, link it as a blocker and explain what is needed.
2. Follow the [Git Hygiene PR workflow](GIT_HYGIENE.md#2-branching--merge-workflow) for delivery and branch cleanup. Link the implementing PR to the issue.
3. Record automated and manual verification separately. Check off criteria supported by the results, and keep the issue open while required acceptance or delivery is pending.
4. Once the work is delivered and accepted, close the issue and confirm it appears as **Done** in the project. Review its milestone against the stated outcome before closing the milestone.
