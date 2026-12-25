# Port and deploy the native Windows Runner

[P02 plan](README.md) · [Login reuse](codex-login.md) · [Checks](acceptance.md) · [Deployment baseline](../deployment.md) · [简体中文](../../../../zh-CN/development/loopforge/p02/windows-runner.md)

**Deliver** an `agentflow-runner.exe` for the current Windows user session and a compatible Linux platform. The first Windows x64 build advertises only verified Codex capabilities. Preserve existing Linux behavior. Reuse upstream arguments, protocols, task identifiers and events where possible.

## T01 findings and user decision

The Linux Runner built on Tencent v0.4.6. The Windows build failed on file locks, links and metadata. Reuse [Jian-debug’s Windows changes](https://github.com/Jian-debug/LoopForge/commit/b18ce22e06fb9378ab7750258f3da02d23e97f58), which [integrate three community proposals](https://github.com/Jian-debug/LoopForge/commit/ccdcfcc1081c57666f465ba3115ebf7bfa7010fb) and [incorporate Tencent v0.4.6](https://github.com/Jian-debug/LoopForge/commit/d0fb99949e408bc2c497d6c94864ac0aaf0176e1). Retain the team fork, [license](https://github.com/Jian-debug/LoopForge/blob/b18ce22e06fb9378ab7750258f3da02d23e97f58/LICENSE) and attribution.

- A Go 1.26.12 overlay of the same 50 paths compiled both amd64 targets. Port only the necessary process, file, lock, Gate and login persistence changes with their tests. Preserve the existing task event protocol. Exclude Codeup, generic direct execution, extra shell entry points, installers and community workflows.
- The built-in MXC read-only profile could read two synthetic markers outside the workspace. A [named permission profile](https://learn.chatgpt.com/docs/permissions) with just minimal system and task directory reads allowed the fixture read and denied both marker reads and writes. Repeat this in the Runner and prevent fallback.
- The design estimate of 85 hours includes one fix, retest and re-review cycle. Development paused at the original 10 person-day limit. The user approved this approach and **11 person-days (88 hours)** in total. Re-estimate at the end of T04. Keep all 18 checks and the existing real-call authorization boundary.

## T02–T03 integration results

- T02 built the Windows x64 and Linux amd64 Runner and Gate binaries and the Linux platform from one fork commit. A standard Windows user could not create symbolic links. The Codex path without external assets uses a generated configuration directory. The skipped symbolic link case still needs follow-up.
- T03 reused personal machine registration, heartbeats, leases and run records. A real Windows machine bound to the Kylin workbench, stopped, timed out and reconnected with the same ID. Detection alone leaves Codex unavailable and the generic native sandbox unadvertised. Direct terminal and Codex requests, increased concurrency and forced activation were all rejected. The positive dispatch case reached claim only in a synthetic test. Actual execution remains unverified.
- The development environment mounted the incremental platform binary read-only over the original P01 image. Recreating the container required fresh checks of executable labels in the local VFS layer. On similar Kylin installations, confirm the queue is empty and the database is compatible. Create the container using [Compose `--no-start`](https://docs.docker.com/reference/cli/docker/compose/up/). Use the site's approval process to verify the source and digest of each required program, health probe and dependency before startup. Keep health checks and host policy intact. If old probes are waiting, confirm they have exited before recovering the same container.
- These are interim results. Repeat the checks on the same delivery candidate after T06 freezes both repositories. Keep site evidence local.

## T04 model-free checks and effort review

The native Codex 0.179.0 CLI used a named MXC permission profile on Windows. With an empty sign-in environment it read a file with Chinese characters and spaces in its path. Access to outside markers and the temporary HOME was denied, as were writes. The material digest stayed unchanged. An invalid permission profile stopped execution. A machine without MXC components remains untested. An ephemeral App Server thread loaded only the built-in Gate, which rejected invalid and duplicate submissions. Controlled cancellation through the local test platform removed the process tree and temporary HOME. A zero exit from the Windows probe still ended the task with unverified login. Real inference and cross-machine checks on the final package remain pending.

| Scope | Equivalent hours |
| --- | ---: |
| T01–T04 design, build, platform integration and runtime verification | 9 + 5 + 11 + 14 = 39 |
| T05 local sign-in, verified model catalog, execution wiring, Gate and same-session evidence | 14 |
| T06–T10 freeze, real call, negative cases, Linux regression, independent review and report | 9 + 4 + 13 + 5 + 2 = 33 |
| One future fix, retest and re-review cycle | 8 |
| **Total estimate** | **94** |

The T04 forecast exceeded the previous 88-hour limit. Development paused before T05. The user approved continuing with a **12 person-day (96 hour)** cumulative limit and all 18 checks. This historical limit was lifted after the third attempt in T07. Estimates reflect engineering effort and exclude approval and job queue delays.

T05 must check official records for the same session before removing the temporary HOME. The [Codex completion event](https://github.com/openai/codex/blob/rust-v0.179.0/codex-rs/exec/src/exec_events.rs#L41-L53) carries usage. The [LoopForge adapter](https://github.com/Tencent/LoopForge/blob/v0.4.6/internal/runtime/protocol.go#L249-L256) can fill a missing field with the requested model. Detect [model reroutes](https://github.com/openai/codex/blob/rust-v0.179.0/codex-rs/exec/src/event_processor_with_jsonl_output.rs#L675-L689). Follow [layered verification for check 11](codex-login.md). Missing CLI turn evidence means BLOCKED. A fallback is a FAIL and stops dispatch.

## T06 candidate and site checks

- Parent `eab2e62617f679fc7255d296cf4ac7900f875200` pins Fork `868662c042bbb64c631c5e87079080320a610ee2`. The [platform image build](https://github.com/TiyXR/LoopForge/actions/runs/51774736457/attempts/1) passed for offline candidate `0.1.0.1`. The Windows Runner and Gate were built locally from that Fork commit. After checking commits and digests, the operator replaced only the Kylin platform container and removed the temporary binary mount. The MySQL image and container and both P01 Runs were retained. For future Compose recreation, set `LOOPFORGE_IMAGE` explicitly and verify the isolated execution image and execution permissions.
- The demo project initially had no members. The sole machine owner joined as a regular member and shared the personal machine with that project under upstream rules. Project ownership and the default LOOP stayed unchanged. Windows tasks remain restricted to the machine owner.
- One probe returned success with an empty catalog on immediate readback at an accelerated three-second heartbeat. A late heartbeat is a possible cause, still unconfirmed. Use the default 30-second interval and verify the owner view and catalog after the next heartbeat. Stop dispatch if the catalog disappears or the identity differs. The owner must verify again. T08 repeated the three-second configuration on the same machine. Both the immediate check and the check about 32 seconds later retained nine models and six effort levels. This run did not reproduce the issue. An intermittent timing problem remains possible.
- Estimated effort through T06 is 64 hours, including two hours from the fix and retest reserve in T05 and T06. T07–T10 account for 24 more hours. With six hours still in reserve, the total forecast is 94 hours. The limit and acceptance scope are unchanged.

## T07–T10 candidates and effort

- Parent `92ad8f2` pins fork `d7aa4a5f`, matching the [Linux build](https://github.com/TiyXR/LoopForge/actions/runs/51782510907) and offline package `0.1.0.3`. All five Windows and Linux binaries had identical digests before and after the pin. All 49 top-level Windows tests passed three times.
- A local fixture with fixed responses, a Chinese path and no sign-in fed the official CLI 0.179.0 JSONL directly to the parser with the matching Gate. Only live Windows tasks [expose the Gate directly](https://github.com/openai/codex/blob/rust-v0.179.0/codex-rs/core/tests/suite/code_mode.rs#L1189-L1229). The adapter pairs wrapper, read and Gate events by ID and still requires exact material and answer checks. It recognizes only the observed PowerShell 7 warning and uses the existing [x/text](https://github.com/golang/text/blob/v0.44.0/encoding/simplifiedchinese/gbk.go) dependency to check the temporary HOME for this run. Other locales and tool forms may be rejected.
- Estimated effort after the first three attempts reached 75–76 hours. T08–T10 require an estimated 20 more hours. One comparable fix and retest adds about four hours, bringing the forecast to 99–100 hours. The former 96-hour limit triggered a pause before a fourth fix. The user then lifted the P02 effort cap, retained all 18 checks and effort reporting, and authorized continuation.
- Parent `1fbf77d`, fork `24769fd6`, the [Linux build](https://github.com/TiyXR/LoopForge/actions/runs/51785962209) and offline package `0.1.0.4` match on attempt four. All 49 Windows tests passed three times. Cleanup on the same machine followed owner discovery. Temporary HOME, listeners and runner processes were gone and the original sign-in matched. The observer verified state after claim, completion and cleanup notifications. P04 still requires separate validation.
- Attempt four added an estimated 4–6 person-hours for API research, diagnostics, review, regression, waiting logic, role version correction, deployment and live checks. Cumulative effort reached 79–82 hours. T08–T10 still account for about 20 more hours. Resolving attribution requires a separate estimate.

### Final candidate and regression

- Attempt five paired parent `bdd1609` and fork `b9d34b99` with the [Linux build](https://github.com/TiyXR/LoopForge/actions/runs/51796054327) and offline package `0.1.0.5`. Two builds with Go 1.26.12 produced identical digests for five binaries. The Windows x64 Runner and Gate are verified and delivered separately from the Linux package.
- All 52 Windows tests passed three times. All 10 Kylin cases passed. Two initially failed because the test directory lacked Gate. The same tests passed with the matching Gate binary. Two model-free workflows covered scripts, manual approval, artifact download and retention across an offline platform restart. The binding remains. The Windows Runner and temporary tunnel are stopped. The Kylin platform and database remain running.
- All 34 targeted workbench tests passed. The full web suite had 740 passes, one failure and one skip in 742 tests. The timing issue between closing the drawer and positioning the canvas in `flow-designer.test.mjs` was reproduced with the upstream base viewport logic. The conditional-routing integration test lacked its opt-in service. Both fall outside P02. The full suite remains unsuccessful.
- Upstream research and the one-off Rust check after attempt four added about 4–6 equivalent person-hours, reaching 83–88. Layered verification and live retesting added 7–10, reaching 90–98. T08 took an estimated 11–13, reaching 101–111. T09 review added an estimated 3–4 and T10 reporting about 2 for **106–117 equivalent person-hours** with no P02 work remaining. The increase over the T04 forecast of 94 came mainly from verifying real calls, changing attribution and retesting the frozen build. These estimates include rework and are unsuitable for billing.

## T01 determines feasibility

The design baseline is team fork `db16a44aef68706d9d7555306a5f1e723ecbcdca` based on Tencent [v0.4.6](https://github.com/Tencent/LoopForge/releases/tag/v0.4.6). Static traversal from `cmd/agentflow-runner` found roughly 293 non-test Go files and 66,000 lines in the internal dependency tree. Platform symbols or missing implementations affected 21 files. Including shell, path and permission assumptions brought the review scope to about 64 files. Compilation and execution determine the actual changes.

1. Pin both commits. Check the [upstream build targets](https://github.com/Tencent/LoopForge/blob/v0.4.6/scripts/build-binaries.sh#L60-L63) and [Go dependencies](https://github.com/Tencent/LoopForge/blob/v0.4.6/go.mod). Follow the [design rules](../../../agents/service-scope.md) to research upstream ports, versions, maintenance, licensing and limits online. Record adoption decisions, minimal changes, removals and retests.
2. In the existing checkout, build `./cmd/agentflow-runner` for `windows/amd64` and `linux/amd64` with a toolchain matching `go.mod`. Record targets, dependencies, original errors and reproduction commands. Separate compiler blockers, runtime behavior and deferrable features. Record a missing toolchain as `BLOCKED`.
3. On Windows check startup prerequisites, user identity, CLI discovery, sandbox availability, cancellation and local connectivity. If the baseline fails to build, record the blocker and independent probes. Complete the executable checks in T02. Cross-compilation alone cannot establish Windows behavior.
4. Estimate cumulative effort for feasibility, implementation, integration, acceptance and fixes. List assumptions and risks. Re-estimate at the end of T04. Report incremental, cumulative and remaining person-hours and explain changes after each stage, fix and retest. An increase in hours alone does not trigger a pause. Obtain a decision before changing direction or reducing acceptance scope.

| Cumulative scope | Estimate | Treatment |
| --- | --- | --- |
| Feasibility | 1–2 person-days | Included in the minimum |
| Single-user Codex minimum | 6–10 person-days | Initial estimate, updated in stage reports |
| Everyday Git development workspace | 15–25 person-days | Assess later |
| Full multi-CLI and terminal support | 35–60 person-days | Development unapproved |

Estimates assume an engineer experienced in Go and Windows working with AI. Each range includes earlier work. Count each contributor's effort during parallel work.

## Minimal changes

Resolve compile-time dependencies before validating behavior. A `runtime.GOOS` branch still leaves Unix fields in the same file subject to type checking. Prefer `_windows.go` and corresponding build-constrained files. Keep one copy of shared logic.

- Check [process groups and cancellation](https://github.com/Tencent/LoopForge/blob/v0.4.6/internal/runner/exec.go#L623-L658). The current Windows branch terminates the direct child only. Test grandchildren and normal exit.
- Check [file change detection](https://github.com/Tencent/LoopForge/blob/v0.4.6/internal/runtime/workspace_artifacts.go#L103-L112), locking and paths. The baseline implements `artifactChangeTime` only for Linux and macOS. Verify that file changes during execution remain detectable.
- Keep unsupported features such as the [Unix terminal](https://github.com/Tencent/LoopForge/blob/v0.4.6/internal/runtime/workspace_terminal.go#L1-L19) on existing platforms. Windows must report unavailability explicitly. Never return success from a placeholder.

| Area | Reuse and changes | Required behavior |
| --- | --- | --- |
| Build and distribution | Reuse build scripts and the local manifest. The [download handler](https://github.com/Tencent/LoopForge/blob/v0.4.6/internal/httpapi/runner_binary.go#L93-L115) recognizes Linux and macOS. The first package can carry the EXE directly | Check OS, CPU, commit and digest. If the platform offers downloads, serve only reviewed Windows builds |
| Machine and dispatch | Reuse the [machine protocol](https://github.com/Tencent/LoopForge/blob/v0.4.6/internal/httpapi/runners.go#L66-L80). Check [driver resolution](https://github.com/Tencent/LoopForge/blob/v0.4.6/internal/domain/assets.go#L295-L309), [capability checks](https://github.com/Tencent/LoopForge/blob/v0.4.6/internal/domain/runner.go#L125-L134) and [workflow startup](https://github.com/Tencent/LoopForge/blob/v0.4.6/internal/engine/run_start.go#L216-L222) together | Assign only supported Codex nodes to a verified personal Windows machine. Reject unverified versions and unknown capabilities. Never report Windows as Linux or claim general native isolation |
| Processes and files | Isolate platform changes in Go platform files. Prefer the existing [x/sys/windows](https://pkg.go.dev/golang.org/x/sys/windows) and [Job Objects](https://learn.microsoft.com/en-us/windows/win32/procthread/job-objects). Evaluate [gofrs/flock](https://pkg.go.dev/github.com/gofrs/flock) for file locking | Verify arguments, exit codes, descendant cleanup, open files, atomic replacement and cross-process exclusion. Check contention and cancellation for the [Runner login lock](https://github.com/Tencent/LoopForge/blob/v0.4.6/internal/runtime/runner_login_manager.go#L260-L272) |
| Commands and isolation | Use the [official Codex Windows sandbox](https://developers.openai.com/codex/windows/). Preflight the effective read-only settings and check [existing sandbox argument handling](https://github.com/Tencent/LoopForge/blob/v0.4.6/internal/runtime/provider_codex.go#L45-L57) | Existing outer isolation drivers relax the inner Codex sandbox. Keep Windows enforcement active. Job Objects govern lifecycle only. Exclude general scripts, terminals and browsers without suitable isolation |

LoopForge uses the [MIT license](https://github.com/Tencent/LoopForge/blob/v0.4.6/LICENSE) with separate terms for third-party components. Check the existing `x/sys v0.50.0` first and consider `gofrs/flock v0.13.2`. Both use BSD-3-Clause. Decide on any new dependency after T01 review. Remove superseded entries, settings and obsolete tests. Retain code still used on other platforms. Serious security gaps follow [individual exception review](../../../agents/service-scope.md). No custom bypasses.

## Installation, operation and rollback

1. **Artifacts.** Review the changes on a [fork task branch](../fork.md). Freeze the Linux platform, Linux control Runner and Windows EXE from one fork commit. Record the parent gitlink and image and file digests. Retain the [GHCR + regctl](../p01/delivery-options.md) development and offline handoff boundary. Verify Windows artifacts separately and preserve the accepted P01 package. Use the official Codex installation on the workstation.
2. **Connection.** Keep the platform and database in `$HOME/tiyloop/dev`. Use existing SSH local forwarding from Windows loopback `127.0.0.1:18090` to the same port on Kylin. After a readiness check, obtain a personal binding code in Execution machines. The Runner initiates the connection. The binding code connects the machine only. Codex reaches the model through Windows networking. Keep the database and Docker socket private. Treat tunnel loss as an offline machine.
3. **Workspace.** Start manually in the user session with automatic updates disabled. Separate binaries, Runner state, per-run workspace and login source. Use incremental writes under ignored project paths. Cover spaces and Chinese characters. Never copy projects, mount customer repositories or use the whole Codex home as a task directory.
4. **Observation.** Check machine version, connectivity, CLI and authentication mode. Through `/runners/*` the Runner registers, sends heartbeats, claims work, starts, renews leases, reports events and completion, and checks control requests. In run history correlate the Run ID, node, Runner task and final status. After disconnection inspect the original task and processes. Hold uncertain attempts to prevent duplicate dispatch.
5. **Rollback.** Stop dispatch, confirm active work and processes have ended, unbind the machine and stop this Runner. Preserve platform data, personal login and redacted records. For platform changes, check database compatibility and the last verified package under the [deployment plan](../deployment.md). Recheck the model-free Linux workflow.

Consider [Go-Pty](https://github.com/aymanbagabas/go-pty) and [ConPTY](https://learn.microsoft.com/en-us/windows/console/pseudoconsoles) for a later terminal. Browsers, multiple CLIs, Windows Docker, automatic upgrades, VS and Unreal Engine builds remain outside this version.
