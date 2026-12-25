# P04 detecting and correcting drift

[Plan](README.md) · [Technical design](technical.md) · [Focus](focus.md) · [Workbench](workbench.md) · [Experiments](experiments.md) · [24 checks](acceptance.md) · [简体中文](../../../../zh-CN/development/loopforge/p04/correction.md)

**Pause affected work on a confirmed violation.** Check suspicions against the objective and evidence. Legitimate research, long builds and necessary reading can take time. [Common rules](../../../agents/service-scope.md) and the active design determine the permitted scope.

## When to check

| Boundary | Evidence | Response |
| --- | --- | --- |
| Preflight, enqueue, claim and process start | Revision, role, rules, design, baseline, scope and prior exit | Refuse stale or incomplete work and record reason and task state |
| First proposed write or dependency or scope change | Objective, criterion IDs, authorized files and approved dependencies | Stop writes for scope expansion or a new dependency and return to design. If pre-tool events are unavailable, check launch permissions and the actual diff before commit. Report any detection that only occurs later |
| Repeated failure, user correction or clear drift | Active requirement, recent actions, counterexample and new evidence | Pause the old approach. Distinguish environment, defect, design and requirement changes |
| Role output and candidate creation | Role obligations, actual changes, dependencies, rules and current revision | Reject stale outputs, out-of-scope files and excess changes. Leave writes for owner inspection without automatic rollback |
| Review, test and completion | Pinned candidate or configuration, criteria, actual tests and open issues | Reject candidate mismatches and missing proof. Hand off when the role finishes. End dispatch when the objective is met |

Ask three questions at these events. **What is the current objective? Which criterion does this action support? Is it still within design and authority?** Software checks observable facts. The controller or independent reviewer resolves questions of meaning. Avoid repeatedly injecting the brief on a timer.

## Four levels of correction

| Level | Trigger | Action and condition for recovery |
| --- | --- | --- |
| 1 · Check | Reading broadens, similar actions show no progress or a side issue appears | Check the objective and remaining criteria. Give one short reminder when useful. Continue justified work. Suspicion alone cannot fail acceptance |
| 2 · Pause and reassess | Two consecutive failures with the same cause, overloaded input or repeated misjudgment | Stop the approach, extract the minimal counterexample and existing evidence, and route to development, design or the environment owner |
| 3 · Restart | Confirmed pursuit of another objective, obsolete instructions or distracting history | End the previous attempt, confirm exit and workspace state, then start a fresh session from the latest brief. Rerun only affected nodes and their dependents |
| 4 · Revisit the decision | A requirement, technical direction or authorization must change | Return to requirements or design. Present the user with evidence, impact and options. Record an explicit correction as a new revision without asking for the same decision again |

Choose the level warranted by evidence. Confirmed rule conflicts block progress immediately. Record unrelated defects separately with location, impact and source. Do not expand the current assignment or auto-dispatch a fix.

## Two consecutive failures with the same cause

1. On first failure retain inputs, criterion ID, failure type, key diagnostic, expected and observed results, candidate and environment. Once exit is confirmed and evidence supports a remedy, allow one targeted repair or recovery. Preserve P03 retry entry points and owner confirmation.
2. Compare the current requirement, affected criterion, failure class, diagnostic and candidate changes. If A02 still treats an empty number as zero after a fix, a new commit may have the same root cause. Separate login errors from numeric handling. Wording, session IDs and exit codes alone cannot distinguish causes. Investigate uncertainty first.
3. After two consecutive failures with the same cause, block a third unchanged attempt. Preserve the attempt chain, tried methods, minimal reproduction, missing evidence, proposed change and verification. Resume only with new supporting evidence. A new session cannot erase the failure history. Duplicate events cannot add failures.

## A user changes the empty-value rule from R2 to R3

1. Record the new `R3/A02` requirement to report empty numbers and mark `R2/A02` superseded. Preserve history and identify affected designs, tasks, artifacts, approvals and tests by dependency.
2. Stop dispatch on the old revision. Prevent queued work from being claimed or started. Request cancellation of affected active tasks and verify process exit, lease and file state. Late completion is historical only. Keep work paused while exit is uncertain and never redispatch on uncertainty.
3. Use targeted return only for an unchanged brief that satisfies retry conditions. A changed brief or redesign after a commit follows [P03 constraints](technical.md). Inspect existing edits, choose the baseline explicitly, republish, repeat preflight and link the new Run. Preserve the original snapshot and never expand authorization through feedback.
4. Give the fresh session only the current requirements, active rules and design, verified work, unresolved issues, minimal counterexample and necessary references. Review and test the new candidate afresh. Independently verify the empty-value error and unchanged valid behavior. Link corrections across runs.
