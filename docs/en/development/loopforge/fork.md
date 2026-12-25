# LoopForge fork, repository reference and interface

[Architecture](README.md) · [Contents](../../README.md) · [简体中文](../../../zh-CN/development/loopforge/fork.md)

**TiyLoop owns a long-lived development branch and its own interface.** Use a team GitHub fork and reference its development branch from the main repository through a Git submodule. Each deliverable pins one verified revision. The organization, paths and names below are proposals. No remote fork or submodule has been created as part of this plan.

## Repository boundaries

| Location | Proposed convention | Responsibility |
| --- | --- | --- |
| Tencent upstream | `upstream = Tencent/LoopForge` | Read-only source of releases and fixes. Start at [v0.4.6](https://github.com/Tencent/LoopForge/releases/tag/v0.4.6), commit `86bcbcd7cc033f259ff92d69694b8f1561e48445` |
| Team fork | `origin = TiyXR/LoopForge`, branch `codex/tiyloop` | Start from that tag. Maintain UI changes, required integration points and regression tests. Use `codex/lf-<task>` for individual changes |
| TiyLoop repository | `integrations/loopforge` | Own business services, deployment, contracts, documentation and the submodule reference. Keep its own `origin` unchanged |

Proposed `.gitmodules` entry, subject to confirming ownership, visibility and URL before setup.

```ini
[submodule "loopforge"]
    path = integrations/loopforge
    url = https://github.com/TiyXR/LoopForge.git
    branch = codex/tiyloop
```

- [`branch`](https://git-scm.com/docs/gitmodules) selects the branch for an explicit update. The gitlink records the exact commit. When the checkout is authorized and needed, use [`git submodule update --init --checkout -- integrations/loopforge`](https://git-scm.com/docs/git-submodule). Compare the `160000` entry in `git ls-tree HEAD -- integrations/loopforge` with the module's `HEAD`. Keep `--remote` out of normal builds and deployments.
- Start fork edits on a task branch. Avoid committing on a detached submodule HEAD. Assign one writer per task. Link separate commits and reviews with one issue ID. The parent stores only the reference and its own changes.
- Local trials can run at exact revisions. With push approval, make the fork commit reachable from the shared branch and check CI can fetch it before sharing the parent pointer. Record upstream tag, fork commit, parent commit and image digest together.

## A TiyLoop interface

Concentrate brand assets, theme and navigation in the fork's [`web/`](https://github.com/Tencent/LoopForge/tree/v0.4.6/web). Organize information around [business workflows](../../overview/product.md), prioritizing Chinese while retaining English. Confirm detailed colors and component styles during design.

| Surface | Customize | Reuse |
| --- | --- | --- |
| Sign-in and workspace | Identity, typography, colors, spacing, navigation, selected product and maintenance line, pending decisions | Existing login, team and project support |
| Task and run details | Highlight objective, scope, role, blockers, commit, tests and approvals. Collapse long logs | Designer, events, artifacts, rework and retry |
| Customers and delivery | Organize views around customers, issues, versions, rollout and actual activation | Business records from TiyLoop APIs linked to the same run |

Provide one navigation model. Use theme entry points and dedicated styles. Keep business policy in the parent repository. Separate UI changes from upstream merges. Preserve the [MIT license and third-party notices](https://github.com/Tencent/LoopForge/blob/v0.4.6/LICENSE), use original brand assets and reuse upstream scheduling, login and approval behavior.

## Keep the repositories and roles aligned

The parent's [AGENTS.md](../../../../AGENTS.md) and [design and review rules](../../agents/service-scope.md) define common requirements. [Codex loads instructions along the project path](https://developers.openai.com/codex/guides/agents-md/). A standalone fork session cannot rely on the parent's files. Apply the following when setting up the fork.

| Location | Action |
| --- | --- |
| Fork `AGENTS.md` | Preserve upstream engineering, directory, test and contribution rules. Summarize design before coding, online research, individual security exceptions, service scope, quality and Git rules. Reference the parent policy commit and document paths so a standalone session need not read the whole parent |
| Fork `design.md` and `AGENTS.md` | Where [upstream UI instructions](https://github.com/Tencent/LoopForge/blob/v0.4.6/AGENTS.md#L80-L86) conflict with TiyLoop visuals, explicitly use TiyLoop branding, layout and component guidelines. Override only conflicting visual requirements. Preserve engineering rules and licenses |
| LoopForge roles and tasks | Reference the same rule version and the short requirements for each role. Include the current objective, requirement revision, repository, base, service scope and acceptance conditions on the task |

Use the parent commit defining the rules as their version. A submodule pointer update alone requires no matching edit to the fork's policy version. At setup, after policy changes and during upstream integration, start separate clean sessions in the parent and fork. Check the actual instructions, roles and active requirements in P03 and P04. Pause affected development until missing, stale or conflicting rules are corrected and retested.

## Selective upstream updates

1. **Choose an update.** Consult [releases](https://github.com/Tencent/LoopForge/releases) and [upgrade notes](https://github.com/Tencent/LoopForge/blob/v0.4.6/CHANGELOG.md). Evaluate relevant fixes, features and critical patches. Never automatically track upstream main.
2. **Integrate separately.** Fetch tags in the fork. Inspect diffs, APIs, runners, migrations, licenses and local UI changes. Branch `codex/lf-sync-<version>` from `codex/tiyloop` and merge the selected tag with its history. Document the source of any urgent single-commit backport. Never overwrite the maintained branch. See [GitHub fork synchronization](https://docs.github.com/en/pull-requests/how-tos/work-with-forks/syncing-a-fork).
3. **Resolve conflicts.** Reconcile upstream behavior with local requirements, especially navigation, styling, translations, sign-in, approval and APIs. Recheck both rule files and role versions and rerun the P03 and P04 policy cases. Run upstream checks, affected [P01–P10 cases](acceptance.md) and UI regressions. Compare desktop and narrow layouts with the same login, task, run, approval and error scenarios. Record versions, screenshots and blockers.
4. **Promote or revert.** After review and authorization, merge into the fork branch, verify its final image, then update the parent pointer separately. On failure keep the old pointer. After cutover revert the pointer with a new commit and restore the matching image. Resolve incompatible data using the [recovery plan](deployment.md) before starting the old program.

---

[← Architecture](README.md) · [Deployment →](deployment.md)
