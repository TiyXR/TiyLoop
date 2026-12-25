# P03 · Five agents and design before development

[Architecture](../README.md) · [Windows Runner](windows-runner.md) · [Roles](roles.md) · [Design checks](design-gate.md) · [24 checks](acceptance.md) · [简体中文](../../../../zh-CN/development/loopforge/p03/README.md)

**On 2026-12-26, `0.1.0.6` passed [all 24 checks](acceptance.md) and independent review. P04–P10 remain `NOT_RUN`.** [Batch A](feasibility.md) established the scope. After [site delivery](windows-runner.md), [five live roles](roles.md) completed coding, configuration-only and defect-return scenarios. [Negative cases](design-gate.md) covered invalid designs, manual advance and approval boundaries.

## Five approved decisions

| Decision | Scope |
| --- | --- |
| 1. Generalize the Windows Runner | Extend the existing fork and executor for multiple nodes, separate sessions, role rules, live search and a local Git workspace. Apply official read and write controls by role. Remove inventory-specific production checks and retain P02 behavior tests. General remote shell access, arbitrary automatic scheduling and native Windows CI remain out of scope |
| 2. One account and five sessions | Use Windows A, the existing P02 ChatGPT sign-in, OpenAI `gpt-6.3-astra` and `high`. Give each of five project roles a separate session. Start with one model call at a time. Use fresh sessions for rework. Never silently change machine, account or model or switch to an API key |
| 3. Design every feature first | Small tasks may have short designs. Ordinary designs advance automatically after validation. Stop affected work for missing designs or online evidence, changed revisions, unapproved dependencies, serious security exceptions or changes in product direction |
| 4. Independent approval in a single-operator environment | Use separate ordinary developer and reviewer test identities in the existing platform account system. The user retains administrator authority. Test approval per issue on two fictional cases. The user still decides development and clearance separately for every real security exception |
| 5. Complete the validation cycle | Approval covers small synthetic CSV materials in the existing project, a local task branch, real calls by all five roles via local sign-in, and necessary fixes and retests. Retain 24 checks and phased effort reports without a hard cap. Keep customer data and JAWorld out of scope. Do not merge the sample implementation into the development line |

Implementation follows the handoffs below. Approval excludes releases, customer deployment, parent repository pushes, extra projects and worktrees.

## Architecture and ownership

[P02 `0.1.0.5`](../p02/acceptance.md) on `develop/0.1.0` at `3db8036` pinned fork `b9d34b99`. The P03 plan joined that development line at `e325615`. Verification pinned parent branch `codex/p03` at `fbb631d` and fork `29fd7f63`. The acceptance record follows in a separate commit.

- **Kylin Linux** reuses `$HOME/tiyloop/dev`, Rootless Docker, MySQL and LoopForge. The workbench manages projects, roles, LOOPs, approvals and history. The platform can operate independently of GitHub. Windows A connects through the existing SSH loopback forward and handles model and public search access. [Deployment and rollback](windows-runner.md)
- **Workflow control** uses [LoopForge v0.4.6](https://github.com/Tencent/LoopForge/releases/tag/v0.4.6) workflows, scripts, conditional routing and human nodes. The controller tracks revisions, dependencies and the current candidate. No sixth resident model, second queue, database or rules service is needed.
- **Business checks** start with existing configuration and APIs. Add minimal business logic at existing workflow and dispatch points only for demonstrated gaps. Use infrastructure for identity, permissions, isolation and process management. Follow [service scope and design ownership](../../../agents/service-scope.md) and [shared rules](../fork.md).
- **Workbench visibility** links a requirement and revision to its Run, nodes, attempts, sessions, artifacts, candidate commit, tests and decisions. Waiting items should expose the blocker, owner and conditions for resuming. Try existing run details, artifacts and events first. Record visibility gaps in T08. Show short summaries by default and open details on demand.

## Three batches and handoffs

The owners below build and verify P03. See [role collaboration](roles.md) for the five product roles that handle the sample. The controller assigns one outcome at a time with a baseline, applicable rules, service, files, deliverable and exit criteria. Read-only investigation can proceed independently. Serialize writes to the shared workspace. The last column lists related checks. T11 reviews all supporting evidence.

### A · Establish feasibility

| Task | Owner | Prerequisite | Deliverable and stop conditions | Checks |
| --- | --- | --- | --- | --- |
| P03-T01 | Design agent | P02 | Research upstream, community Windows work, existing configuration and mature libraries online. Record versions, licenses, coverage, gaps, removals, reproduction and cost. Require a valid design before implementation | 01 |
| P03-T02 | Runtime agent | T01 | Check multiple nodes on one machine, distinct threads, role instructions, live search and structured results. Start without inference, then run a minimal real probe | 02–04, 09 |
| P03-T03 | Workspace agent | T01 | Verify an in-place Git task branch, official sandbox permissions by role, candidate pinning and cleanup. Record real allowed and denied operations | 05, 17 |
| P03-T04 | Workflow agent | T01 | Test artifact routing, manual pass, rejection, approvers and waiting without inference. Record UI and API results. Re-estimate with T02 and T03 results | 12–16, 20–23 |

**Batch A exit** requires the controller to review all three probes, updated reuse decisions, planned changes and effort. A substantial executor rewrite, expanded authorization or a change of approach goes back to design with a concrete counterexample. Refer changes to product direction or new permissions to the user. Do not implement capabilities already covered by configuration.

### B · Implement the five-role workflow

| Task | Owner | Prerequisite | Deliverable | Checks |
| --- | --- | --- | --- | --- |
| P03-T05 | Role designer | T02–T04 and batch A exit | Five project roles, prompts, rule revisions, inputs, outputs and session boundaries with brief handoff examples | 06–08 |
| P03-T06 | Design validation agent | T05 | Design artifacts, research evidence, revision checks, reuse and configuration routes, invalidation before dispatch and at claim | 09–16 |
| P03-T07 | Approval integration agent | T06 | Exercise self-approval denial, per-issue decisions and candidate invalidation with separate platform identities. Retain denial evidence | 21–23 |
| P03-T08 | Integration agent | T07 | Connect the approved repository through the workbench. Assemble the LOOP, returns and run details. Test negative cases without inference. Freeze both commits, artifacts, rules and templates | 02–08, 12–16, 20–23 |

### C · Real execution and independent confirmation

| Task | Owner | Prerequisite | Deliverable | Checks |
| --- | --- | --- | --- | --- |
| P03-T09 | Verification agent | T08 | Run the five roles on the synthetic CSV task. Link reads, design, candidate, review and actual tests. Also test a configuration-only solution | 02–11, 17–19 |
| P03-T10 | Failure testing agent | T09 | On the same build, test missing and stale data, changed dependencies, failed scripts, self-approval and invalidated decisions. Check the scope of reruns after fixes | 07, 12–23 |
| P03-T11 | Independent reviewer | T10 | Use a new session to review implementation changes, cleanup, primary evidence for 01–23, failures and retests, and affected P01/P02 regressions. Identify coverage gaps | 01–23, 24 |
| P03-T12 | Controller | T11 | Summarize decisions, actual effort, deviations, limitations and P04 eligibility. Preserve the defect and correction history | 24 |

## Effort and exit

| Work | Initial equivalent person-hours |
| --- | ---: |
| Upstream research and feasibility | 8–12 |
| Generalizing the Windows Runner | 20–32 |
| Git workspace and access by role | 12–20 |
| Five roles and handoffs | 6–10 |
| Design prerequisites | 8–16 |
| Approval and workflow integration | 6–12 |
| Real and negative tests | 12–20 |
| Independent review, repair and regression | 10–18 |
| **Total** | **82–140** |

These are planning estimates. Report incremental effort, cumulative effort, forecast to completion and reasons for variance after each batch and fix/retest cycle. Re-estimate after T04. Return failures to the owning task. Reassess impact and retest after candidate changes. Never combine passing records across candidates.

T12 can recommend P04 only after all [24 checks](acceptance.md) pass and T11 independently confirms the evidence. P04 examines focus and corrections. P05 covers real CI, commits, repeat review and cancellation. P10 self-development requires P01–P05 to pass. Native Windows CI belongs to P06. See the [overall sequence](../acceptance.md).

## T12 effort review

Completed work represents an estimated **142 equivalent person-hours**, with zero remaining. The estimate includes diagnosis and retesting by area of work. It does not add parallel agent runtime, impose a cap or establish actual charges.

| Tasks | Increment | Cumulative | Main work |
| --- | ---: | ---: | --- |
| T01–T04 | 15 | 15 | Open-source research and three probes at 2, 5, 3 and 5 |
| T05–T07 | 51 | 66 | Roles, design checks and approval at 18, 22 and 11 |
| T08 | 43 | 109 | Local integration and corrections 39, build and site delivery 4 |
| T09 | 11 | 120 | Four completed workflows, one queue cancellation and six targeted retries |
| T10 | 10 | 130 | Fault injection, approvals and cross-platform retests |
| T11 | 9 | 139 | Independent review, supplemental redispatch, P01/P02 regressions and recovery |
| T12 | 3 | 142 | Version reconciliation, evidence index and bilingual reports |

The total exceeded the initial upper estimate by two equivalent person-hours and falls within the 137–155 projected after T08 local integration. Extra work concentrated on Git write scope, host process exit evidence, invalidation, targeted retries and live handoff review. All 24 checks passed. P04 discussion can now address focus and correction experiments.
