# Reuse a local Codex sign-in for a real call

[P02 plan](README.md) · [Windows port](windows-runner.md) · [Checks](acceptance.md) · [简体中文](../../../../zh-CN/development/loopforge/p02/codex-login.md)

**Preferred path.** Reuse the existing ChatGPT sign-in of the Codex CLI on the same machine under the same Windows user. Verify three identities separately. Platform login identifies the operator, personal machine binding identifies the Runner and Codex login determines the model principal. Signing into the same account elsewhere cannot establish reuse.

## Establish the baseline

- **CLI.** The Windows CLI observed during design was `0.179.0`. The P01 Linux image packaged `0.162.1`. In T05 recheck the actual Windows executable, version, user and effective `CODEX_HOME`. Use `codex login status` only to check the authentication method. Keep credential contents out of inspection and evidence.
- **Source.** [OpenAI authentication](https://developers.openai.com/codex/auth/) distinguishes file, OS store, automatic and ephemeral storage. The [upstream login path](https://github.com/Tencent/LoopForge/blob/v0.4.6/internal/runtime/conversation_runner_login.go#L105-L172) prepares task authentication from `CODEX_HOME/auth.json` or the default location. An existing file alone does not identify the active source. Cross-check CLI status and account lookup as the same user.
- **Two calls.** [Model discovery](https://github.com/Tencent/LoopForge/blob/v0.4.6/internal/runtime/conversation_login_models.go#L134-L180) uses the local `codex app-server` for account and model queries. For the single-node LOOP prefer the [built-in executor](https://github.com/Tencent/LoopForge/blob/v0.4.6/internal/repo/catalog.go#L397-L402), `codex exec --json` and the [official event stream](https://developers.openai.com/codex/noninteractive/). No new persistent App Server gateway, scheduling protocol or OAuth service is needed.

## From binding to history

1. Bind the operator's own Windows machine in the workbench and choose Account login for Codex. Match the owner to the execution principal. Upstream [selects authentication by user](https://github.com/Tencent/LoopForge/blob/v0.4.6/internal/domain/runner.go#L514-L532). Exclude shared machines and other users' tasks from the first run. Disable automatic assignment. Avoid [scheduled jobs with key fallback](https://github.com/Tencent/LoopForge/blob/v0.4.6/internal/httpapi/schedule_runner_login_test.go#L197-L223).
2. Reuse the upstream local stdio session for `initialize`, `initialized`, `config/read`, `modelProvider/list`, `account/read` with `refreshToken=false`, all pages of `model/list` and a second account check. Compare the expected account and workspace locally and retain only redacted aliases. Upstream discovery checks that the account exists. A model list alone cannot establish identity. Stop if the identity cannot be matched. Keep full account responses and email addresses out of task input.
3. Select an available model ID and supported reasoning settings explicitly. Check machine `authMode=local` and [claimed task](https://github.com/Tencent/LoopForge/blob/v0.4.6/internal/engine/runner_dispatch.go#L215-L237) `credentialSource=local`. The `personal` mode refers to a personal key. Freeze the task revision, machine ID, account and workspace aliases, auth source, model, CLI version and material scope. Recheck upon claim. If the identity changed, a model is missing or a capability is unavailable, stop the attempt and display the cause. Forbid default model substitution. Check whether personal settings, environment variables or provider overrides could change the source. Record only matching categories.
4. Once authorized, start the [fictional task](acceptance.md) from the workbench. Use a dedicated task directory and the official read-only sandbox. Keep relevant CLI events, exit code, usage and result. The machine card's Test action may make a real model call. Include it in the approved scope. It cannot replace the actual Run.
5. Link the Run ID to the node, Runner task ID, actual machine, CLI session and result. Verify the actual model and authentication source for that invocation. Recheck the original client's status and aliases afterward. UI selection, arguments, model claims or nonzero usage alone are insufficient. If events omit the actual model, look for official session records or available service records for that invocation. Missing evidence means `BLOCKED`. Never infer or fabricate it.

## T05 interim results

On 2026-12-25 Fork `26370068ac` reused the same Windows user's file-backed ChatGPT sign-in with CLI 0.179.0. The first build `822d15ff` rejected the official default `model_provider: null`. The fix follows the [configuration schema](https://github.com/openai/codex/blob/rust-v0.179.0/codex-rs/app-server-protocol/schema/typescript/v2/Config.ts) to distinguish the default from an absent field or empty string. It checks the effective provider and endpoint through [modelProvider/list](https://github.com/openai/codex/blob/rust-v0.179.0/codex-rs/app-server/README.md#model-provider-configuration). The test left personal settings unchanged.

- The owner API on Kylin, the Runner and an independent CLI check agreed on the account and workspace aliases, nine visible models and six effort levels for the target model. Only catalog discovery was enabled. Timeout cleared the catalog and identity. Reconnecting the same machine required a fresh probe.
- Controlled refresh and account change tests passed. Four file symlink scenarios skipped on Windows due to error 1314 passed on Kylin. No natural refresh was observed and no model turn was started. Report natural refresh observations separately in T08.

## T06 workbench preflight

- The owner started discovery in the workbench. Windows Runner `0.13.10` and Codex CLI `0.179.0` agreed with the independent CLI check on nine models, six reasoning levels for the target model, and both account and workspace aliases. The operator selected `gpt-6.3-astra` and `high`. The workbench and API returned the same one-time selection, including owner, machine, role and LOOP revisions, instruction hash, material path and file digest.
- Preflight blocked missing digests and extra input. Changing the digest and then restoring it still required a new check. The confirmation box started unchecked. The test canceled before confirmation and created no Run. Confirm the scope of the real call before reconnecting, repeating discovery and running preflight.
- For T07, correlate the Run, node, Runner task and session. The public timeline can omit the source of actual model data. Check the material read event and same-thread `account/usage/read` source, model and effort for that task. Retain only the necessary redacted fields. Mark the check BLOCKED if independent evidence is missing.

## First T07 result

- All 19 fields matched across preflight, Run and claimed task on frozen revision `868662c0`. The selected Windows machine ran one manual task. The sandbox probe exited with code 0. The real CLI initialized a thread and exited with code 1. There was no confirmed file read, Gate submission, answer or `usage.final`. The read-only query for this thread returned no usage group. The actual model and quota impact remain unknown.
- The temporary HOME and refresh listener disappeared after failure. The cleanup task stayed queued while the model catalog was invalid. The same machine completed cleanup after the owner repeated discovery. The original sign-in and material digest were unchanged. Check both the cleanup task and directory removal separately from the platform timestamp. No second model task was started.
- Offline replay showed that multiple failures shared one message. The original cause remains unknown. The new diagnostic records only the first rejection category and stage without free text. A real retest requires a frozen same-source candidate, a fresh fictional batch and separate confirmation of scope.

## Login compatibility and failure handling

| Situation | Response |
| --- | --- |
| File-based login works | Prefer [LoopForge task credentials and refresh](https://github.com/Tencent/LoopForge/blob/v0.4.6/docs/runner-login-refresh.md). Verify private CLI HOME, temporary grant, host refresh and exit cleanup. Keep the original refresh credential at the machine's source. Never copy the whole directory or replace the source with a task file |
| Only OS store or ephemeral credentials | Check whether the official CLI can reuse sign-in under the same user while retaining task isolation. If private HOME handling prevents this, record the gap and stop. Never export the keychain, change personal storage or silently require another login |
| Signed out, expired, changed account or unavailable CLI | Use an independent empty configuration or controlled test identity and check for an explicit failure. Never run `logout` on the personal account, delete or modify its login files, or switch to a key, another identity or another machine |
| Desktop and Runner coexist | Independent CLIs do not share the upstream refresh lock. Start serially. Use upstream tests and controlled credentials to simulate contention, conflicting updates, cancellation and lost responses. Check for stale overwrites and identity changes. Verify the original sign-in before and after the real call. If natural renewal did not occur, record real renewal as unobserved and distinguish simulated results |

## Scope and alternatives

Keep personal credentials, session caches, full raw events and binding codes out of platform business fields, Git, packages and model inputs. Only approved instructions and fictional material may reach the model. Keep minimal correlation data in the workbench and redacted evidence on site. Check official settings and upstream fixes before applying the [security exception rules](../../../agents/service-scope.md) to serious gaps.

Separate Linux sign-in, WSL and a remote App Server remain options for evaluation. The [remote argument restrictions in 0.179.0](https://github.com/openai/codex/blob/rust-v0.179.0/codex-rs/exec/src/remote.rs#L9-L58) cover working directory, sandbox and configuration overrides. Local arguments cannot transfer unchanged. This phase covers local development only. OpenAI's [App Server authentication guidance](https://developers.openai.com/codex/app-server/) restricts commercial and hosted services. Recheck [Sign in with ChatGPT eligibility](https://developers.openai.com/siwc/quickstart/) and supported integration paths before product delivery.
