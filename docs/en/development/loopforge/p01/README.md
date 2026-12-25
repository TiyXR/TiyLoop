# P01 · From a LoopForge fork to local operation

[Architecture](../README.md) · [Fork](../fork.md) · [Deployment](../deployment.md) · [17 checks](acceptance.md) · [简体中文](../../../../zh-CN/development/loopforge/p01/README.md)

**P01 passed independent review with 17 checks at `PASS`.** The original plan follows. Next stage · [P02](../p02/README.md).

Install the team fork from an offline package on Kylin Linux. Exercise real sandbox scripts, human approval, artifact retention and restart. Use the demo project with fictional inputs only. Deliver a traceable candidate package, a usable local workspace and an acceptance report.

## Five decisions

| Decision | P01 scope |
| --- | --- |
| 1. Repositories | Public fork `TiyXR/LoopForge` based on Tencent `v0.4.6`. Default branch `codex/tiyloop`. The `TiyXR/TiyLoop` parent pins the commit at `integrations/loopforge` |
| 2. Build and delivery | GitHub serves TiyLoop development only. Manually trigger a hosted Linux runner. Reuse online content, fetch missing data for the selected version and assemble the complete offline package on the packaging workstation. The site needs no GitHub or GHCR connection |
| 3. Deployment | Use only `$HOME/tiyloop/dev`. Retire the old stack without retaining old applications, databases or a parallel environment. Migrate no old data. Reuse working Rootless Docker and Compose. Leave unrelated projects and the local Git archive intact |
| 4. UI | Validate the upstream interface unchanged. Document TiyLoop visual guidelines in the fork and defer the first UI customization to P10 |
| 5. Operations | Once the stage starts, set up the fork, branches, single submodule checkout, build, deployment, local development administrator, model-free checks and same-scope fixes and retests. Confirm each push with the user. Decide out-of-scope deletions, host reboots, releases and customer installations separately |

P01 excludes Codex, customer source, JAWorld, native Windows CI and new orchestration systems. Reuse upstream scripts, CI and system tools. Keep configuration changes minimal. Apply the [design and review rules](../../../agents/service-scope.md) to gaps.

**Use [GHCR + regctl](delivery-options.md) as the preferred route.** Reuse online content by digest. Fetch missing content on Windows and export offline from the manifest. P01-03 checks cache reuse and packaging, P01-04 checks the handoff, and P01-16 and 17 verify independent installation and operation.

## Tasks and dependencies

The controller maintains the objective, candidate and acceptance record. Give each agent its scope, relevant files and evidence only. Assign one writer per workspace. Local tools use project credentials. Keep them out of prompts and CI.

| Task | Owner | Prerequisite | Work and output | Checks |
| --- | --- | --- | --- | --- |
| P01-T01 | Design agent | Stage start | Research upstream, licensing, workflows and reuse online. Inspect host, architecture, storage, legacy resource ownership and offline test conditions read-only. Record gaps and scope | Baseline for 01, 05, 14, 16, 17 |
| P01-T02 | Repository agent | T01 | Follow the [fork plan](../fork.md). Set up branches, review rules, licenses and UI scope. Integrate configuration as authorized and record the shared fork revision | 01 |
| P01-T03 | Integration agent | T02 | Register only the submodule and parent changes. Check URL, tracking branch, gitlink and checkout. Deliver the parent candidate commit | 02 |
| P01-T04 | CI agent | T02 | Pin revision and architecture, run the hosted build and publish candidate artifacts to GHCR. Export the selected package with `regctl` on the workstation. Record job, usage, download bytes, disk peaks, image IDs, digests and notices | 03, 04 |
| P01-T05 | Deployment agent | T03 and T04 agree | Verify package and preflight records first. Follow the [deployment steps](../deployment.md) to replace the old stack in place, install offline, initialize the local administrator and verify retirement | 04–08, 14, 16 |
| P01-T06 | Verification agent | T05 ready | Run the built-in template in a browser. Check sandbox, pause and approval, artifacts, restart, independent rerun and continued independence from GitHub | 08–13, 15, 17 |
| P01-T07 | Independent reviewer | T05 and T06 evidence ready | In a fresh session review commits, images, offline conditions, installation records, approval transitions, persistence and cleanup scope. Report counterexamples and gaps | Independent review of 01–17 |
| P01-T08 | Controller | T07 | Consolidate results, defects, responsible tasks, retest scope and final report. Determine P02 readiness | Summary of 01–17 |

T03 and T04 can run in parallel. T02 prepares the manual workflow on the default branch. T04 validates the build. Changes to build configuration return to T02 for a new fork commit. Recheck T03 and T04 together. Never share a parent pointer to a commit available only on a developer machine.

## Failures and exit criteria

- Route failures to the owning task with counterexamples and short log excerpts. Recheck affected cases after any commit, image or environment change. Retain prior results and repeat independent review.
- Begin P01-16 observation before installation. P01-17 covers startup, restart and routine use. Arrange evidence collection before the first deployment.
- Require all [17 checks](acceptance.md) to pass before P02. Record blockers otherwise. P01 establishes no claim about model access, full fault recovery or site upgrade and rollback. Starting subsequent stages remains a separate action.
