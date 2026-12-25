# P04 workbench · Run details

[Plan](README.md) · [Technical design](technical.md) · [Focus](focus.md) · [Corrections](correction.md) · [Experiments](experiments.md) · [24 checks](acceptance.md) · [简体中文](../../../../zh-CN/development/loopforge/p04/workbench.md)

**Entry and purpose.** Open the current run detail from its project. Show the objective, active role, reason for stopping and who can resume at first glance. Follow [interface conventions](../fork.md), with Chinese first and English available. Reuse navigation, events, artifacts and human actions in the existing console.

## Layout

| Section | Default | On demand |
| --- | --- | --- |
| Current objective | Task, current revision, role, service, objective and completion criteria | Exclusions, permitted scope, design, rule versions and superseded IDs |
| Inputs | Required material status, submitted content and references, controlled read state | Source, version, range, digest, evidence and gaps. Open collapsed logs by reference |
| Execution | Node, attempt, last meaningful progress, candidate, reason for waiting or blocking, owner | Affected criteria, actual changes, test exit, cancellation and exit confirmation, recovery conditions |
| Corrections | Timeline of changes, invalidations, pauses, restarts and outcomes | Previous and current revisions, actor, event, evidence, retry scope and linked runs |

Navigate by Run, node and attempt. When viewing a historical attempt, show both “used R2” and “current R3.” Display meaningful changes only. Keep heartbeats, duplicate events and long logs out of agent briefs. Tokens and elapsed time are supporting information.

## Example pause

This wireframe uses fictional data.

```text
TL-1042   R3   inventory-import
Goal   Preserve batch names and reject empty numbers      [Criteria]
Dev    Attempt 2     Paused    Same cause twice            [Evidence]

Rules verified    Design current    2 files allowed    1 changed
Submitted         Current brief and role rules
Verified read     A02 counterexample excerpt
Reference only    Full research and prior logs

10:31  A02 failed. Expected an error and received zero.
10:34  Targeted fix produced a new candidate.
10:36  A02 failed for the same cause. Prior process exited.
Next   Development provides new evidence for owner review.

[Diff]    [Retry conditions]    [New session · awaiting evidence]
```

“Reference only” means only the reference is established. “Verified read” requires matching returned content to the intended range. Show “Unverified” and the reason when evidence is incomplete. Opening an item for inspection never sends it to the model.

## Actions and stale state

| Action | Availability | Outcome |
| --- | --- | --- |
| Inspect example or diff | Accessible evidence reference | Open the matching revision and candidate or explain missing evidence |
| Pause or request cancellation | Authorized active task | Stop successors and distinguish requested cancellation, confirmed exit and unconfirmed exit |
| Return to design or development | New evidence after recurring failure or a concrete rework case, subject to existing retry checks | Show invalidations, retained results and retry target. Redesign after commit requires fresh preflight |
| Retry in a new session | Confirmed exit, valid brief, verified workspace and candidate, recovery conditions satisfied | Controller acts within existing authority and owner confirmation. Link the new attempt and exclude the old conversation |

Explain disabled controls, responsibility and recovery conditions. Recheck revision, node, attempt and state on the server. Stale tabs, double clicks and reconnects must not dispatch twice. Refresh authoritative details on conflicts without replaying an action. After completion expose only actions valid for that state.

## Events and waiting

1. Reuse [LoopForge SSE](https://github.com/Tencent/LoopForge/blob/v0.4.6/docs/api/orchestration.md), the [Runner control connection](https://github.com/TiyXR/LoopForge/blob/29fd7f6378095ebbf074b61bd8ebdc2d5ce082dd/internal/runner/control.go) or blocking waits with cancellation and deadlines. Subscribe before checking state or use atomic wait. Open no new listener for waiting.
2. Events wake the observer. Match source, target, revision, node and attempt. Ignore duplicates, stale events and mismatches. Confirm terminal state against the current run and actual results. Use no periodic queries during normal waits.
3. Under the [pinned protocol](https://github.com/TiyXR/LoopForge/blob/29fd7f6378095ebbf074b61bd8ebdc2d5ce082dd/docs/api/orchestration.md), retain separate telemetry and log sequences. Pass `after` and `logsAfter` on reconnect. Event `id` represents the run revision. Keep both cursors. Deltas cap each type at 80 entries. Backfill gaps by page and reconcile the original task without relying on `Last-Event-ID`.
4. Fall back under the [waiting rules](../../../agents/service-scope.md) only if notifications are unavailable or unreliable. Share one observer per target across all agents. Minimum intervals are 5 seconds locally, 30 remotely and 60 for long builds. Use the longest applicable interval. Double on unchanged state or error up to five minutes. Respect longer `Retry-After` or service limits. Leave heartbeats and leases intact.
5. Release subscriptions and end queries on completion, cancelled wait or timeout. A timeout does not confirm process exit. Preserve the original task ID and unresolved state. Never infer success or redispatch.
