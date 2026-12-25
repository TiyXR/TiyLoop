# Five roles, handoffs and rework

[P03 plan](README.md) · [Windows Runner](windows-runner.md) · [Design checks](design-gate.md) · [Acceptance](acceptance.md) · [简体中文](../../../../zh-CN/development/loopforge/p03/roles.md)

The controller tracks the business goal, active revision, dependencies and acceptance state. Configure five private project roles through the LoopForge [role and rule APIs](https://github.com/Tencent/LoopForge/blob/v0.4.6/docs/api/registry.md). Each role has distinct instructions, applicable rules, inputs, capabilities, outputs and execution records. The names below correspond to the T05 templates. Record actual role IDs, versions and artifact IDs during verification.

## T05 templates and verification scope

[Roles and rules](../../../../../contracts/loopforge/roles/registry.json) use native records for one project rule and five roles. At deployment bind the actual project and machine, give each template ID a unique deployed ID for that project and update rule references. Save rules first, then roles. Read back versions, content and machine assignments. The semantic keys are `requirements`, `design`, `development`, `review` and `test`, respectively.

For [output fields](../../../../../contracts/loopforge/roles/output-properties.json), combine only `common` and the current role. The CLI JSON Schema uses an `object` root, includes all merged fields in `required` and sets `additionalProperties` to `false`. The single Gate call's `reason` must match the artifact's `summary`. Gate allows `pass`, `fail` or `rework`. Design may return `null` for the choice when evidence is unavailable and cannot pass in that case. The host binds the actual commit after development. The platform handles approvals.

[Offline contract tests](../../../../../contracts/loopforge/roles/test_roles.py) check the five templates. T05a saved and read them back and resolved rules through the fork's HTTP handlers and test database using a synthetic Windows machine and model catalog. Live dispatch, effective role permissions and results in a single Run still need separate verification.

## T05b runtime verification

On 2026-12-26, Windows A used templates at `b9ba909` with fork branch commit `8f585c04`. The requirements role received a synthetic task. Design received only the resulting requirements artifact and a short brief. Each sequential thread used a separate HOME. Each Gate decision and summary agreed with its single artifact. The CLI verified `gpt-6.3-astra/high` on both turns. Server attribution was unverified. Login and cleanup checks passed. The test called the Windows adapter directly. The workbench has yet to dispatch the five roles.

Independent review rejected the first candidate `df3dce81`. It accepted sources from search listings alone, paraphrased queries, unbound machines and repeated call IDs. After correction, 3 queries and 5 distinct sources matched actual events, including 3 page opens and 2 in-page finds. Checks covered [CSV](https://docs.python.org/3.14/library/csv.html) and [licensing](https://docs.python.org/3.14/license.html). Five template tests, 14 mutations, 40 targeted Windows Codex tests and the separately enabled owner discovery test passed. Windows and Linux builds succeeded. Local evidence for the handoff and tests is in `artifacts/verification/p03/T05b-probe/verified.json` and `artifacts/verification/p03/T05b-runtime/`. Neither the parent gitlink nor deployment changed at this stage.

## One requirement through the workflow

```mermaid
flowchart TD
    U[Current requirement] --> A[Analysis]
    A --> B[Design and online research]
    B --> G{Design checks}
    G -->|Missing or stale| B
    G -->|Serious security exception| H[Independent review and admin approval per issue]
    H -->|Recheck after approval| G
    G -->|Code needed and prerequisites met| C[Development]
    C -->|New dependency or unsuitable choice| B
    G -->|Reuse or configuration| K[Use existing capability or configuration]
    K --> V[Pin candidate and evidence]
    C --> V
    V --> R[Independent review]
    V --> T[Testing]
    R --> J{Acceptance}
    T --> J
    J -->|Implementation defect| C
    J -->|Design issue| B
    J -->|Goal changed| A
    J -->|All conditions met| M[Await human confirmation]
```

Return arrows indicate who handles rework. Use existing rejection, rework and retry mechanisms and avoid automatic loops. Recheck design validity on every entry into development. Pending or rejected exceptions remain blocked. A valid development approval satisfies only the corresponding prerequisite. Exception clearance requires a second decision per issue. Review and testing depend on the same candidate. Initially run them serially on Windows A and require both before combining results.

## Role definitions

| Role | Instructions | Inputs and access on demand | Required result |
| --- | --- | --- | --- |
| Analysis | Identify the user outcome, goals, exclusions, acceptance criteria and open questions. Split cross-service work into linked tasks. Ask the user to resolve major business decisions | Original requirement and corrections, business documents, relevant interfaces and read-only code as needed | `requirement.json` and a brief summary with ID, revision, baseline, one service, permitted material, exclusions and observable criteria |
| Design | Check existing capabilities and perform real online research. Choose reuse, configuration or development. Specify removals and tests. Block if evidence is missing | Current requirement, service contracts, existing configuration and dependencies. Read-only source and public research | `design.json` with supporting design notes, sources, trade-offs, approved scope, validation and cleanup. See [design artifacts](design-gate.md) |
| Development | Implement only approved changes. Keep modules focused and remove replaced paths. Choose local functions, names, test organization and use of approved dependencies | Current requirement and valid design, necessary interfaces, relevant source and concrete counterexamples. Sole role with scoped business source write access | `change.json` with candidate SHA, actual file and dependency changes, removals, local test results, risks and open items |
| Independent review | In a new session check behavior, design compliance, reuse, code quality, scope, cleanup, security principles and test effectiveness | Read only the active requirement, design, baseline, candidate, actual diff, necessary code and test evidence. Exclude the developer's full conversation | `review.json` bound to the candidate with verdict, blockers, file locations, impact, evidence and return target. Log unrelated issues separately. Leave fixes to development |
| Testing | Derive normal, negative, boundary and regression cases independently from the criteria. Reproduce review defects and check real results | Read-only business source on the same candidate. Use existing test commands, available CI and approved temporary test data | `test-report.json` mapping each criterion to a command or job, exit status, expectation, observation, verdict and minimal counterexample. List skipped and untested cases |

Analysis and design may update their own deliverables. Review and testing report findings. No role may change its own authority, edit approval rules, act as the administrator, merge the target branch or push or release without authorization. Track the platform actor separately from the Codex sign-in.

## Protecting agent focus

The [upstream prompt builder](https://github.com/Tencent/LoopForge/blob/v0.4.6/internal/engine/prompt.go#L119-L146) includes nonempty outputs from direct predecessors and can expand explicit node and artifact references. Check shared Run input, role instructions, predecessor outputs and artifact placeholders together.

| Channel | Content |
| --- | --- |
| Shared brief | Goal, exclusions, current revision, baseline, service, rule revision, scope and acceptance IDs. State which earlier requirement each correction supersedes |
| Direct node output | Conclusion, next action, constraints, essential references and open issues. About 500–1500 Chinese characters is an initial guide. Shorter or longer handoffs are fine. Keep all necessary conditions |
| Artifacts on demand | Full research, detailed design, diffs, long logs, approvals and historical failures. Fetch relevant sections by ID. Avoid unconditional expansion of entire documents |
| Separate records | Unrelated defects, superseded requests and conversations outside the current role. Exclude them from active instructions |

A possible design handoff follows. The actual selection must use evidence from the current investigation.

> P03-DEMO-001, revision 3. Change only inventory import and its tests. Reuse the selected CSV parser, validate required fields and remove the previous comma splitting. Preserve tests for Chinese text, quoted fields and invalid input. Consult the current design artifact. Return to design before introducing a dependency.

Any role may search public resources at any time. Keep credentials, private source and customer data out of queries. Assign one observer per wait. Record event source, task and attempt, deadline, cancellation and backoff. When events are unavailable, cap combined checks per target at one every 5 seconds locally, 30 seconds remotely or 60 seconds for long builds. Apply the strictest limit. Double delays on unchanged state or errors up to 5 minutes and respect stricter service limits. Confirm terminal state under the [waiting rules](../../../agents/service-scope.md). Never redispatch on timeout.

## Returns and invalidation

| Trigger | Owner and scope of rework |
| --- | --- |
| The user changes the goal or business boundary | Analysis revises the requirement and marks superseded details. Hold affected downstream work until design is renewed |
| A new dependency, technology change, cross-service contract change, scope expansion or new infrastructure | Development stops affected changes and returns the counterexample. Design researches and decides again. Analysis splits cross-service work. Exclude unapproved changes from the candidate |
| A defect or failing test | Return only reproducible input, expected and actual behavior, location and necessary logs. Return to development if the design is still valid. Repeat review and tests on a new candidate. Old clearance expires |
| Environment interruption only | Check whether the original node and processes have stopped. With unchanged candidate and prerequisites resume only affected nodes. Keep both the original failure and new attempt |
| Repeated failure or drift | Stop the current approach. The controller examines the minimal counterexample. Start a new session with the latest brief. Return to design or ask for clarification when needed. Stop when the goal is met |

For reuse or configuration only, skip coding. Pin the current baseline and configuration revision, diff and digest. Retain review, actual testing and confirmation. Avoid empty commits. When configuration changes tracked files, require design to identify the scope first and an authorized change step to produce a verifiable candidate.

## T09 live five-role verification

Platform `0.1.0.6`, Windows A and CLI `0.179.0` used project `welcome`, five private `p03-lab-*` agents at v1 and shared rules at `b2416707`. Each run had an individual workbench preflight and confirmation. All inventory inputs, controls and sample commits stay on local `codex/p03-fixture` and in the ignored evidence directory. Short sample revisions identify evidence only. Keep them out of the product.

| Path | Workflow | Outcome |
| --- | --- | --- |
| Implementation | `p03-code-r1` | A1, A2 and A5 failed on `a8cc7c6`. Nine web tool calls matched seven queries and ten sources. Candidate `198d239b` changed only `importer.py`, using [Python 3.14 csv](https://docs.python.org/3.14/library/csv.html) and [StringIO](https://docs.python.org/3.14/library/io.html#io.StringIO). It removed manual line and comma splitting and silent zero substitution without dependency changes. Independent review passed. Host cases A1–A5 passed with exit 0 |
| Configuration | `p03-config-r1` | Design chose `configure`. Development was `skipped`, with zero attempts and zero tasks. Four sessions ran on `198d239b`. Configuration `tab` had digest prefix `7508386a`. On the same input the default comma raised ValueError and the tab returned “华北,二组” and 7. No new commit |
| First return | `p03-audit-r1` | Seeded a negative balance clipped to zero in `c5155a34`. Independent execution exited 1 with A5 alone failing. The reviewer requested rework, but design had already located the defect. This run counts for return and retest only. It cannot establish independent discovery for P03-18 |
| Queue cancellation | `p03-audit-r2` | Failed runs retain workspaces for an hour by default, occupying the only Windows A slot. We confirmed the queue entry had no tasks before cancellation. State changed from `queued` to `cancelled`, admission became `unstarted` and no model task or process started. The runner later took one cleanup task. Concurrency and history were preserved |
| Independent discovery | `p03-audit-r3` | Reproduced the same defect at `ed3c48de`. Review received the current requirement, design and pinned baseline without the location or observed failure. A fresh thread first identified line 14 of `importer.py` and explained that a shortage was hidden. Redesign led to a one-line fix. Fresh review and host tests passed A1–A5 at `aef5c7f0` |

- **Failed attempt.** The first development process exited 0 and the model returned `pass`, but listed subsequent review and testing under `openIssues`. The host refused before staging. Neither review nor testing started. We preserved the stale output and one-file diff, verified branch, baseline, unstaged path and content and restored just that attempt's write. Workbench retry targeted development and retained requirements and design at attempt one. Put routine follow-up in `summary`, disclose unexecuted tests and return genuine open issues.
- **Missing evidence and recovery.** Each review requesting rework first stopped the run in a failed state. The owner returned it to design from the same run detail. Only design and successors ran again. Requirements remained at attempt one. A1–A5 passed on the first fix `93815a9f`, but the tester blocked acceptance because that design also requested a delimiter regression. The controller ran C1 and C2 at the same commit with exit 0, preserved that evidence and retried only testing, which passed. The independent discovery run executed the default configuration and reviewed delimiter compatibility statically.
- **Sessions and focus.** Four completed workflows used 25 distinct threads, including six rework attempts, serially with no conversation reuse. The 38 design tool events matched 27 queries and 45 source citations. CLI counters for these 25 turns alone totaled 4,116,229 tokens, including 3,433,713 cached reads and 56,018 output tokens. Cached tokens are included in input. These counters do not establish actual charges or effective attention. P04 still needs to measure the effect of irrelevant information on behavior.
- **Attribution and cleanup.** One owner, account and workspace alias pair, local login, `gpt-6.3-astra` and `high`. Every service lookup explicitly returned `threadUsage: null` with source `codex/turn_context`. The workbench marked CLI verification and unverified service attribution. Five cleanup tasks plus 25 role tasks accounted for all 30 claims. Original login rechecks passed. No temporary HOME, refresh listener or task process remained.
- **Evidence.** Under local `artifacts/verification/p03/T09/`, check each workflow's `-site.jsonl` for version preflight and one click. The `-trace.json` file relates the machine and target branches. Join tasks, inputs and artifact digests in `-proof-*.json` to native events extracted by task and sequence in `-obs-*.json`. Keep only necessary fields and hash thread IDs and aliases. Search listings do not prove a source visit. Use the independent values and input digests in `expectations.json` to check the test process exit, original output and individual cases. External `control-*.json` records are separate controls. They cannot substitute for in-flow testing.
