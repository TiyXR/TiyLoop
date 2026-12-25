# Design prerequisites and rule enforcement

[P03 plan](README.md) · [Roles](roles.md) · [24 checks](acceptance.md) · [Shared rules](../../../agents/service-scope.md) · [简体中文](../../../../zh-CN/development/loopforge/p03/design-gate.md)

**Development cannot start without a valid design.** Ordinary designs require no individual administrator signature. The controller decides dispatch using the latest requirement, validated design artifact and actual run records. A developer's claim, a model's `pass`, successful script status or manual action is insufficient on its own.

## T06 implementation and evidence limits

- **Workflow.** Save a draft and publish it through the existing HTTP API. The requirements node supplies the current brief in `NodePrompt`, including the common rule's `ruleId`, `ruleVersion` and `ruleSha256`. The five private project roles share that single rule. Every invocation carries the original brief. Requirements and design must repeat `goal` verbatim. The design condition is `/decision` equal to `implement`. Only verified `reuse` or `configure` decisions may take the default review edge. Review joins on `none_failed_min_one_success`, followed by testing.
- **Execution.** The first version in fork commit `b6995d7e` assumed one process exit. Independent review found separate start and finish events for the isolation probe and model, and a change to the run snapshot's attempt budget on manual retry. Commit `995b9f9b` checks both processes and their exit results separately. Search times come from the same machine and must fall inside the model process lifetime. A budget increase must match a retry event and an actual attempt on that node. Freezing a new task cannot replace the brief, rule text, model or effort.
- **Versions.** `0.13.11` pairs with `windows_codex_loop_v2`. Each node attempt gets a separate working directory and returns one business artifact and a Gate. Keep the single-node `0.13.10` regression. Older machines cannot claim role tasks.

**Queue.** Fork commits `06ccaed2` and `11318128` recheck on enqueue, claim and first start. They reuse [GORM transaction row locks](https://gorm.io/docs/advanced_query.html) and the existing task records. Deduplicate by run, node and attempt. Read original events by task ID. An old workflow lease generation, expired task, unconfirmed exit or late success after cancellation cannot authorize further execution. Rechecking at start catches changes during workspace preparation. Verify concurrent behavior under [InnoDB consistent reads](https://dev.mysql.com/doc/refman/8.4/en/innodb-consistent-read.html) on site.

**Stage results.** On `11318128`, all five roles passed HTTP save, publication and readback. The SQLite repository suite had 460 passing top-level tests and 54 skipped dedicated MySQL tests. The 48 negative cases covered 16 changes at three checkpoints. Additional tests covered 201 unrelated tasks, ID replacement, takeover, lease renewal boundaries and manual retry. Controlled time simulated lock waits. The 58 targeted tests, separately enabled owner catalog discovery, Gate package, event batch transfer, static checks and builds for both platforms passed. Counts overlap. Evidence under `artifacts/verification/p03/` is in `T06a/`, `T06b/`, `T06-api/` and `T06-runtime/`. Process and role results were synthetic. T08 still needs to connect the actual machine and platform entry points and verify site records. No further final-candidate checks passed at this stage.

## Contents of a valid design

The design agent checks the product, configuration, existing dependencies and standard library first, then assesses mature open-source products, frameworks and libraries in that order. Research every feature online, including small changes. Check official behavior even for direct reuse. Record the time, tool actions or traceable search records, sources consulted and conclusions. Return to design for missing evidence when online verification is unavailable. Searches have no timing or frequency restrictions. Use only public queries.

The table specifies the minimum business content of `design.json`. T05 may map this to existing role and artifact fields. Obtain task and run identifiers from platform records where available. A short task-card entry for a small change must still convey this information.

| Content | Minimum record |
| --- | --- |
| Active inputs | Requirement ID and revision, expected behavior, acceptance IDs, repository, base SHA, service, rule revision and role version |
| Coverage and choice | Existing coverage, alternatives and trade-offs. Select exactly one of `reuse` for direct reuse, `configure` for configuration only or `implement` when coding is necessary |
| Sources and fit | Reference to actual research evidence, official documentation or repository links, verified version, maintenance, license, platform compatibility, cost and limitations |
| Implementation boundary | Approved modules, files, interfaces, tests and dependency additions or removals. Explain the remaining custom work. Limit it to missing business behavior, necessary integration and TiyLoop UI |
| Removals and retention | Old code, entry points, dependencies, settings and obsolete tests to remove. Identify behavior tests to preserve. Explicitly record when nothing needs replacing |
| Verification and exceptions | Normal, boundary, failure and regression checks, risks, rollback and security exception issue IDs. Read approval state from existing decision records |

**Validation options.** Start with LoopForge artifact declarations and required fields. Measure existing routing coverage. If structural validation is missing, evaluate the [Go JSON Schema library](https://github.com/santhosh-tekuri/jsonschema) first ([v6.0.3](https://pkg.go.dev/github.com/santhosh-tekuri/jsonschema/v6@v6.0.3), Apache-2.0, Draft 2020-12). It remains a candidate and has not been added. Structural checks cover types, required fields and conditional constraints. Design and independent review must judge whether the evidence supports the choice and whether cleanup is complete.

## Three enforcement points

| Point | Check and action | Required counterexample |
| --- | --- | --- |
| 1. LOOP dependencies and branches | Check between design and development. Require exactly one valid route. Only `implement` may enter development. Other routes pin existing capability or configuration and continue through review and testing. Stop on missing, conflicting or unknown choices | Development stays blocked if design is removed, the route is missing or the default is misconfigured |
| 2. Active design artifact | Retrieve the artifact and sources from the current valid design attempt. Check the table above, research records and requirement revision. Record artifact ID and digest. Exclude artifacts superseded by rework or belonging to another task | Empty links, links without actual research, wrong baseline, outdated revision or revoked artifact all return to design |
| 3. Dispatch and claim | Before creating or dispatching a development task, check current platform revisions, rules, design digest, service, permitted dependencies, exception approvals and active attempts. Recheck versions and execution identity at claim. Stop stale work. Apply the same checks to retry, resume and manual advancement | Invalidation before dispatch creates no new development task. A change while queued allows no valid claim or development process. Reconcile an unresolved attempt first |

Use [existing conditional routing](https://github.com/Tencent/LoopForge/blob/v0.4.6/docs/sop-conditional-routing.md) first. Generate a route in a run-scoped check to avoid ambiguous repository script outputs. Select development only after every check completes. Never make development a default or unconditional successor. Verify skipped branches when reuse and implementation rejoin. Require both review and tests. T04, T06 and T10 must exercise the configuration and counterexamples.

**Manual advancement.** The [run API](https://github.com/Tencent/LoopForge/blob/v0.4.6/docs/api/orchestration.md) allows `/pass` for some failed scripts. The [pinned implementation](https://github.com/TiyXR/LoopForge/blob/b9d34b996396cbbb52f75405a8649d97436c4d59/internal/engine/run_ops.go#L241-L325) rejects a conditional node without a route decision. Test absent and stale routes, passing after pause or failure, and retries separately. Retain original exit status, manual action and final decision. If configuration still permits bypass, capture the minimal counterexample, add the missing business check at the existing dispatch point and retest. Avoid hiding controls or creating a separate rule management system.

## Ownership of rules

| Constraint | Enforcement | Evidence |
| --- | --- | --- |
| Open-source reuse, responsibilities, quality and cleanup | Parent and fork `AGENTS.md`, project Rules, design and independent review | Effective instructions, research records, actual diff and review |
| Revisions, scope, dependencies and clearance | Workflow conditions, design artifacts and necessary business checks | Current revision, artifact digest, actual dependency and candidate comparison, reasons for refusal |
| Writes, identity and isolation | Existing Git, Runner, official sandbox and platform account permissions | Identity, permissions, allowed and denied operations and file digests |
| Serious security exceptions and product direction | Existing issues and human approval nodes | Specific issue, reviewer, approver, timestamp, scope and candidate |

The shared rule source is parent commit `b241670721d1fba6b93ef5eabba56883e27e344f`. Follow [rule synchronization](../fork.md). Verify active common provisions and versions in the parent, fork and all five templates while preserving repository-specific engineering conventions. Use clean sessions for both repositories and templates on first integration, rule changes and upstream merges. Correct missing, stale or conflicting instructions and retest before resuming. P04 covers deeper tests of filtering, user corrections and recovery from drift.

When a technology choice or scope changes during implementation, stop affected work immediately and return the counterexample. Compare actual files and dependencies with approved changes and removals at commit and review. Unapproved changes block acceptance. Manual advancement leaves real failed test and CI results unchanged.

## Approval in a single-operator environment

The user retains the administrator identity. Use separate ordinary developer and reviewer test identities. Record actual actors and roles. Verify platform accounts, model login and independent sessions separately. A single operator can exercise the workflow using test identities. This cannot establish that multiple humans reviewed a change. [Existing approval checks](https://github.com/TiyXR/LoopForge/blob/b9d34b996396cbbb52f75405a8649d97436c4d59/internal/httpapi/project_write_access.go#L243-L260) allow administrators in some cases. Test named approvers, self-approval and administrator paths. General admin privileges cannot replace independent review.

1. **Before development.** Use infrastructure or mature components first. Adjust requirements where appropriate. Only for a serious unresolved issue, record impact, evidence, gaps, minimal change, retest and rollback. Require independent review and the user's explicit administrator approval of that issue's development scope before work starts. Review any scope expansion again.
2. **Before clearance.** Match the issue, scope, actual candidate SHA, retest and independent review. Require explicit administrator clearance per issue and candidate before merging or enabling. A candidate change invalidates prior clearance. Repeat the relevant review, retest and approval.
3. **P03 exercise.** Use fictional `SEC-001` and `SEC-002`. Review and approve development only for the first. Verify the second remains blocked. Omit retest, independent review and clearance one at a time and deny each attempt. With all evidence, only the original candidate for the first issue can reach simulated clearance. Change the commit and confirm invalidation. Do not implement real security code or perform a real release.

Pending or rejected decisions, developer self-approval, failed retests and uncertain evidence block clearance. Simulated approvals apply only to the exercise. No exception approval authorizes pushing, publishing or customer installation.

## T07 site exercise

On 2026-12-26 the Kylin P02 development stack `0.1.0.5` used project `welcome` and workflow `p03-approval-b07-r1`. Both local issues had automatic dispatch disabled and no repository. The workflow contained only two sequential human gates. Developer, independent reviewer and administrator used three separate [Playwright 1.56.1](https://github.com/microsoft/playwright/releases/tag/v1.56.1) [browser contexts](https://playwright.dev/docs/api/class-apirequestcontext), reusing the existing [Apache-2.0](https://github.com/microsoft/playwright/blob/v1.56.1/LICENSE) tool. Each session checked the current identity, designated user, attempt, response, approval record and artifact. The same identity updated the issue and read back the actor recorded by the server. That update corroborates the session but cannot establish the approver on its own. All 14 [EventSource](https://developer.mozilla.org/en-US/docs/Web/API/EventSource) notifications were reconciled with platform run details.

| Exercise | Observed result |
| --- | --- |
| Self-approval and substitution | Developer self-approval returned HTTP 403. The administrator could act in place of the reviewer and then approve the second node, both with HTTP 200. The native workflow succeeded but the actor check denied simulated development |
| Rejection and individual approval | The administrator rejected the first review. Each node ran a second attempt. Only `SEC-001` qualified for simulated development after the designated actors completed both steps. A changed scope and `SEC-002` could not reuse the decision. The second issue had only its creation record |
| Missing evidence | Withholding development approval, retest, independent review or administrator clearance separately blocked simulated clearance. A failed test exit also blocked it |
| Candidate replacement | Only `contracts/loopforge/roles/` supplied exercise material. Parent commits `7c80060` and `09a4d67` had the same subtree. Changing commits invalidated old clearance. The new candidate needed another run of the 5 contract tests, independent review and a fresh pair of approval actions |

Four runs recorded 11 platform actions. The exercise rejected 25 decisions and allowed 3, one simulated development and one simulated clearance per candidate. The Runner task count stayed at 10. Both ordinary accounts were disabled. After a login rate limit, the exercise waited for the window to end and kept platform limits intact. Accounts, issues and evidence stay local. See `artifacts/verification/p03/T07/` for `b07-r1.jsonl`, `b07-r1-reconciled.json` and the candidate records.

**Limits.** One operator used three test identities. None of the four native runs had an automatic downstream action. Only the local exercise verifier could produce simulated outcomes. The platform still permits administrator substitution. Real exceptions continue to block dispatch. No actual clearance was granted. Repeat on the final build in T10 before claiming P03-21–23.

## T10 negative cases and recovery on the final candidate

These results apply to `0.1.0.6` and fork `29fd7f63`. Evidence paths are relative to local `artifacts/verification/p03/`. Each layer has its own verdict.

### Design, dispatch and retry

- **Rule loading.** Two fresh sessions checked the relevant parent and fork files separately. The fork session read its root instructions explicitly. This establishes the checks performed, without assuming automatic loading in every client. Using shared rules at `b2416707` and the five role configurations, we recomputed `instructionsSHA256` and matched all 25 live executions. Missing, stale and conflicting rules each blocked progress. Restoring each allowed preflight and claim. See `T11/independent.md`.
- **Real entry points with synthetic inputs.** A Go test overlay loaded the assembled configuration through actual HTTP and SQLite logic with simulated Runner and model events. Implementation, configuration, reuse and 15 negative cases in `T10-api/check-adverse-*.log` matched expectations. Cases covered absent outputs, missing sources or searches, injected offline status, changed revision, increased scope, dependencies, extra paths, stale review and failed, skipped or unproven tests. The ordinary `/pass` and `/retry` routes returned 409 for the five-role flow.
- **Changes after a check.** Five additional cases passed in `T10-preflight/`. Republishing a four-node graph without design, setting nonempty `exceptionIds` or changing the rules invalidated prior preflight. Starts returned 409 with zero new tasks. In `T10-queue/`, 30 changes including stale revisions, legacy routes and invalid manual decisions were introduced before enqueue, claim and start. All 90 attempts prevented execution. We verified no new task, no valid claim or a refused start at the respective boundaries, with no valid lease left. MySQL concurrent lock waits remain untested.
- **Supplement.** T11 found evidence of reuse after return but no proof of a second development dispatch. In `T11-redesign/` the same harness introduced `csv-extra` during development. No candidate was produced. Stale requests failed. After the owner returned the work to design, the new design rejected that dependency and the digest changed from `dbd5f7cd` to `05174b01`. Development resumed only with the second design. Attempts were `1/2/2/1/1`. Independent review confirmed coverage.

### Site runs and native tests

- **Manual advance.** The ordinary Kylin script `p03-a-implement-failed` exited 19. The workbench showed success after a manual pass and approval. Both `process.finished` and the error marker preserved the exit code. The check remained failed. This control had no downstream five-role development step. See `T08-site/`.
- **Host execution.** Under the official Windows sandbox, `T10-mxc/` verified in-scope development writes, rejection of out-of-scope writes and source writes by the other four roles, and allowed temporary test output. Live review had stopped the faulty candidate. Running the same host test entry separately on `ed3c48de` and `aef5c7f0` yielded only A5 failing with exit 1 and all five passing with exit 0 respectively. Neither control invoked a model.
- **Execution environment.** The Windows run in `T10-api/controls-*.log` passed 26 top-level tests and failed four that require a native script sandbox. We cross-compiled two test binaries from the same clean revision, checked their digests and ran them in the Kylin project directory. Engine 6/6 and HTTP 7/7 passed in `T10-linux/`, including those four. Temporary binaries were removed. The original Windows failures remain recorded.

### Per-issue approval exercise

We repeated four two-stage manual workflows on the final build. One operator used three separate platform identities. Eleven actions matched 14 events. Developer self-approval returned 403. An administrator override could return 200 on the platform. The exercise checker rejected it for lack of independent review. A separate administrator rejection retried only that stage.

`T07/b10-r1*` records 25 simulated denials and three simulated approvals. Only `SEC-001` received simulated permission to develop. Candidates `198d239b` and `93815a9f` shared tree `1bf88c56`. Changing commits invalidated the previous clearance. Each received simulated clearance only after its own actual retest, independent review and administrator confirmation. `SEC-002` never started. Runner task counts stayed at 40. Both non-admin test accounts were disabled. Real exceptions remain blocked. The exercise introduced no custom security mechanism and granted no actual clearance.
