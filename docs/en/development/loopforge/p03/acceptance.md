# P03 acceptance · Five roles and development prerequisites

[Tasks and sequence](README.md) · [Runner](windows-runner.md) · [Roles](roles.md) · [Design checks](design-gate.md) · [Overall acceptance](../acceptance.md) · [简体中文](../../../../zh-CN/development/loopforge/p03/acceptance.md)

**[Feasibility evidence](feasibility.md) supports `PASS` for P03-01. P03-02 through P03-24 are `NOT_RUN` on the final candidate.** This page specifies how to verify them. Record `NOT_RUN` for unexecuted cases, `BLOCKED` for missing prerequisites or reliable evidence, `FAIL` for an observed mismatch or `PASS` when all criteria are met. Expected denials need evidence of the denial and absence of side effects. UI messages or agent claims alone are insufficient.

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
