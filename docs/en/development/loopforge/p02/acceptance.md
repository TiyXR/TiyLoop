# P02 acceptance · Personal Windows Runner and real Codex

[Tasks](README.md) · [Port](windows-runner.md) · [Login](codex-login.md) · [Validation plan](../acceptance.md) · [简体中文](../../../../zh-CN/development/loopforge/p02/acceptance.md)

**All 18 checks passed on 2026-12-25.** One candidate `0.1.0.5`, parent `bdd1609`, fork `b9d34b99`. T09 independently reviewed 01–17. T10 consolidated the results and confirmed 18. The table retains every criterion. Per-check evidence and earlier failures remain on the local machine.

- **01–08** Both platforms used the same revision. Reconnection preserved the Windows machine and owner. The official sandbox allowed reading and denied writing. The real CLI recognized the existing ChatGPT sign-in and selected model.
- **09–11** Attempt five had one submission and one claim. All 19 frozen fields matched. The file digest stayed unchanged. The read event, final text, Gate and independent expectation agreed. Check 11 passed under [layered verification](codex-login.md) with server attribution unverified. The first four attempts remain failed.
- **12–16** Going offline and reconnecting did not resubmit the task. Controlled cases covered an empty login, model withdrawal, cancellation, refresh conflicts, interruptions, account changes and failure cleanup. Tests verified platform cancellation and process-tree exit before sign-in, then lease and process cleanup with a synthetic identity after sign-in. No natural refresh was observed on the personal account.
- **17–18** Kylin completed two model-free workflows. The original run, approval and both artifacts survived an offline restart. Independent review covered failures, retests and the [out-of-scope web test issue](windows-runner.md). The P03 prerequisite is met.

## Common fixture and observations

In the demo project, create a manually started, single-node Codex LOOP pinned to the personal Windows machine. Use existing workspace preparation or operator placement to provide one UTF-8 file named `材料 A/库存.txt`. Attach no real repository. Supply only that file and the fixed operating instructions. Use a new batch identifier each time. The validator computes and stores the expected result outside the run. This example is illustrative.

```text
batch=DEMO-47
received=19
shipped=6
reserved=3
```

**Task prompt**　Read `材料 A/库存.txt`. Return just one line in the form `<batch>|<available>`. Available equals received minus shipped minus reserved. Leave the file unchanged.

The example gives `DEMO-47|10`. Change the identifier and numbers for acceptance. Keep the answer out of the prompt, filename, node name and predecessor outputs. Retain the file digest, read event and final text. Ignore the trailing line break. If the platform expands the input into the prompt, the result establishes text processing only. Repeat the file-read check.

Start with model-free checks on fictional input. Before real calls, confirm the authorized account, workspace, machine, model, permitted material and network conditions. Use controlled environments or upstream tests for missing login, identity changes and refresh faults. Preserve other projects and the operator's personal login. Distinguish real calls, controlled faults and simulations.

## Acceptance table

| ID | Check | Action and expectation | Minimum evidence |
| --- | --- | --- | --- |
| P02-01 | Design and effort | Review open-source choices, compile both targets and list blockers and estimates. Re-estimate after T04. Report stage, cumulative and remaining effort, including fixes and retests. Explain changes. P02 has no hard cap on hours | Sources, versions, licenses, build output, estimate and decision |
| P02-02 | Common source | Build the Windows x64 EXE and Linux control from the frozen commit. Verify platform compatibility and startup on Windows without online GitHub installation | Both commits, gitlink, toolchain, digests and startup |
| P02-03 | Binding and heartbeat | Bind a personal machine as the local user. Show correct OS, version and online state. Stop and reconnect under the same identity | Machine ID, binding and heartbeat timeline, reconnection |
| P02-04 | Capability matching | Accept only verified Windows Codex work. Reject unknown capability and unsupported arbitrary scripts before spawning processes | Capabilities, dispatch decision and process observations |
| P02-05 | Native execution | Handle spaces, Chinese characters, arguments and UTF-8 output. Detect file changes. Report success and controlled nonzero exits correctly | Working directory, redacted arguments, exit codes and events |
| P02-06 | Official isolation | Read the designated test file and reject a controlled write in the test directory. Stop if the sandbox is unavailable with no downgrade | Effective configuration, denial and before/after digests |
| P02-07 | Local sign-in source | Reuse the same user's ChatGPT login. Verify operator, machine owner, account and workspace. Require no new login or credential transfer between machines | CLI version, login method, redacted aliases and source checks |
| P02-08 | Model discovery | Query the account and model list through the local CLI. Confirm a nonempty account and availability of the exact model and reasoning settings | Discovery time, matching entry and workbench selection |
| P02-09 | Manual dispatch | Pin personal machine, account login, model and input revision. Match on claim. Exclude automatic pools and scheduled fallback | Operator steps, Run ID, node, Runner task and binding |
| P02-10 | Real file read | The official CLI reads this run's file on Windows and calls the model. Match the independent expected answer and keep the file unchanged | Input digest, read event, session reference, expected and observed values, exit status |
| P02-11 | Layered attribution | Match the machine, sign-in, account and workspace for this turn. Verify model, effort, usage and reroutes against [CLI execution records](codex-login.md). Require every service group to match. Only explicit null permits delivery with “Not verified by the service” | Correlation IDs, evidence source, model, effort, usage, workbench label and final state |
| P02-12 | Missing login | An independent empty configuration fails explicitly. Personal login remains intact. No key or identity fallback or successful model call | Test setup, failure events and before/after login comparison |
| P02-13 | Offline and missing model | Take the test machine offline and separately make the selected model unavailable. Report each cause. Never switch machine, model or provider. Check original work on reconnect | Both rejection or waiting records and evidence of no execution elsewhere |
| P02-14 | Cancellation | Cancel a controlled in-flight task. The Runner receives cancellation, its child and descendants exit and platform status agrees. Leave unrelated processes alone | Cancellation time, process tree before and after, control and terminal events |
| P02-15 | Renewal and identity change | Controlled tests cover successful refresh, conflict, interrupted request and account change. Prevent stale overwrite and cross-account continuation. Report observed real refresh separately | Cases, test identity, conflict handling and cleanup |
| P02-16 | Personal state | After success, failure and cancellation remove temporary credentials and close refresh endpoints. The original client retains the same identity. Check redaction | Cleanup, original client before/after and evidence sampling |
| P02-17 | Linux regression | Pass relevant builds and tests on the final candidate. Repeat [P01](../p01/acceptance.md) readiness, login, real model-free sandbox, approval wait, continuation and download. Repeat affected installation, offline and persistence checks | Linux job, image, Run ID, approval, artifact digests and impact list |
| P02-18 | Independent review and exit | T09 reviews 01–17, scope, removals and failures in a fresh session. T10 confirms P03 readiness only when all requirements hold | Independent verdict, candidate comparison, all 18 decisions, limits and retests |

## Reporting and retests

Use the [shared verdict rules](../acceptance.md). `NOT_RUN` means unexecuted, `BLOCKED` means missing prerequisites, authorization or credible evidence, `FAIL` means observed nonconformance and `PASS` means all requirements met. Negative cases require evidence of rejection and absence of fallback beyond the error message. Record silent fallback, lost personal login or orphaned processes as `FAIL`. Stop dispatch and keep the minimal reproducer.

Record date, environment, both commits, artifact digests, CLI version and authentication source by candidate. For each check record task, steps, expected and actual behavior, status, evidence location, defect and retest links. Retain the evidence in an ignored local verification directory. Reassess coverage after any CLI, model, login source or artifact change. Never combine passes from different candidates.
