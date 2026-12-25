# TiyLoop development architecture

[TiyLoop](../../../../README.md) · [Contents](../../README.md) · [简体中文](../../../zh-CN/development/loopforge/README.md)

**TiyLoop will maintain its own fork of Tencent LoopForge.** This is a design baseline for a fresh start. P01–P10 have not run. The implementation through 1B.4 is archived locally. This repository currently holds design documents and development rules. Fork integration and deployment are pending.

| Decision | Guide |
| --- | --- |
| How to customize the interface, refer to the fork and take upstream changes | [Fork and interface](fork.md) |
| How to prepare the Kylin and Windows environment | [Deployment](deployment.md) |
| When the platform can develop TiyLoop | [P01–P10 validation and acceptance](acceptance.md) |

## Product scope

TiyLoop serves small and midsize teams, including customer sites operated by our staff. Keep the [path from feedback to on-site verification](../../overview/product.md). Prioritize focused AI context, enforceable engineering rules and verifiable code quality. Split business logic by responsibility. A service remains the default upper bound for one development agent. Deploy existing products independently and write only the missing business features and necessary integrations.

```mermaid
flowchart TD
    U[Maintainers and developers] --> UI[TiyLoop workspace in the fork]
    UI --> B[TiyLoop business services]
    UI --> L[LoopForge workflows and approvals]
    B -->|Issue and objective revision| L
    L -->|Run state and artifact references| B
    L --> A[Roles and Codex environment]
    A --> G[Git task branch and review]
    G --> CI[Existing CI]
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

1. Analysis produces the objective, exclusions, service and acceptance conditions. Add design for complex work. Split cross-service changes into dependent tasks.
2. Development works on the task branch and hands over the commit, change summary, risks and files to inspect. An independent reviewer examines the pinned diff in a fresh session.
3. Testing specifies cases and checks real CI results. Scripts perform deterministic checks. Return only counterexamples and essential log excerpts. Retest and review the corrected commit before a human accepts it.
4. The [prompt builder](https://github.com/Tencent/LoopForge/blob/v0.4.6/internal/engine/prompt.go#L122-L149) includes run input and [nonempty direct predecessor outputs](https://github.com/Tencent/LoopForge/blob/v0.4.6/internal/engine/prompt.go#L179-L189). Keep handoffs short. Store long logs, raw material and earlier discussions as optional artifacts. State which instruction a correction supersedes. P04 checks what actually reached the model.

## Selection and transition

- Use [LoopForge v0.4.6](https://github.com/Tencent/LoopForge/releases/tag/v0.4.6) as the first reference. Reuse roles, execution, workflows and approvals. Learn from [Symphony's isolated issue workspaces](https://github.com/openai/symphony/blob/v0.0.3/elixir/README.md). Keep Symphony, Temporal and a second dispatch queue out of this path.
- Follow the [implementation rules](../../agents/service-scope.md). Research mature open source online. Delegate identity, credentials, access, isolation, network policy and elevation to infrastructure. Reconsider a missing capability or choose an existing provider. Never build security mechanisms into product code, scripts or tests.
- The new baseline excludes the former scheduler, messaging, runners, Codex executor, evidence service and trial scripts. Recover useful behavioral checks as needed. Keep one active implementation per operation. The repository reset leaves deployed systems and databases untouched. Decide cutover, data treatment and initial feature work after P01–P10.
- For gaps, check upstream fixes, configuration and existing CI first. Revisit product selection only if necessary. Retain the local archive for comparison and leave 1B.4 paused.

---

[← Product](../../overview/product.md) · [Fork and interface →](fork.md)
