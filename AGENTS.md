# TiyLoop development

Read the [architecture](docs/en/development/loopforge/README.md) or [中文方案](docs/zh-CN/development/loopforge/README.md) and the relevant [acceptance case](docs/en/development/loopforge/acceptance.md). The new baseline is documentation only. Plans are not authorization to create a fork, provision a deployment, call a model or start validation.

- Keep agents focused on one outcome and one service at most. Load only relevant rules, code and evidence. Use independent review and actual test results. Follow [agent responsibilities](docs/en/agents/service-scope.md).
- Prefer established open-source products, then libraries. Always search the web when evaluating them, at any stage and as often as needed. Verify upstream sources, releases, license and fit. Cite evidence. Keep private code, task data and credentials out of queries.
- Write only missing business behavior, necessary integration and the TiyLoop interface. Remove replaced implementations, stale entry points, dependencies, configuration and obsolete tests. Keep useful behavior checks.
- **Do not implement security mechanisms.** Use infrastructure for identity, access, credentials, isolation, networking and elevation. This includes scripts and tests. Reconsider the requirement or choose an existing provider if needed.
- Work in the assigned project. Preserve existing edits. One writer per workspace. No extra projects, checkouts, worktrees, full backups or bulk copies without authorization. Explain source, target, size and retention before requesting them. Incremental work is allowed. Keep local connections, secrets and artifacts out of Git, build contexts and model inputs.
- Follow the [fork policy](docs/en/development/loopforge/fork.md) and [Git rules](docs/en/agents/git-workspaces.md). Commit completed milestones locally with the GitHub identity. Confirm pushes with the user. Scope every authorization to its repository and action.
- Keep English and Chinese documents aligned. Verify links and the staged diff for documentation changes. Separate planned checks from actual results.
