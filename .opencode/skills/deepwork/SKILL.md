---
name: deepwork
description: Coordinate multi-phase fluoWrite development, reviews, native desktop QA, and GitHub handoffs
---

# fluoWrite Deepwork

Select the `deepwork` primary for broad or risky work. Routine work uses the
normal Build agent. To use the configured primary model, also select
`openai/gpt-6.2-sol#low` in a session with a different stored model.

1. Confirm scope, acceptance criteria, and issue/branch requirements. Keep
   `.slim/deepwork/<issue-or-slug>.md` current with the phase checklist,
   decisions, evidence, blockers, and child session IDs. Read repository guides
   when triggered by `AGENTS.md`; send only the relevant context to each role.
2. Write the atomic phase plan and choose evidence for each acceptance criterion.
   Use `deepwork_explorer` or `deepwork_researcher` only for specific open
   questions. Send the plan to `deepwork_reviewer`; resolve blocking findings
   before implementation.
3. When issue implementation is about to start, send `repository_manager`
   the authorized start-work handoff for branch linkage and board status.
   Track the returned branch locally before editing. Delegate bounded work
   to `deepwork_implementer`. Use native `subagent`
   calls and completion reports; do not poll. Parallelize read-only work or
   disjoint write ownership. After each phase, run checks and ask the reviewer
   to inspect the result. Address blockers before moving on.
4. For user-facing work, follow `docs/agent/DESKTOP_QA.md` to build the
   native QA candidate and prepare an isolated run. Start `quality_assurance`
   with only the writer's goal, candidate/run ID, and necessary fixture details.
   Do not provide the plan, progress log, diff, source paths, or expected
   controls. After its first report, resume the same child by `sessionID` with
   the acceptance criteria. Rebuild and retest after changes that invalidate
   evidence. Use a fresh run for a new cold pass.
5. Triage findings: send in-scope fixes to the implementer; keep independent
   issues separate. Enable broader exploratory QA or independent issue filing
   only when requested. Use `repository_manager` as the sole GitHub writer for
    a run. Send the requested operation and its authorization, relevant issue
    IDs, observed evidence, and unanswered questions. Distinguish a
    user request for an individual issue from standing authorization to file
    independent QA findings; only the latter gets the automatic QA footer.
    Return findings without filing authority as candidates. Do not repeat a
    remote mutation after a partial failure without checking current state.
   Before every mutation, the manager must confirm it is covered by the
   handoff's authorization; pause and ask if the authority is unclear.
6. Run every required check and verification, and record what passed, failed, or
   could not be observed. Close the disposable instance gracefully, commit
   verified increments, and push the linked `issue/FW-<N>` branch. A failed or
   unavailable required check blocks the standing handoff; alternative evidence
   must satisfy that check, and any waiver needs an explicit decision outside the
   handoff. The handoff must not bypass a required check. Once the issue is
   completed and required verification has passed, send `repository_manager` the
   standing completion handoff to discover existing PRs by repository, head,
   base, and issue linkage across open (including draft), merged, and closed
   states before creating or retrying, then open or reuse the implementing PR,
   link the issue, and move it to **In review**. The manager reuses an open PR,
   adds a missing issue link to a draft without promoting it or moving the board,
   reports merged or closed PRs without reopening or duplicating them, and stops
   on ambiguous matches. It retries only missing steps after a partial failure,
   including reusing a PR created before a failed link step. The handoff never
   approves or merges: a human alone approves, and ad hoc PR creation outside it
   needs explicit user permission. Summarize the result with issue, PR, and
   branch links.
