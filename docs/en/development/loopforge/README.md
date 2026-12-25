# TiyLoop development architecture

[TiyLoop](../../../../README.md) · [Contents](../../README.md) · [简体中文](../../../zh-CN/development/loopforge/README.md)

**TiyLoop maintains its own fork of Tencent LoopForge.** P01, [P02](p02/acceptance.md) and [P03](p03/acceptance.md) passed. The Kylin platform verified single-node read-only tasks and five-role workflows on a personal Windows Runner. [P04](p04/README.md) will test focus and correction. The parent pins the fork as a submodule and contains the [offline packaging tools](../../../../tools/delivery/README.md). The implementation through 1B.4 is archived locally.

| Decision | Guide |
| --- | --- |
| How to customize the interface, refer to the fork and take upstream changes | [Fork and interface](fork.md) |
| How to prepare the Kylin and Windows environment | [Deployment](deployment.md) |
| How to deliver the first offline package, assign tasks and decide acceptance | [P01 plan](p01/README.md) · [17 checks](p01/acceptance.md) |
| How to support Windows execution and reuse Codex sign-in | [P02 plan](p02/README.md) · [Port](p02/windows-runner.md) · [Login](p02/codex-login.md) · [18 checks](p02/acceptance.md) |
| How to validate designs before coding and coordinate five roles | [P03 plan](p03/README.md) · [Roles](p03/roles.md) · [Design checks](p03/design-gate.md) · [24 checks](p03/acceptance.md) |
| How to protect agent focus and correct drift | [P04 plan](p04/README.md) · [Inputs and handoffs](p04/focus.md) · [Corrections](p04/correction.md) · [Workbench](p04/workbench.md) · [24 checks](p04/acceptance.md) |
| When the platform can develop TiyLoop | [P01–P10 validation and acceptance](acceptance.md) |

## Product scope

TiyLoop serves small and midsize teams, including customer sites operated by our staff. Keep the [path from feedback to on-site verification](../../overview/product.md). Prioritize focused AI context, enforceable engineering rules and verifiable code quality. Split business logic by responsibility. A service remains the default upper bound for one development agent. Deploy existing products independently and write only the missing business features, necessary integrations and TiyLoop UI.

## Development and local operation

GitHub and Actions support TiyLoop's own development. Build from a pinned revision. Delivery staff fetch missing content, assemble the selected version on the packaging workstation, verify it and hand it to local administrators. Deployment, product management and agent scheduling stay local. The diagram shows the path for managed products. Git, CI, runners, identity and storage use local services. Configure model access separately. See [local independence](../../overview/product.md).

```mermaid
flowchart TD
    U[Maintainers and developers] --> UI[TiyLoop workspace in the fork]
    UI --> B[TiyLoop business services]
    UI --> L[LoopForge workflows and approvals]
    B -->|Issue and objective revision| L
    L -->|Run state and artifact references| B
    L --> A[Roles and Codex execution on Windows or Linux]
    A --> G[Local Git branch and review]
    G --> CI[Local CI]
    CI --> W[Native Windows builds and tests]
    CI --> X[Linux and container tests]
    CI -->|Results for the exact commit| B
    B --> R[Releases, customer rollout and verification]
```

## Ownership

| Fact or action | Owner | Integration |
| --- | --- | --- |
| Products, customer problems, objectives, maintenance lines and acceptance criteria | TiyLoop business services | Record the revision, service, base commit, allowed inputs and exclusions. Send a concise brief |
| Roles, models, rules, workspaces, dispatch, interruption, rework and human gates | Self-hosted LoopForge | Link issue, task, run and node IDs through the [public API](https://github.com/Tencent/LoopForge/blob/v0.4.6/docs/api/README.md). Retrieve details on demand. No cross-database writes |
| Branches, diffs, commits, pull requests and merge history | Git and the repository host | Bind tests and reviews to commits. Follow [workspace rules](../../agents/git-workspaces.md) and confirm pushes with the user |
| Native Windows tools, Linux tests, build status and artifacts | Existing CI and artifact storage | Reference jobs, commits, logs and artifact digests. Run .NET and Unreal Engine through CI |
| Release decisions, recipients, installation consent and effective versions | TiyLoop business services and product adapters | Separate development acceptance, release approval and installation. Use existing remote tools, then report the application and plugin versions actually loaded |

Follow one chain from business task revision to issue, task, run, branch and commit, CI job, review and acceptance. Store retrievable IDs and links. SSE refreshes the view. Reconcile against the source after reconnecting. Dispatch acceptance, model output and node completion alone cannot establish acceptance. Resolve uncertain effects by original ID before dispatching or pushing again.

## Workflow and focus

The workflow defines five roles. Every feature requires design. The controller schedules nodes and dependencies against the current revision. Use LoopForge's [role configuration](https://github.com/Tencent/LoopForge/blob/v0.4.6/docs/api/registry.md#L93-L100), workflows and existing CI to apply the [design and review rules](../../agents/service-scope.md). P03 verified that development cannot begin without a valid design. A reminder in a developer prompt is insufficient.

1. **Analysis** defines the objective, exclusions, service and acceptance conditions. Split cross-service work into linked tasks.
2. **Design** is a required predecessor to development. Research existing capabilities and mature open source online. Provide the choice with sources, custom scope, removal list and verification plan. Brief decisions suffice for small changes. Return incomplete, stale or unsupported decisions to design before dispatch. Skip coding when configuration suffices.
3. **Development** implements the decision on the task branch. Return unsuitable choices or new dependencies to design. Hand over the commit, changes, risks and files to inspect.
4. **Independent review** checks the pinned diff against the design, quality expectations and removal list in a fresh session. Record unrelated issues separately.
5. **Testing** compares actual CI results against acceptance criteria. Return only counterexamples and necessary log excerpts. Retest and review the corrected commit. Human acceptance requires real results even if someone manually advances a node.

The [generic prompt builder](https://github.com/Tencent/LoopForge/blob/v0.4.6/internal/engine/prompt.go#L122-L149) includes run input and [nonempty direct predecessor outputs](https://github.com/Tencent/LoopForge/blob/v0.4.6/internal/engine/prompt.go#L179-L189). The [Windows role path](p04/technical.md) selects its own handoff artifacts. Both should pass only current conclusions and references. Record which requirement a correction supersedes. Stop and reassess after two consecutive failures with the same cause. P04 uses [three comparison groups](p04/experiments.md) to check client input, controlled reads and behavior.

## Selection and transition

- Use [LoopForge v0.4.6](https://github.com/Tencent/LoopForge/releases/tag/v0.4.6) as the first reference. Reuse roles, execution, workflows and approvals. Learn from [Symphony's isolated issue workspaces](https://github.com/openai/symphony/blob/v0.0.3/elixir/README.md). Keep Symphony, Temporal and a second dispatch queue out of this path.
- Use infrastructure for identity, credentials, access, isolation, network policy and elevation. Revisit requirements, configuration or existing providers first. Only a serious unresolved issue may enter the [security exception process](../../agents/service-scope.md). Each issue needs independent review and administrator approval before development. Retest, independent review and individual administrator clearance of the exact candidate must precede use.
- The new baseline excludes the former scheduler, messaging, runners, Codex executor, evidence service and trial scripts. Recover useful behavioral checks as needed. Keep one active implementation per operation. P01 retired the old development stack in the sole `$HOME/tiyloop/dev` directory, retained Rootless Docker and migrated no old data. Keep the local Git archive for reference.
- After P01–P05 pass, go straight to P10 for a small TiyLoop change. Once P10 passes, continue similar work while validating P06–P09 in parallel. Decide wider adoption and customer rollout after all ten pass.
- For gaps, check upstream fixes, configuration and existing CI first. Revisit product selection only if necessary. Retain the local archive for comparison and leave 1B.4 paused.

---

[← Product](../../overview/product.md) · [Fork and interface →](fork.md)
