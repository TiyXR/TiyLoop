# P01 acceptance · Local installation and independent operation

[Task plan](README.md) · [Deployment steps](../deployment.md) · [Overall acceptance](../acceptance.md) · [简体中文](../../../../zh-CN/development/loopforge/p01/acceptance.md)

**P01 passed all 17 checks and independent review.** Results cover the operator-assisted offline installation on Kylin and model-free runs at parent `b4135da` and fork `db16a44`. Later commit `c24ecec` updates instructions only.

P01 requires evidence for every check on the same candidate and a successful independent review before `PASS`. The table specifies expected behavior. Keep actual results and evidence with the candidate in the local verification report.

## Execution

- Complete 01–03 on the development side. Begin observing 16 at offline handoff. Verify the package, environment and legacy inventory, then run 04–08. Check 14 both before and after retirement. Observe 17 across startup, 09–13 and 15 in the same environment.
- In the workspace open **LoopForge demo project → Templates → Platform check · script & approval**. Use the [built-in workflow](https://github.com/Tencent/LoopForge/blob/v0.4.6/migrations/seed/001_public_catalog.sql#L11) `welcome-workflow` with `generic-docker`. Compare actual inputs, states and artifacts with the [upstream end-to-end test](https://github.com/Tencent/LoopForge/blob/v0.4.6/e2e/public/platform.spec.mjs#L83-L107). Read-only queries can supplement UI evidence.
- Use existing network facilities to make GitHub, its API, Actions artifact endpoints and GHCR unreachable within the test scope. Preserve LAN, SSH and local Docker access. Record scope, time window and evidence of unreachability. Distinguish development downloads from site access. Check for proxies and preexisting images that might hide missing package contents. Avoid host-wide firewall changes and disruption to other projects. An offline flag or lack of GitHub sign-in alone cannot establish independence.

## Acceptance table

| ID | Subject | Required observation | Minimum evidence |
| --- | --- | --- | --- |
| P01-01 | Fork | `TiyXR/LoopForge` is a public fork of Tencent's repository. Its default `codex/tiyloop` branch traces to `v0.4.6` commit `86bcbcd7cc033f259ff92d69694b8f1561e48445`. Rules, licensing and UI scope match the plan | Parent, visibility, branch, ancestry and change list |
| P01-02 | Submodule | Correct URL and branch in `.gitmodules`. The parent's `160000` entry from `git ls-tree HEAD -- integrations/loopforge` matches submodule HEAD and the fork candidate | Parent commit, gitlink, checked-out SHA and evidence the remote commit is retrievable |
| P01-03 | Build and packaging | A hosted Linux runner builds the selected commit for the target architecture. The workstation uses `regctl` to fetch missing GHCR content, reuse valid cached objects and export only the complete selected version. No release or deployment occurs | Job, architecture, commit, usage, image ID, manifest and [cache and download comparison](delivery-options.md) |
| P01-04 | Image handoff | Local package digest matches the manifest. Loaded platform and MySQL images match architecture, tags and IDs | Checksums, load results and image comparison |
| P01-05 | Infrastructure | Project-specific Rootless Docker runs on Kylin. Project, network, ports, volumes, socket and data paths match configuration | Versions, Rootless flag, nonsecret settings and mount comparison |
| P01-06 | Database | Fresh MySQL 8.4 is healthy, the migration exits successfully, and extensions, demo project and templates are available | Health, exit code, import results, project and template IDs |
| P01-07 | Platform | `GET /api/health?ready=1` succeeds. Running image ID and `/app/loopforge-commit` match the candidate | Health response, container and revision comparison |
| P01-08 | Local administrator | Sign in locally and open the demo project. After closing registration and recreating the platform container the administrator can still sign in and new users cannot register themselves | Redacted views, actual address, steps and elapsed time |
| P01-09 | Sandbox | Start a new run. A real Docker sandbox uses the candidate image to execute `prepare` successfully without model calls | Run ID, Docker creation and start events, image and node status |
| P01-10 | Initial artifact | View and download this run's `welcome` artifact at `reports/welcome.md`. Contents match the template | Artifact ID, digest and content check |
| P01-11 | Approval wait | Run stays `waiting` before approval, including after reopening. The `finish` node has not run and `completed` is absent | State, events and artifacts for the same run ID |
| P01-12 | Approval and continuation | Approve manually in the workspace. The same run resumes. Both `finish` and the run reach `succeeded` and `completed.md` is downloadable | Approval record, timeline and `completed` artifact digest |
| P01-13 | Persistence | Stop normally and restart offline. Retrieve the account, project, settings, completed run and approval. Both artifacts download with unchanged contents | Stop and start records, identifiers and digests before and after |
| P01-14 | Legacy retirement | Only the new stack runs under `$HOME/tiyloop/dev`. Old applications, dedicated databases and obsolete data are retired. No parallel old installation remains. Rootless Docker, shared resources and other projects are unaffected | Ownership and disposition list, resource and unrelated project state comparisons |
| P01-15 | Independent rerun | Complete another script, wait and approval cycle. Run IDs differ and each run retains its own artifacts | Mapping of runs, approvals and artifacts |
| P01-16 | Offline installation | Once delivered, the package alone suffices for import, initialization and first startup on a provisioned host. No external repository, online pull, source build or Actions callback is needed | Unreachability during installation, prior image inventory, installation log and local image sources |
| P01-17 | Independent operation | With GitHub and GHCR unavailable, start, sign in, execute scripts, approve, inspect history, download artifacts, restart and rerun | Unreachability during operation linked to records from 08–13 and 15 |

## Evidence, decisions and retests

Use existing tools for one redacted report per candidate. Record operator, time, environment, both commits, package digest, image IDs and offline conditions. For each check include expected and actual behavior, status, evidence location, defect and retest references. Capture setup step count, elapsed time, repeated inputs and operator interventions. Keep site records local and off GitHub.

Use `NOT_RUN` for unexecuted checks, `BLOCKED` for missing prerequisites, authorization or evidence, `FAIL` for an observed mismatch and `PASS` only when all criteria for the check are satisfied. Mark 16 or 17 `BLOCKED` without valid offline evidence. A demonstrated dependency on online access is a `FAIL`. Script success, upstream tests or manual advancement cannot establish acceptance alone.

Return defects to the owning [task](README.md). Keep prior results and retest affected checks after fixes. T07 reviews independently. T08 reports all 17 decisions and remaining limitations. Never combine passes from failed candidates or different versions to qualify a build.
