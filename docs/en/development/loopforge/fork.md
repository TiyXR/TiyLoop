# LoopForge fork, repository reference and interface

[Architecture](README.md) · [Contents](../../README.md) · [简体中文](../../../zh-CN/development/loopforge/fork.md)

**Use a public GitHub fork in the TiyXR organization.** Track its development branch and pin a commit for each delivery. [GitHub fork visibility rules](https://docs.github.com/en/pull-requests/reference/forks) keep a fork of a public project public. Both repositories serve TiyLoop development only. The [team branch](https://github.com/TiyXR/LoopForge/tree/codex/tiyloop) is the default. See [.gitmodules](../../../../.gitmodules) for the registered submodule.

## Repository boundaries

| Location | Convention | Responsibility |
| --- | --- | --- |
| Tencent upstream | `upstream = Tencent/LoopForge` | Read-only source of releases and fixes. Start at [v0.4.6](https://github.com/Tencent/LoopForge/releases/tag/v0.4.6), commit `86bcbcd7cc033f259ff92d69694b8f1561e48445` |
| Team fork | `origin = TiyXR/LoopForge`, default long-lived branch `codex/tiyloop` | Keep `main` for upstream reference. Start the maintained branch at the commit behind the tag above. Use `codex/lf-<task>` for changes |
| TiyLoop repository | `integrations/loopforge` | Own business services, deployment, contracts, documentation and the submodule reference. Keep its own `origin` unchanged |

## First integration in P01

1. Check organization permissions, visibility and name availability. Use GitHub's native fork and verify that its parent is `Tencent/LoopForge`. Set `upstream`, fetch `v0.4.6` and check `git rev-parse 'v0.4.6^{commit}'` to resolve the annotated tag to its commit.
2. Keep one authorized local checkout under `integrations/loopforge` in the parent. Allow about 1 GiB and check actual space before checkout. Use `codex/lf-p01` for rule and build configuration changes. Preserve engineering constraints, MIT license and third-party notices. Keep the upstream interface unchanged in P01. Schedule the first real UI change for P10.
3. Once authorized, integrate and push the initial configuration to `codex/tiyloop` and set it as the fork's default branch. Review upstream workflow triggers and permissions, enabling only the required build. Put the [manually triggered workflow](https://docs.github.com/en/actions/how-tos/manage-workflow-runs/manually-run-a-workflow) on the default branch. Freeze the same commit for parent and CI.
4. Register the following `.gitmodules` and gitlink on the parent's development line. Reuse the checkout. T03 checks the pointer and T04 builds the image. Reconcile them before delivery under the [P01 plan](p01/README.md).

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
| Fork `AGENTS.md` | Preserve upstream engineering, directory, test and contribution rules. Summarize design before coding, online research, individual security exceptions, service scope, event waits, polling limits, quality and Git rules. Reference the parent policy commit and document paths so a standalone session need not read the whole parent |
| Fork `design.md` and `AGENTS.md` | Where [upstream UI instructions](https://github.com/Tencent/LoopForge/blob/v0.4.6/AGENTS.md#L80-L86) conflict with TiyLoop visuals, explicitly use TiyLoop branding, layout and component guidelines. Override only conflicting visual requirements. Preserve engineering rules and licenses |
| LoopForge roles and tasks | Reference the same rule version and the short requirements for each role. Include [waiting rules](../../agents/service-scope.md#waiting-for-work) for roles that wait. Hand off the observer, original job and attempt IDs, event source, deadline and fallback interval. Include the current objective, requirement revision, repository, base, service scope and acceptance conditions on the task |

Use the parent commit defining the rules as their version. A submodule pointer update alone requires no matching edit to the fork's policy version. At setup, after policy changes and during upstream integration, start separate clean sessions in the parent and fork. Check the actual instructions, roles and active requirements in P03 and P04. Pause affected development until missing, stale or conflicting rules are corrected and retested.

## Selective upstream updates

1. **Choose an update.** Consult [releases](https://github.com/Tencent/LoopForge/releases) and [upgrade notes](https://github.com/Tencent/LoopForge/blob/v0.4.6/CHANGELOG.md). Evaluate relevant fixes, features and critical patches. Never automatically track upstream main.
2. **Integrate separately.** Fetch tags in the fork. Inspect diffs, APIs, runners, migrations, licenses and local UI changes. Branch `codex/lf-sync-<version>` from `codex/tiyloop` and merge the selected tag with its history. Document the source of any urgent single-commit backport. Never overwrite the maintained branch. See [GitHub fork synchronization](https://docs.github.com/en/pull-requests/how-tos/work-with-forks/syncing-a-fork).
3. **Resolve conflicts.** Reconcile upstream behavior with local requirements, especially navigation, styling, translations, sign-in, approval and APIs. Recheck both rule files and role versions and rerun the P03 and P04 policy cases. Run upstream checks, affected [P01–P10 cases](acceptance.md) and UI regressions. Compare desktop and narrow layouts with the same login, task, run, approval and error scenarios. Record versions, screenshots and blockers.
4. **Promote or revert.** After review and authorization, merge into the fork branch, verify its final image, then update the parent pointer separately. On failure keep the old pointer. Developers revert the pointer in a new commit. Sites restore matching local packages and settings after checking database compatibility under the [recovery plan](deployment.md), without fetching an old version from GitHub.

---

[← Architecture](README.md) · [Deployment →](deployment.md)
