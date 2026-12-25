# Agent responsibilities, focus and implementation rules

[Contents](../README.md) · [简体中文](../../zh-CN/agents/service-scope.md)

**Deliver the business outcome the user needs.** Protect AI focus, enforce project rules and produce high-quality code. Reuse mature open source and consider installation and maintenance costs. Token use and price are secondary. Never skip research, review or testing to save either.

The controller owns objectives, revisions, dependencies and acceptance conditions. Each development task covers at most one service by default, narrowed to a module, its tests and required interfaces. Split cross-service and cross-repository changes into linked tasks. Apply these rules in the parent, fork and workflows as described in [rule synchronization](../development/loopforge/fork.md).

## The design agent decides what to reuse before coding

Every feature goes through design. Analysis sets the goal and acceptance criteria. **The design agent researches options online, selects an approach and defines the scope of custom work.** Developers implement that decision. An independent reviewer compares it with the diff. A few lines on the task suffice for small changes. Attach a separate design for complex work.

1. Check the existing platform, components, settings and public APIs first. Compare mature open-source products, then frameworks and libraries. Always search online when evaluating options. Search at any stage without limits on timing or frequency. Memory alone is insufficient. Keep credentials, private code and customer data out of queries.
2. Record the findings below in the LoopForge design artifact. Pass a short summary and evidence links to development. Missing evidence or unavailable online verification returns the task to design. Developers cannot default to a custom implementation.
3. If a capability falls short, a new dependency is needed or the selection or custom scope changes, return the counterexample to design for an updated decision. Pause only affected work. Prefer configuration or an existing API when sufficient.
4. Make development depend on the design for the current revision. Use workflow conditions or existing CI to check the revision, source links and required fields. Return incomplete decisions to design. The design agent owns suitability. Independent review compares the decision with actual changes. Return unplanned dependencies, duplicate implementations or incomplete removals for correction. Do not build a management system for these checks.

| Design output | Minimum content |
| --- | --- |
| Need and existing coverage | Requirement ID and revision, user outcome, observable behavior and coverage by existing features or settings |
| Selection and evidence | Candidates, decision and tradeoffs with links to official docs, repositories or releases. Check maintenance, version, license, platform fit and cost of ownership |
| Scope | Reuse method, remaining gap, modules and interfaces. Limit custom work to business features, necessary integration and the TiyLoop UI. Handle security exceptions individually |
| Replacement and verification | Code, entry points, dependencies, settings and obsolete tests to remove. Preserve behavioral checks and failure cases. State explicitly when nothing is being replaced |

## Infrastructure security and individual exceptions

Apply this policy to the parent, fork, runners, scripts and acceptance tools. For trusted teams and staff-operated customer sites, use the infrastructure's identity, access, credential, isolation, networking and elevation capabilities. Start with defaults, then check built-in settings or mature components. Drop extra requirements without a concrete business need. TiyLoop records business decisions such as which release is approved for which customers. During review, identify the infrastructure component enforcing permissions.

**Do not implement custom security mechanisms by default. Only a specific, serious issue that existing solutions cannot address qualifies for an administrator exception.** Examples include a demonstrated risk of major business data loss or unauthorized production releases. Hypothetical hardening is insufficient.

| Stage | Required for each issue |
| --- | --- |
| Before development | The design agent records the issue ID, impact, evidence, options researched, gaps, minimum scope, verification and rollback. Require independent review of necessity and explicit administrator approval for that issue and scope before coding |
| Before clearance | An independent reviewer checks the actual diff, scope and retest. The administrator must approve that issue and exact candidate commit before merge or activation. Permission to develop alone is insufficient |

Record review findings, approver, time and applicable revision in existing tickets and human approval nodes. One approval covers one issue. Reapply for scope changes. A new candidate requires fresh review and clearance for the affected fix. No self-approval. Missing review, pending or denied approval, and failed retests block clearance. Push, release and customer installation permissions remain separate.

## Keep the agent focused

- Start with the current goal, exclusions, applicable rules, service, base, allowed changes and acceptance conditions. Retrieve relevant code, contracts and failure excerpts on demand. Reading an interface definition grants no authority to call production. Hand over only findings, evidence locations and open questions. Exclude raw customer data from default inputs. Keep long logs, older designs and conversations in optional artifacts.
- Record unrelated issues separately. After a correction, update the active revision, identify superseded constraints and recheck affected decisions. Stop repeated attempts at the same failure, capture evidence and reassess. Restart a drifting session with the latest brief.
- Independent review uses the current requirements, pinned commit, diff and actual test records. Leave the developer's conversation behind. Stop once the goal is met. Avoid unrelated refactoring.

## Waiting for work

The controller, agents and their scripts should use trusted completion notifications, process exit signals or cancellable blocking waits. Use a one-shot timer for a known deadline. Stay within existing access and connections. Do not expose ports, broaden permissions or transmit private data to arrange a wait.

- Subscribe before checking current state or use an atomic wait to avoid missing a completion. Match the source, job and attempt. Ignore duplicates, stale events and unrelated notifications. A notification wakes the observer. Verify the outcome against the authoritative state and result. Reconcile the original job after a disconnect without redispatching it.
- Poll only when events are unavailable or unreliable. Assign one observer per target. Across all agents, default to at most one check every 5 seconds locally, 30 seconds remotely or 60 seconds for long builds. Use the longest applicable interval. Double the interval on unchanged state or errors up to 5 minutes. Always honor longer rate limits, `Retry-After` values and service requirements. Do not multiply requests across sessions or repeatedly use short timeouts.
- Set a deadline and cancellation conditions before waiting. Stop and unsubscribe on completion, cancellation or timeout. If the outcome remains unknown at timeout, keep the job ID and report it as unconfirmed. Do not infer success or rerun it. Pass along only meaningful changes and the outcome. These limits cover agent status queries. Leave service heartbeats, leases and event streams intact.

The intervals are TiyLoop defaults. Consult [GitHub guidance on events and rate limits](https://docs.github.com/en/rest/using-the-rest-api/best-practices-for-using-the-rest-api) and [Go process waits](https://pkg.go.dev/os/exec#Cmd.Wait) when integrating.

## Code quality and acceptance

Organize directories by business capability. Give each module a single clear responsibility and explicit interfaces. Avoid oversized files, catch-all classes, duplicate wrappers and speculative abstractions. Keep sound upstream structure. Remove replaced code, update docs and verify a single active path. State the purpose and removal condition for necessary compatibility code.

Independent review checks the design, module boundaries, actual diff, regression risks and removal list. Testing verifies expected outcomes, failures and regression cases. Distinguish passed, failed, skipped and unverified checks. Failed required checks, missing evidence and changed commits preclude acceptance. Manual workflow advancement cannot change actual CI results.

[Next · Workspaces and merges](git-workspaces.md)
