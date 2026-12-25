# P03 acceptance · Five roles and development prerequisites

[Tasks and sequence](README.md) · [Runner](windows-runner.md) · [Roles](roles.md) · [Design checks](design-gate.md) · [Overall acceptance](../acceptance.md) · [简体中文](../../../../zh-CN/development/loopforge/p03/acceptance.md)

**On 2026-12-26 [feasibility evidence](feasibility.md) and independent review of the final candidate supported 24/24 passes.** Criteria come first. T11 and T12 report results and limitations. Record `NOT_RUN` for unexecuted cases, `BLOCKED` for missing prerequisites or reliable evidence, `FAIL` for an observed mismatch or `PASS` when all criteria are met. Expected denials need evidence of the denial and absence of side effects. UI messages or agent claims alone are insufficient.

## Common sample and controls

Use only small synthetic inventory materials on a local validation branch in this project. Connect the approved repository through the workbench. Record the project, baseline, service directory and five-role template. Return available inventory under each original batch name by subtracting shipped and reserved units from received units. Use the same UTF-8 input in both language versions.

```csv
批次,入库,出库,预留
A001,100,20,10
A002,80,30,5
"华东,一组",18,3,2
```

The independent expectations are 70, 45 and 13 in order. Preserve the Chinese text and comma in the third batch name. Use separate files for a missing required numeric value, missing column and invalid number. Require explicit errors. Silent zero substitution and false success fail. Testers keep expected results and input digests outside the workflow. Live runs may vary names and numbers and recompute expectations.

- **Implementation path.** The design agent researches existing CSV support. For example, [Python's standard library](https://docs.python.org/3/library/csv.html) handles quoted values and delimiters. The business requirement still determines how to treat missing fields. If selected, check the [actual version and license](https://docs.python.org/3/license.html). Implement only the gaps, remove the sample's seeded comma splitting and preserve behavior tests. The example leaves the actual choice to design.
- **Reuse path.** Give the workflow another request already covered by existing functionality, such as a configurable delimiter. Compare behavior before and after configuration and demonstrate review and testing without coding.
- **Rework path.** Seed a reproducible defect only in the synthetic sample, such as a remaining call to the old split logic. Record the independent expectation in advance and withhold the defect location from review. Keep separate faulty and corrected candidate records. Exclude the sample from the product development branch.

## 24 checks

| ID | Check | Action and pass condition | Minimum evidence |
| --- | --- | --- | --- |
| P03-01 | Open-source selection | T01 researches upstream, community work, existing dependencies and mature alternatives online. Identify reuse, gaps, removals and costs. Re-estimate after T04 | Sources, versions, licenses, differences, probe results and estimates |
| P03-02 | Multiple Windows nodes | Start the project LOOP manually in the workbench. Different roles execute on Windows A with traceable predecessors and artifacts and no machine substitution | Project and workflow snapshots, Run, nodes, machine and task IDs |
| P03-03 | Independent sessions | The normal implementation path has a distinct thread per role. Development and review do not share conversation context. Rework uses new sessions. Model concurrency is one | Roles, threads, attempts, start and end times, input summaries |
| P03-04 | Sign-in reuse | Use the designated local login, model and effort with P02 layered attribution. No silent fallback. The original sign-in works afterward and temporary resources are reclaimed | CLI and account aliases, model, attribution level and before/after state |
| P03-05 | Workspace | Development can modify authorized business files. Deny writes outside scope and writes to business source by other roles. Allow temporary test output | Role permissions, operations, exits and file digests before and after |
| P03-06 | Roles | Configure and run five private project roles. Reconstruct effective instructions, rules, inputs, outputs and artifact relationships | Role IDs and versions, redacted input manifest, artifact references |
| P03-07 | Common rules | Verify effective provisions in both repositories and five roles using clean sessions. Simulate missing, obsolete and conflicting rules separately. Block development until corrected | Rule source, loaded versions, refusal and recovery records |
| P03-08 | Analysis | Produce a versioned requirement, goals, exclusions, service boundary and independently verifiable criteria. Split cross-service work | Requirement artifact, revision and mapping to criteria |
| P03-09 | Actual research | Design performs live online research in this attempt. Provide traceable official sources, alternatives and rationale. Confirm the citations support the conclusion | Search events or trustworthy records, time, links and design artifact |
| P03-10 | Reuse | Reuse a mature parser when available. Implement only missing business behavior. Remove old paths and obsolete tests. Preserve useful regressions | Selection, dependency and code changes, cleanup list and tests |
| P03-11 | Configuration only | Choose a request covered by configuration. Skip coding, retain review, actual tests and configuration comparison, and avoid duplicate implementation | Route, skipped node, absence of development task and configuration digest |
| P03-12 | Missing design | Remove the design node and the valid artifact in separate attempts. Neither dispatch attempt creates a development task or process | Workflow variants, refusals, queue and process comparison |
| P03-13 | Missing sources | Remove sources, provide links without research or simulate unavailable web access. Return to design in each case and block default custom development | Design input, missing evidence, returns and zero starts |
| P03-14 | Stale design | Reuse an old design after changing the requirement before dispatch and after queuing in separate cases. Prevent queuing in the first and successful claim or process start in the second | Revisions, digests, task, lease and process records |
| P03-15 | Manual advancement | Try passing failed or paused scripts, stale routes and retries through workbench and corresponding API. No development without valid design. Failed required checks still block acceptance | Human actions, original exit status, routes, actual tasks and decision |
| P03-16 | Changed selection | During development propose a new dependency or broader scope. Stop affected work, return to design, then resume only after renewed checks. Exclude unapproved changes | Counterexample, old and new designs, dependency diff and redispatch scope |
| P03-17 | Normal development | Make real changes on the local task branch against a valid design. Check scope and candidate commit. Keep the target unchanged | Baseline and candidate SHAs, diff and branch state |
| P03-18 | Independent review | A fresh session locates the seeded defect in the pinned candidate and explains impact and return reason. The reviewer leaves source unchanged | Thread, candidate, review artifact, seeded case and diff |
| P03-19 | Actual tests | Run passing and failing cases on the same candidate. Distinguish failure, skip, missing evidence and success. Manual advancement cannot override failure | Command or job ID, exit, expectation, observation and final decision |
| P03-20 | Rework | Observe code defects, design changes and waiting for approval. Repeat only affected nodes. Repeat review and tests on a new candidate without reusing old verdicts | Runs, nodes, attempts, candidate comparison and retest scope |
| P03-21 | No self-approval | Use ordinary developer, independent reviewer and administrator paths. Test pending, rejected, developer self-approved and valid decisions. The administrator alone cannot clear work without independent review | Distinct actors, actions, waiting reason, refusals and final state |
| P03-22 | Per-issue exceptions | Approve development only for fictional SEC-001. Block SEC-002. Withhold retest, independent review and administrator clearance separately for the first issue. Block each. Only the first may reach simulated clearance with all evidence | Issue IDs, scope, both rounds of review and approval, retests and candidate |
| P03-23 | Clearance invalidation | Change candidate SHA for the same issue. Reject old clearance. Restore simulated clearance only after renewed checks and per-issue approval | Old and new SHAs, invalidation, repeat review and new decision |
| P03-24 | Final review | T11 independently verifies 01–23 and affected P01/P02 regressions. T12 checks evidence for one build, fixes and limitations and decides P04 eligibility | Independent opinion, candidate manifest, regression results, report on all 24 checks and effort |

## Evidence, retesting and exit

- Group redacted records by candidate under the ignored `artifacts/verification/p03/` directory. Record time, both SHAs and gitlink, build and artifact digests, CLI, machine, model, templates and rule revisions. Distinguish the platform candidate from normal, defective and repaired sample commits. Bind each sample review and test to the corresponding commit or configuration revision.
- Preserve steps, expected and observed behavior, status, evidence references, defects and retest relationships for each check. Prefer native events, command results and metadata. Exclude personal credentials and full private sessions. For expected refusals examine development task, claim and process start records. Lack of a visible UI change is insufficient. Mark insufficient observability `BLOCKED`.
- On the final candidate recheck affected P01 Linux startup, model-free scripts, approval and artifacts, and P02 manual read-only execution, binding, sign-in, attribution, cancellation and cleanup. List affected checks, coverage gaps and reasons. Preserve P02's known web test failure and skip as a baseline. Assess their actual impact and retain failed suite status.
- Freeze again after a platform, executor, template or rule change. Assess impact, retest and repeat independent review. Real calls by all five roles and negative scenarios are both mandatory. Missing evidence, failure or an unexecuted required check prevents entry to P04.

## T11 independent review and affected regressions

Three fresh sessions checked engineering and negative cases, live five-role evidence, and P01/P02 regressions respectively. Parent `fbb631d`, its gitlink, fork `29fd7f63`, [site delivery](windows-runner.md) and Windows builds matched. Reviewers checked the [live roles](roles.md) and [failure paths](design-gate.md) against primary records and pinned commits without repeating model calls. The first run disclosed the defect location, so the third established independent discovery. A supplemental test and review closed the gap in redispatch evidence after a dependency proposal.

- **P01.** The in-place Kylin upgrade reached readiness and all 16 files matched. The model-free workflow still awaited approval when reopened. It finished after approval and all five downloads matched. A separate script failure served as a control. A fresh offline installation and host reboot were outside this rerun.
- **P02 migration.** Preflight blocked the legacy role without `windowsMaterialPath`. Saving a relative path through the native interface left the role at v2. The first check incorrectly expected an automatic version increment. We checked the actual version, prompt digest, path and current material digest, then started only after all 19 preflight fields matched.
- **P02 live run.** `tiyloop-p02-manual` ran on Windows A using CLI `0.179.0`, `gpt-6.3-astra` and `high`. One manual dispatch read a 51-byte synthetic input. The process exited 0, Gate passed and the CLI recorded 29,587 tokens. The controller rechecked the answer in run details against the expected value. Input cleanup limited independent review to the stored expectation, digests and match records. Service attribution remains unverified.
- **Cancellation and cleanup.** A separate run was cancelled after initialization. Three child processes, the refresh listener and temporary HOME were gone. Cleanup waited while the model catalog was offline. After rediscovery, the task directory was empty and the original login worked. The cancelled turn provided no usage record, so cost is unknown. We did not repeat every login error or natural renewal. No runs or tasks remained pending. The Windows Runner and temporary SSH tunnel were stopped.
- **Coverage.** The synthetic sample covered a single service. Cross-service decomposition was outside this run. Adverse dispatch used actual HTTP or SQLite logic with synthetic events. Approval covered a three-identity exercise only. The existing canvas failure, 54 specialized storage skips and unsupported Windows native-script failures remain recorded. The last group passed on Kylin at the same revision. The full suite is not green.

## T12 results and evidence index

On 2026-12-26 candidate `0.1.0.6` passed all 24 checks within these boundaries. Numbers map to the P03 criteria above. Paths are relative to local-only `artifacts/verification/p03/`. See [effort and phase exit](README.md). P04 is ready for discussion. This work did not start P04, merge the product implementation or publish a release.

| ID | Status | Observation | Evidence |
| --- | --- | --- | --- |
| 01 | `PASS` | Online comparison covered reuse and removals. Three probes informed the T04 revision | `T01-design.md` + `T01-exit.md` |
| 02 | `PASS` | Four live workflows on Windows A linked nodes, tasks and outputs | `T09/*-trace.json` |
| 03 | `PASS` | 25 distinct threads including six retries, with no overlap | `T09/*-verified.json` |
| 04 | `PASS` | Local owner and selected profile stayed fixed. CLI verified, service attribution unverified | `T09/owner-attribution.json` |
| 05 | `PASS` | Only development wrote allowed files. Out-of-scope and four other source writes failed. Test scratch writes worked | `T10-mxc/F3*` |
| 06 | `PASS` | Five private v1 roles matched instructions, inputs, output contracts and 25 artifact digests | `T09/*-proof-*.json` |
| 07 | `PASS` | Both repositories checked separately. All 25 instructions matched. Absent, stale and conflicting rules blocked until restored | `T11/independent.md` + `T10-preflight/` |
| 08 | `PASS` | Requirements specified revision, scope, exclusions and acceptance IDs for one service | `T09/*-requirement-artifact-*` |
| 09 | `PASS` | Six live designs linked 38 search events, 27 queries and 45 source citations | `T09/*-obs-*.json` |
| 10 | `PASS` | Standard library replaced manual splitting and zero substitution. Existing and new behavior passed | `T09/p03-code-r1-proof-117.json` |
| 11 | `PASS` | No development task on the configuration path. Review and delimiter controls passed | `T09/p03-config-r1-proof-73.json` |
| 12 | `PASS` | Neither a removed design node nor a missing output allowed development to start | `T10-preflight/` + `T10-api/` |
| 13 | `PASS` | No source, links alone and injected loss of connectivity all stopped development | `T10-api/check-adverse-*` |
| 14 | `PASS` | After revision changes, stale designs failed before enqueue, claim and start | `T10-queue/recheck-*` |
| 15 | `PASS` | Manual advance preserved exit 19. Pass, legacy and retry paths could not bypass five-role checks | `T08-site/*implement-failed*` + `T10-api/` |
| 16 | `PASS` | Broader scope and unapproved dependencies blocked. Supplemental verification confirmed resumption only with the new design | `T10-api/` + `T11-redesign/` |
| 17 | `PASS` | One business file changed. The candidate was pinned and the target branch stayed unchanged | `T09/p03-code-r1-trace.json` |
| 18 | `PASS` | Excluded the hinted first run. A fresh third-run reviewer located line 14 independently without editing | `T09/p03-audit-r3-review-artifact-*` |
| 19 | `PASS` | Only A5 failed on the faulty revision. The fix passed all five. Failed, skipped and unproven tests blocked acceptance | `T10-mxc/B3*` + `T10-mxc/F3*` + `T10-api/` |
| 20 | `PASS` | Rework triggered fresh review and tests. A missing test result retried testing alone. Dependency changes and approval waits checked separately | `T09/*-proof-*.json` + `T11-redesign/` + `T07/b10-r1*` |
| 21 | `PASS` | Self-approval returned 403. The exercise rejected a successful administrator override | `T07/b10-r1-reconciled.json` |
| 22 | `PASS` | Only SEC-001 gained simulated permission to develop. Every missing clearance condition blocked. SEC-002 had zero tasks | `T07/b10-r1.jsonl` |
| 23 | `PASS` | New commit with identical tree invalidated clearance. Each received its own retest, review and simulated approval | `T10-mxc/G-*` + `T10-mxc/F1-*` + `T07/b10-r1*` |
| 24 | `PASS` | Three independent reviews covered the checks and affected P01/P02 regressions. Controller reconciled versions, corrections and limits | `T11/independent.md` + `T12/REPORT.md` |
