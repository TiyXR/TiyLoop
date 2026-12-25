# P04 · Agent focus and course correction

[Architecture](../README.md) · [Technical design](technical.md) · [Focus](focus.md) · [Corrections](correction.md) · [Workbench](workbench.md) · [Experiments](experiments.md) · [24 checks](acceptance.md) · [简体中文](../../../../zh-CN/development/loopforge/p04/README.md)

**Five decisions confirmed. P04 has not started. All 24 checks are `NOT_RUN`.** The `develop/0.1.0` line includes [P03](../p03/acceptance.md) at `064beeb`, pinning fork `29fd7f63`. Use `0.1.0.6` as the comparison baseline. Pin the P04 candidate separately after integration.

Verify that the five roles can meet the current objective despite distractions. The controller must explain which inputs each role received, which criterion each action serves, when to stop or correct a deviation and how completion was established.

## Five confirmed decisions

| Decision | Scope |
| --- | --- |
| 1. Supervision | Keep the software controller and the requirements, design, development, independent review and test roles. Reuse LoopForge without a permanent supervisor agent, focus service or additional infrastructure |
| 2. Context | Load four layers by role. Budgets are advisory. Keep public research unrestricted in timing and frequency, with no hard token cap or skipped review and tests |
| 3. Corrections | Pause clear violations automatically. Stop the approach after two consecutive failures with the same cause. The controller may correct and restart within existing authority. The user decides changes to requirements, technical direction or authorization |
| 4. Workbench and evidence | Extend existing run details with objectives, inputs, execution and corrections. Retain minimal redacted evidence, without long-term private transcripts or attention scores |
| 5. Live validation | Reuse Kylin and Windows A with the local Codex login, OpenAI `gpt-6.3-astra` and `high`. Approval covers three groups of synthetic experiments and necessary corrections and reruns. Keep all 24 checks and effort reports without a hard time cap |

This change records the plan. Start work on the later development instruction. Scope excludes customer or JAWorld material, additional projects or worktrees, parent pushes, releases, real security exceptions and P05 implementation.

## Tasks and dependencies

These assignments organize development. The product retains five runtime roles. Dispatch one outcome within one service at a time, specifying allowed files, necessary interfaces and exit conditions. Read-only probes may run in parallel. Serialize writes in a shared workspace. Numbers refer to [acceptance criteria](acceptance.md).

### A · Establish capabilities

| Task | Owner | Requires | Deliverable and decision | Checks |
| --- | --- | --- | --- | --- |
| P04-T01 | Design | P03 | Research upstream, the fork, Codex and evaluation tools online. Record versions, licenses, reuse, gaps, removals, estimates and probe scope | 01 |
| P04-T02 | Runtime | T01 | Check both repositories and effective instructions. Probe final input, JSONL, controlled reads and hook coverage. List blind spots | 02–05, 07–10 |
| P04-T03 | Workflow | T01 | Probe revision invalidation, artifact references, pause, confirmed exit, restart and event waits with minimal cases | 11–12, 16–18, 20–22 |
| P04-T04 | Acceptance design | T01, join T02 and T03 | Freeze independent expectations, inputs, groups and measurements. Reconcile probes and revise design and effort | 06, 08–13, 19, 23 |

**Exit from A.** T02, T03 and T04 fixture preparation can overlap. At T04 close, classify existing configuration, minimal adapters and unresolved evidence gaps. Keep `BLOCKED` where input evidence is unavailable. Self-reports cannot substitute. Implement only documented gaps supported by research and reproductions.

### B · Close verified gaps

| Task | Owner | Requires | Deliverable and decision | Checks |
| --- | --- | --- | --- | --- |
| P04-T05 | Role design | T04 | Version the brief, role inputs, optional sources and stop conditions. Check shared inputs and feedback for obsolete instructions | 02–11, 13, 19–20 |
| P04-T06 | Runner | T05 | Check submitted input, on-demand reads and tool evidence. Exercise missing evidence and cleanup | 02–05, 07–10, 14, 17–18 |
| P04-T07 | Workflow development | T06 | Handle invalidation, violations, recurring failures, targeted returns, new preflight and event waits | 03–04, 11–18, 20–22 |
| P04-T08 | Workbench | T07 | Extend run details with four sections and controlled actions. Exercise refresh, stale views and duplicate actions. Pin the integrated candidate | 05, 09–12, 16–18, 20–22 |

**Exit from B.** Reproduce denials and recovery without a model first. Reconcile the workbench, Runner, rules and templates against the candidate. Preserve original failures and corrections.

### C · Live checks and independent assessment

| Task | Owner | Requires | Deliverable and decision | Checks |
| --- | --- | --- | --- | --- |
| P04-T09 | Experiments | T08 | Run groups A, B and C on Windows A at least three times each. Compare inputs and behavior by group | 05–11, 13, 19–20, 23 |
| P04-T10 | Adverse cases | T09 | Exercise revision races, drift, repeated failures, correction, stop, event faults and recovery. Check side effects | 02–04, 12–18, 20–22 |
| P04-T11 | Independent review | T10 | Use a fresh session to inspect code, removals, primary evidence for 01–23 and affected P02/P03 regressions. Identify counterexamples and missing evidence | 01–24 |
| P04-T12 | Controller | T11 | Reconcile versions, comparisons, corrections, limitations and effort. Decide eligibility for P05 | 24 |

## Initial effort and exit

| Work | Equivalent person-hours |
| --- | ---: |
| Research and capability probes | 10–16 |
| Context and handoffs | 8–14 |
| Input and read evidence | 12–24 |
| Drift checks and correction | 12–22 |
| Workbench integration | 6–12 |
| Waiting and failure handling | 6–10 |
| Live comparisons | 12–20 |
| Review, corrections and regressions | 10–16 |
| **Total** | **76–134** |

Re-estimate after T04. After each batch and correction, report incremental, cumulative and remaining effort, explaining variance. Record elapsed time and CLI usage separately. Only after 24 passes and independent review can P05 proceed under the [overall plan](../acceptance.md). P10 requires P05 to pass first.
