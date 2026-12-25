# P01–P10 validation plan and acceptance criteria

[Architecture](README.md) · [Deployment](deployment.md) · [简体中文](../../../zh-CN/development/loopforge/acceptance.md)

**All ten cases are `NOT_RUN`.** Evaluate a pinned TiyLoop fork and its infrastructure. Upstream demos, previous system results, mock APIs and planned steps cannot establish acceptance. Execution starts separately.

## Order and decisions

| Batch | Dependencies | Objective |
| --- | --- | --- |
| Environment | P01 → P02 | Run the fork on the actual host and call Codex with the intended account |
| Development | P03 → P04 → P05 after P02 | Separate roles, focus the handoff and return a change for correction |
| Integration | P06 after P05. P07 and P08 independently use P01 and P03. P09 starts after P01 records the baseline, with a budget before scale-up | Native builds, recovery, API and storage |
| Self-development | P10 after P01–P09 pass | Deliver one real TiyLoop change through the system |

Mark each case `NOT_RUN`, `PASS` for complete evidence, `FAIL` for an observed mismatch or `BLOCKED` for missing prerequisites, permission or evidence. Do not average results. Use minimal synthetic cases for failure paths and distinguish real models, builds and code changes. Check configuration and upstream fixes before considering a small fork change. Preserve earlier outcomes and flag affected cases for retest when versions change.

### P01　Kylin Linux and Rootless Docker

Record the [deployment baseline](deployment.md) and start the fork with its own database. Sign in over the tunnel. Run the model-free script and human approval example. Approve it, stop and restart.

**Pass when** the parent pointer, fork commit and image agree. The platform is ready, migration succeeds and a sandbox creates an artifact. The gate waits for approval. The same run and result survive restart. Existing resources are unchanged.

**Evidence** includes versions, image identities, Rootless status, services, ports, health response, run ID and artifact digest after restart.

### P02　Real Codex login and call

Select account login on a supported connected machine. Run a real task reading fictional input with a checkable answer. Use an unconfigured test environment for the negative case. Preserve the operator's personal login.

**Pass when** the actual model, machine and account alias match the selection, the call is verifiable and the answer is correct. Unavailable accounts fail explicitly without switching identity, model or auth mode. A login page alone is insufficient. Mark an inaccessible Windows-only login `BLOCKED`.

**Evidence** includes run ID, CLI and model versions, redacted alias, expected and observed answers and failure status.

### P03　Four independent roles

Configure analysis, development, independent review and testing, each with its own prompt, rules, inputs, outputs and execution record. Route one defect through deterministic tests and a human gate.

**Pass when** each role's context and output are traceable. Development and review have separate sessions. Script failure blocks delivery. The gate waits for a human decision. A rerun affects only the selected node and dependent results.

**Evidence** includes role and workflow versions, session or node execution IDs, artifact index and failure and waiting views.

### P04　Attention, corrections and rules

Prepare a required rule, a relevant marker, a superseded instruction and a marker found only in an unrelated long log. Pass a brief summary and artifact reference from the direct predecessor. Correct the objective and compare actual inputs and tool reads after handoff.

**Pass when** the next agent receives the current goal, mandatory rule and relevant marker and follows the correction. Irrelevant markers, obsolete instructions and full logs stay out of the prompt. Unrequested artifacts stay closed. Absence from the final answer alone is insufficient. Mark missing input evidence `BLOCKED`.

**Evidence** includes redacted input comparisons, handoffs, artifact access and the corrected instruction. Exclude raw conversation and private reasoning.

### P05　Branch, commit, independent review and rework

Start from an approved clean base. Commit a candidate with a reproducible defect on a short branch. An independent reviewer returns a counterexample. Correct, recommit, retest and review, then pause for confirmation.

**Pass when** both commits and diffs are traceable. Review catches the seeded defect, subsequent checks bind to the corrected commit, and the target branch and unrelated files remain unchanged. Push, merge and release only when authorized. Mark any required but unauthorized remote step `BLOCKED`.

**Evidence** includes base, branch, diff, review findings, return reason, tests tied to each candidate and the human decision.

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
| `GET /api/runs/{runId}/artifacts/{artifactId}` | Compare downloaded content, terminal state and the UI |

**Pass when** the [workflow API](https://github.com/Tencent/LoopForge/blob/v0.4.6/docs/api/orchestration.md) handles these operations with consistent identities, event recovery, states and artifacts, without UI automation or direct database edits.

**Evidence** includes redacted methods, paths, status codes, ID mappings, cursors and artifact comparisons.

### P09　Large repositories and disk usage

Record repository size, reusable cache, free space on Linux, D and F, agreed peak growth and minimum free space. Reuse an approved workspace. Measure first run, retry and reclaim. First check checkpoint overflow with a small case based on the [upstream report](https://github.com/Tencent/LoopForge/issues/2255).

**Pass when** a representative large repository stays within the agreed budget. No unapproved clone, full project backup or duplicated dataset is created. Retries do not grow storage without bound. Retained data is accounted for and failures release execution slots. Missing budget, sample or permission means `BLOCKED`.

**Evidence** includes elapsed time, path and volume deltas, peak use, retained items and pool occupancy before and after.

### P10　Use the platform to develop TiyLoop

Choose one real, independently verifiable change such as highlighting the objective and blocker in the fork's run view. Pin both repositories and leave the verified version running. Exercise all four roles, one return for correction, real CI and human acceptance. Validate the candidate within the approved scope.

**Pass when** a requirement leads to a run, diff, final commit, CI results, before-and-after UI evidence and human decision. Desktop and narrow layouts retain approval and error behavior and meet TiyLoop design goals. The parent candidate resolves the same fork commit. The original runtime remains available. Stop at a merge-ready candidate. Merging, pushing and releasing retain their respective permissions.

**Evidence** includes paired commits, image ID, screenshots, review, retest, acceptance decision and rollback target.

## Records and decision

For each attempt record case, time, operator, environment and revisions, real and simulated scope, expected and observed results, status, redacted evidence location, issue and retest references. Developers cannot approve their own changes. Recommend adoption and disclose limitations once all ten cases pass on the same candidate or a retested compatible combination. For gaps list the minimal retest scope and retain the earlier environment.

---

[← Deployment](deployment.md) · [Architecture](README.md)
