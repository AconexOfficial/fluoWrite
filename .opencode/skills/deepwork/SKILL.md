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
5. Triage findings: record each finding's disposition in the existing
   `.slim/deepwork/<issue-or-slug>.md` work log as fix in scope, link to
   existing work, file a new issue, defer, or dismiss; give a rationale for
   defer or dismiss. Send in-scope fixes to the implementer. Retain findings
   without filing authority as candidates in the work log. For findings with
   plausible but weak evidence, request a targeted follow-up before finalizing
   the disposition when practical. When standing authorization to file
   independent QA findings exists, delegate or prepare work on independent,
   well-evidenced findings in parallel without per-issue confirmation. Enable
   broader exploratory QA or new filing authority only when requested. Use
   `repository_manager` as the sole GitHub writer for the run; send the filing
   request, its authorization, relevant issue IDs, observed evidence, and
   unanswered questions in one batch. The manager processes the batch
   sequentially: for each finding it performs the final duplicate check across
   open and closed issues, returns any matching issue instead of filing, and
   otherwise allocates a fresh FW number. It verifies each creation before
   continuing and rechecks an uncertain result before retrying or allocating
   another number. The manager returns a link per finding; log each returned
   link in the work log. Distinguish a user request for an individual issue
   from standing authorization to file independent QA findings; only the latter
   gets the automatic QA footer. Before every mutation, the manager must
   confirm it is covered by the handoff's authorization; pause and ask if the
   authority is unclear. Do not repeat a remote mutation after a partial
   failure without checking current state.
6. Run `node scripts/verify.mjs` for full repository verification: all six
   checks, live output, and a pass/fail/blocked summary. Use targeted commands
   only while iterating; a blocked Windows Docker race check is not a pass.
   See the Commands section in `AGENTS.md` for prerequisites, including the
   ignored `frontend/dist` build output, which the verifier does not generate.
   Native/manual QA remains separate. Record what passed, failed, or could not
   be observed. Close the disposable instance gracefully, commit verified
   increments, and push the linked `issue/FW-<N>` branch. A failed or
   unavailable required check blocks the standing handoff; alternative evidence
   must satisfy that check, and any waiver needs an explicit decision outside the
   handoff. The handoff must not bypass a required check. Once the issue is
   completed and required verification has passed, send `repository_manager` the
   standing completion handoff to discover existing PRs by repository, head,
   base, and issue linkage across open (including draft), merged, and closed
   states before creating or retrying. A merged or closed-unmerged implementing
   PR stops the handoff before any mutation, including the issue body update; it
   is not reopened or duplicated. After readiness passes, the manager updates
   the issue **Verification** section with automated and manual results and
   relevant context, ticks only evidenced existing acceptance criteria, and
   preserves pending checks and unrelated issue content per
   `docs/agent/ISSUE_STRUCTURE.md`. It verifies the saved issue body before
   opening or reusing the PR; existing PRs are reused only after that
   verification, and a failed or unverified update stops later mutations until
   rechecked. The manager then opens or reuses the implementing PR, links the
   issue, and moves it to **In review**. It retries only missing steps after a
   partial failure, idempotently without duplicating Verification entries or
   re-ticking criteria. If PR creation succeeded but linking failed, it reuses
   that PR only after the saved body update is verified, adds the link, and
   continues. The manager adds a missing issue link to a draft without promoting
   it or moving the board, and stops on ambiguous matches.
   The handoff never approves or merges: a human alone approves, and ad hoc PR
   creation outside it needs explicit user permission. Summarize the result with
   issue, PR, and branch links.
