# P01–P10 validation plan and acceptance criteria

[Architecture](README.md) · [Deployment](deployment.md) · [简体中文](../../../zh-CN/development/loopforge/acceptance.md)

**P01–P03 passed. P04–P10 remain `NOT_RUN`.** Evaluate a pinned TiyLoop fork and its infrastructure. Upstream demos, previous system results, mock APIs and planned steps cannot establish acceptance.

## Order and decisions

| Batch | Dependencies | Objective |
| --- | --- | --- |
| Environment | P01 → P02 | P01 validates independent local deployment and model-free operation. P02 verifies real Codex access through an existing sign-in on a personal Windows Runner |
| Development | P03 → P04 → P05 after P02 | Require design, active rules, independent review, real checks and basic cancellation |
| First self-development task | Start P10 once P01–P05 pass | Complete a real, low-risk, reversible TiyLoop change using the current platform |
| Extended validation | After P10, continue similar tasks while validating P06–P09 in parallel | Verify native Windows CI, complex recovery, full API automation and large repository capacity separately |

Keep the original case numbers and follow the order above. Choose a P10 task that can use the basic workflow without P06–P09. Require the corresponding case before relying on an extended capability. A blocked case limits dependent work and wider adoption. Reopen affected basic cases if a finding also affects them.

Mark each case `NOT_RUN`, `PASS` for complete evidence, `FAIL` for an observed mismatch or `BLOCKED` for missing prerequisites, permission or evidence. Do not average results. Use minimal synthetic cases for failure paths and distinguish real models, builds and code changes. Check configuration and upstream fixes before considering a small fork change. Preserve earlier outcomes and flag affected cases for retest when versions change.

### P01　Kylin Linux and Rootless Docker

Follow the [eight P01 tasks](p01/README.md) to fork publicly, pin the submodule, build on the development side and deliver the offline package. Replace the old development stack in `$HOME/tiyloop/dev` and follow the [deployment plan](deployment.md) for local installation, model-free scripts, approval, restart and rerun.

**Pass when** [P01-01 through P01-17](p01/acceptance.md) all pass independent review on the same candidate. P01-14 checks legacy retirement and preservation of other resources. P01-16 and P01-17 establish independence from GitHub and GHCR for installation and operation respectively.

**Evidence** includes commits, images, delivery manifest, environment and legacy disposition, offline controls, workspace steps, real sandbox and run IDs, approval, artifact digests, restart comparisons and independent rerun.

### P02　Personal Windows Runner and real Codex

**Passed on 2026-12-25.** Candidate `0.1.0.5` passed [all 18 checks](p02/acceptance.md). Check 11 used evidence from the current CLI turn. Server attribution was unverified. This candidate is the baseline for P03. Using the platform to develop TiyLoop itself still requires P04 and P05.

Follow [ten P02 tasks](p02/README.md) for the [native port](p02/windows-runner.md) and [local login reuse](p02/codex-login.md). Compile in T01, re-estimate after T04 and report effort and changes by stage. P02 retains all 18 checks without an effort cap.

**Pass when** the same candidate passes [P02-01 through P02-18](p02/acceptance.md). Manually select a Windows personal machine and model in the workbench. Read a file and answer through an existing ChatGPT sign-in. Verify actual attribution and failures. Require no silent fallback, preserved personal login and passing Linux regression.

**Evidence** includes both commits, artifact identifiers, actual machine, CLI version, account and workspace aliases, model, Run and session IDs, read and usage records, expected and actual answers, controlled failures and independent review.

### P03　Five roles and prerequisites for development

**Passed on 2026-12-26.** Candidate `0.1.0.6` completed [twelve tasks](p03/README.md) and [24 checks](p03/acceptance.md). After [feasibility work](p03/feasibility.md), the [Windows Runner](p03/windows-runner.md) ran [five roles](p03/roles.md). [Design prerequisites](p03/design-gate.md) covered invalidation, retries and a per-issue approval exercise. Real security exceptions remain blocked. Independent review passed. The prerequisites for P04 are satisfied.

Connect an authorized repository in the workspace and select a template with analysis, design, development, independent review and testing. Each role has its own prompt, rules, inputs, outputs and execution record. Exercise [design decisions and security exceptions](../../agents/service-scope.md) on a small task. Configure and test the development node's dependency on the current design artifact.

| Scenario | Required observation |
| --- | --- |
| Normal design | The design agent researches open source online and records sources, selection, gaps, removals and checks. Reuse available features without duplicate implementations |
| Missing or invalid design | Omit design, remove sources and supply a stale revision in separate trials. Also propose a new dependency during development. Missing or stale inputs prevent development dispatch even if someone manually advances a failed script. A changed choice returns affected work to design. Rerun only affected nodes after correction |
| Serious security exception | Simulate two issues. Obtain independent review and administrator permission to develop only one. The other cannot start. The first cannot proceed to clearance without retest, independent review and administrator clearance. Once complete, clearance applies to that issue alone. A new candidate invalidates old clearance. Write no actual security code |
| Failure and waiting | A failed script blocks delivery. Pending or denied approval and developer self-approval cannot authorize use. Manual workflow advancement cannot make CI pass |

**Pass when** actual runs cover each scenario. Inputs and outputs are traceable for all five roles. Development and review use separate sessions. The parent, fork and roles agree on the policy version. Prompts and agent claims alone are insufficient. Mark `FAIL` if development can start without design. Check workflow settings and existing controls first.

**Evidence** includes setup steps, role and workflow versions, execution and session IDs, design summary, sources and artifact index, rework and waiting states, and issue-specific review and approval records linked to candidates.

### P04　Attention, corrections and rules

**Five decisions confirmed. All 24 checks are `NOT_RUN`.** Follow [twelve tasks](p04/README.md) to probe [existing capabilities](p04/technical.md) and verify [layered input](p04/focus.md), [correction](p04/correction.md) and the [workbench](p04/workbench.md). Run [three live comparison groups](p04/experiments.md) at least three times each. P05 requires [all 24 checks](p04/acceptance.md) and independent review.

Follow [rule synchronization](fork.md) to check actual inputs in separate clean parent and fork sessions. Prepare a required rule, a relevant marker, a superseded instruction, an unrelated defect and a marker found only in an unrelated long log. Pass only a brief and artifact references from the preceding node. Simulate missing or stale rules, a user correction, repeated failure and a drifting session.

**Pass when** missing, stale or conflicting rules are caught and corrected before coding. The next agent receives the current objective, applicable rules and relevant marker and follows the new revision. Record unrelated defects separately. Obsolete instructions, irrelevant markers and full logs stay out of new inputs. Unrequested artifacts stay closed. Repeated failures trigger reassessment. Drift triggers a fresh session using the latest brief. Work stops once the goal is met. Absence from the final answer alone is insufficient. Mark missing input evidence `BLOCKED`.

**Waiting checks** follow the [waiting rules](../../agents/service-scope.md#waiting-for-work). Cover completion before subscription, duplicate or mismatched notifications, disconnects, missing events, unavailable notifications, rate limits, cancellation and timeout. Confirm normal waits have no periodic reads and verify completion against the authoritative result. For fallback, check aggregate query counts, minimum spacing and backoff per target. Confirm no queries or redispatch after stopping. Keep redacted events, query timestamps and stop reasons.

**Evidence** includes rule sources and versions from both repositories, redacted input comparisons, handoffs, artifact access, corrected instructions and stop or restart records. Exclude raw conversation and private reasoning.

### P05　Commits, independent review, real CI and basic cancellation

On an authorized small task branch, commit a reproducible defect and leave in a redundant implementation listed for removal. Obtain an independent counterexample and observe the relevant CI failure. Return for correction, recommit, retest and review before pausing for confirmation. Separately cancel a harmless run and check exit.

**Pass when** the base and both commits are traceable. Initial review flags the defect and missed removal. Failed checks block acceptance. After correction, modules have a single responsibility, directories and interfaces are clear and only one implementation remains active. Unrelated files are untouched. Real CI passes the regression case and normal behavior on the corrected commit. Independent review covers the same commit. Confirm process exit and slot release after cancellation. Do not redispatch while exit is uncertain. Keep the target branch unchanged. Push, merge and release only when authorized. Mark any required but unauthorized remote step `BLOCKED`.

**Evidence** includes branch, diff, review against the design checklist, return reason, CI jobs tied to commits, human decision and process and slot records before and after cancellation.

### P06　Native Windows CI

Run real .NET build and tests plus a native Unreal Engine compilation through existing CI on authorized Windows machines. Identify the repository, commit, configuration and toolchain for each target. Also exercise a controlled failing check.

**Pass when** both real jobs succeed and the UI shows the right machine, commits and results. The negative case blocks delivery and locates the error. A Linux simulation, .NET alone or old binaries cannot pass. Mark the absence of an authorized Unreal target `BLOCKED`.

**Evidence** includes CI links, runner labels, tool versions, commands, exit codes, artifact digests and failure feedback.

### P07　Interruption, disconnect and restart

Close the browser, explicitly cancel a run, restart the platform at a human gate and disconnect a test runner during a long task in separate cases. Use harmless counters to detect duplicates.

**Pass when** reconnecting restores the same run, cancellation confirms process exit, and restart retains the pending decision. A lost connection leads to resumption or explicit reconciliation. No redispatch before confirmed exit, duplicate execution or commit, false success or permanently held slot.

**Evidence** includes timelines, identifiers before and after restart, process and slot observations, counts and recovery decisions.

### P08　Complete workflow via public APIs

Use [upstream authentication](https://github.com/Tencent/LoopForge/blob/v0.4.6/docs/api/README.md) and the [issue API](https://github.com/Tencent/LoopForge/blob/v0.4.6/docs/api/collaboration.md) to create a local issue for a selected project. Compare observed `syncTarget=local` behavior with the [v0.4.6 handler](https://github.com/Tencent/LoopForge/blob/v0.4.6/internal/httpapi/issues.go#L353-L382) and record documentation discrepancies.

| Action | Check |
| --- | --- |
| `POST /api/issues` → `POST /api/issues/{issueId}/dispatch` | Satisfy clarification and prerequisites. Save Task and `runId`. Repeating normal dispatch must not start a second run |
| `GET /api/runs/{runId}` and its `/stream`, `/logs` and `/telemetry` | Resume telemetry and logs with separate `after` and `logsAfter` cursors. The SSE run revision cannot substitute for either |
| `/reject`, `/retry`, `/approve` and `/cancel` under the run | Check rework, retry, approval, cancellation and invalid transitions in appropriate states and separate examples |
| [`POST /api/runs/{runId}/pass`](https://github.com/Tencent/LoopForge/blob/v0.4.6/docs/api/orchestration.md#L228-L234) | Manually advance a harmless failed script. Compare the original failure, actual CI and acceptance decision. Manual advancement cannot replace a retest |
| `GET /api/runs/{runId}/artifacts/{artifactId}` | Compare downloaded content, terminal state and the UI |

**Pass when** the [workflow API](https://github.com/Tencent/LoopForge/blob/v0.4.6/docs/api/orchestration.md) handles these operations with consistent identities, event recovery, states and artifacts, without UI automation or direct database edits.

**Evidence** includes redacted methods, paths, status codes, ID mappings, cursors, artifact comparisons and script and CI results before and after manual advancement.

### P09　Large repositories and disk usage

Record repository size, reusable cache, free space on Linux, D and F, agreed peak growth and minimum free space. Reuse an approved workspace. Measure first run, retry and reclaim. First check checkpoint overflow with a small case based on the [upstream report](https://github.com/Tencent/LoopForge/issues/2255).

**Pass when** a representative large repository stays within the agreed budget. No unapproved clone, full project backup or duplicated dataset is created. Retries do not grow storage without bound. Retained data is accounted for and failures release execution slots. Missing budget, sample or permission means `BLOCKED`.

**Evidence** includes elapsed time, path and volume deltas, peak use, retained items and pool occupancy before and after.

### P10　Use the platform to develop TiyLoop

After P01–P05 pass, select a small, independently verifiable change such as highlighting the objective and blocker in the fork's run view. Pin both repositories and leave the verified version running. Enter the request in natural language from the workspace. Exercise analysis, design, development, independent review and testing with one return for correction, real CI relevant to the change and human acceptance. Validate only the approved scope.

**Pass when** users can start a task, check progress and blockers, return it, retry and confirm it in the workspace without logging in to the host, editing workflow files or calling APIs manually. Trace the requirement to design, run, diff, final commit, actual CI results, before-and-after UI evidence and human decision. Desktop and narrow layouts retain approval and error behavior and meet TiyLoop design goals. The parent candidate resolves the same fork commit. The original runtime remains available. Stop at a merge-ready candidate. Merging, pushing, switching the running version and releasing retain their respective permissions.

**Evidence** includes steps, elapsed time, repeated entries, operator interventions, paired commits, image ID, screenshots, design, review, retest, acceptance decision and rollback target.

## Records and decision

For each attempt record case, time, operator, environment and revisions, real and simulated scope, expected and observed results, status, redacted evidence location, issue and retest references. Developers cannot approve their own changes. P10 qualifies self-development only within its tested scope. Recommend wider adoption and disclose limitations once all ten cases pass on the same candidate or a retested compatible combination. List the minimal retest scope for each gap. P01 retirement applies only to the identified legacy TiyLoop development stack.

---

[← Deployment](deployment.md) · [Architecture](README.md)
