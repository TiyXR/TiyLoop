# P02 · Reuse a Codex sign-in on Windows

[Architecture](../README.md) · [Validation plan](../acceptance.md) · [Windows port](windows-runner.md) · [Login reuse](codex-login.md) · [18 checks](acceptance.md) · [简体中文](../../../../zh-CN/development/loopforge/p02/README.md)

**T01–T06 passed the interim checks without inference. T07 attempt four verified a real file read and answer digest. The platform withheld the result because the actual model and reasoning effort could not be verified for that thread.** The user approved the [community port](windows-runner.md) and removed the P02 effort cap. All 18 checks and effort reports remain required. P01 passed offline installation and model-free operation on Kylin. In P02 an operator selects a personal Windows machine and a model in the same workbench. Codex uses the existing ChatGPT sign-in on that machine to read fictional material and return an independently verifiable answer. The operator retains access to their usual Codex client.

From attempt five, check 11 uses [layered verification](codex-login.md). All 18 checks still apply. Attempt four remains failed.

## Five decisions

| Decision | Boundary |
| --- | --- |
| 1. Support Windows as an execution platform | Kylin Linux continues to host the platform. Support both Linux and Windows execution machines, routing work by verified capabilities |
| 2. Include a minimal port in P02 | Start with a personal Codex Runner on Windows x64. Select a machine explicitly for a single-node LOOP. Run serially at first. Native Windows CI stays in P06 |
| 3. Reuse an existing sign-in | Run the Runner and local Codex under the same Windows user. Prefer the existing ChatGPT login. Never copy personal credentials across machines or silently switch identity, machine, model or authentication to an API key |
| 4. Use the official sandbox | Use the Codex Windows sandbox for Codex commands. Disable unsupported features. No unrestricted fallback or custom security mechanism |
| 5. Report effort | Compile and test key assumptions in T01. Re-estimate after T04. Report estimated person-hours, cumulative effort, remaining work and reasons for changes after each stage, fix and retest. Keep all checks and continue regardless of hours alone |

## From workbench to result

```mermaid
sequenceDiagram
    actor U as Operator
    participant L as LoopForge on Kylin
    participant W as Personal Windows Runner
    participant C as Local Codex CLI
    participant O as OpenAI
    W->>L: Bind, register, send heartbeats and capabilities
    U->>L: Select machine, account login, model and task
    W->>L: Claim the task pinned to this machine
    W->>C: Check login and model, use a dedicated task directory
    alt Match and official sandbox available
        C->>O: Approved fictional investigation
        O-->>C: Model result and usage
        C-->>W: Execution events, result and exit status
        W->>L: Report events and final state under original task ID
    else Prerequisite missing
        W->>L: Report the cause and stop this attempt
    end
    U->>L: Inspect actual machine, model, state and result by Run ID
```

Reuse LoopForge machine management, dispatch, leases, history and events. The TiyLoop parent owns delivery, documentation and the pinned submodule. Keep necessary platform changes in the [fork](../fork.md). Use the upstream workbench controls. Visual customization remains in P10. GitHub serves development only. Keep the deployment local and connect Windows to the approved model service. The Linux platform and database need no public exposure.

## Tasks and handoffs

| Task | Owner | Prerequisite | Deliverable | Checks |
| --- | --- | --- | --- | --- |
| P02-T01 | Design agent | Stage authorized | Online review, cross-build, reproduced blockers, minimal changes, cumulative estimate and proceed or pause decision | 01 |
| P02-T02 | Build agent | T01 allows work | Build Windows x64 and Linux control artifacts from one revision. Record dependencies, versions, digests and startup results | 02 |
| P02-T03 | Platform agent | T02 | Bind a personal machine through the upstream protocol. Check registration, heartbeat, offline state, reconnection and capability matching | 03–04 |
| P02-T04 | Runtime agent | T03 | Check paths, native processes, official sandbox, file change detection, exits and child cleanup. Begin with model-free fixtures | 04–06, 14 |
| P02-T05 | Codex agent | T04 | Establish a redacted baseline for the same user's login, account and workspace aliases, model list and refresh compatibility | 07–08, 15 |
| P02-T06 | Integration agent | T05 | Pin machine, principal, model, reasoning settings and input revision in the workbench. Freeze both commits and the test configuration | 09 |
| P02-T07 | Validation agent | T06 and confirmed scope for a real call | Run a real task from the workbench. Link the Run, node, Runner task, CLI session and observed answer | 10–11 |
| P02-T08 | Failure testing agent | T07 | Check missing login, offline machine, unavailable model, cancellation, refresh, identity changes and preserved sign-in. Coordinate Linux regression on the frozen candidate with the original build and validation agents | 12–17 |
| P02-T09 | Independent reviewer | T08 and regression evidence for the candidate | In a fresh session review changes, observed evidence, Linux regression and coverage gaps. Issue an independent verdict | 01–17 |
| P02-T10 | Controller | T09 | Consolidate all 18 results, fixes, retests, limitations and P03 readiness | 18 |

Follow the table in order. The controller assigns one result at a time with service, file, interface and evidence boundaries. Read-only preparation may overlap. Observe [one writer per workspace](../../../agents/git-workspaces.md). Early T02 builds support integration. Recheck earlier results on the final artifacts after T06. Return new dependencies or scope changes to design. Route failures to the owning task, retest affected behavior and obtain a new independent review.

**Exit.** All [18 checks](acceptance.md) must pass on one candidate before P03. Approving the plan starts no deployment or model call. A new Linux login, WSL, mocks, a direct CLI run or API key success cannot establish Windows sign-in reuse. The P03–P05 and P10 entry sequence remains unchanged.
