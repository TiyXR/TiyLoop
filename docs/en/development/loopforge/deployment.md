# LoopForge deployment plan

[Architecture](README.md) · [Contents](../../README.md) · [简体中文](../../../zh-CN/development/loopforge/deployment.md)

**Planned, not deployed.** Run the team fork with project-specific Rootless Docker on Kylin Linux and use existing Windows machines for native CI. Start inside the trusted team. Customer sites do not need this development platform. Paths and ports are proposed values. Record actual choices in P01.

## Placement and capacity

| Location | Resources and boundaries |
| --- | --- |
| Kylin Linux | Use `$HOME/tiyloop/loopforge` for runtime settings and data. Compose project `tiyloop-loopforge` owns its database, volumes and network. Leave `tiyloop-dev` and other products untouched |
| Platform | Fork image, MySQL 8.4 and upstream migration job. Keep MySQL private to LoopForge. Use separate named volumes for platform and database, and `LOOPFORGE_DATA_DIR` for workspaces, conversations and CLI state. Do not mount entire home directories or the parent repository |
| Administrators and users | Administrators prepare an existing SSH tunnel or intranet entry point and handle maintenance, Compose health checks and redacted logs. Users start tasks, track progress and handle failures and approvals in the workspace without signing in to the host |
| Execution | Validate local Codex login on an upstream-supported Linux or macOS runner. Use an existing Windows CI runner with .NET SDK, Visual Studio and the installed Unreal Engine toolchain |
| Windows disks | D is the SSD and F the HDD test drive. Reuse downloads and build caches. Archive only required artifacts on F. Avoid full workspace copies |

[Upstream sizing](https://github.com/Tencent/LoopForge/blob/v0.4.6/docs/deployment.md) starts at 2 vCPUs, 4 GiB RAM and 20 GiB free disk for evaluation, or 4 vCPUs and 8 GiB RAM for colocated sandboxes and Chromium. Budget separately for source builds, images and peak workspace growth. P01 records architecture, memory, free space, ports and expected growth. P09 covers large repositories. Before bulk copies, whole backups or extra projects, explain purpose, source, destination, estimated space and retention and obtain approval.

## First installation

1. **Host.** Use the existing project connection. Check account, directory ownership, Python 3, curl, Git, Docker, Compose and BuildKit. Verify Docker context, Rootless status in `docker info` and the actual local Unix socket. Record KySec denials and resolve them with host mechanisms. Do not change the global daemon, grant directory-wide exceptions or disable host policies.
2. **Candidate.** Record the upstream tag and fork revision from the [parent reference](fork.md). Use only an approved clean fork checkout as build context. Build with the [upstream Dockerfile](https://github.com/Tencent/LoopForge/blob/v0.4.6/Dockerfile) and `LOOPFORGE_COMMIT`. Include the full SHA in the tag. Record the image ID and registry digest when available. Retain third-party notices. Exclude the parent repository, credentials and runtime directories.
3. **Configuration.** Use Compose, scripts and migrations from the same revision. Set the variables below and use the [upstream configuration script](https://github.com/Tencent/LoopForge/blob/v0.4.6/scripts/configure.sh) to generate a local `.env` with unique secrets. Persist any omitted nonsecret settings such as `LOOPFORGE_DOCKER_SOCKET`. Keep configuration on the host. Check effective nonsecret values without printing the full environment.
4. **Start.** Inspect project, network, ports, images, data paths and mounts in the [platform profile](https://github.com/Tencent/LoopForge/blob/v0.4.6/compose.yaml). Preload matching architecture images, then use `docker compose --profile platform up -d --no-build --pull never --wait`. Confirm MySQL health, successful migration exit and platform readiness. Following the [installer sequence](https://github.com/Tencent/LoopForge/blob/v0.4.6/scripts/install.sh#L210-L220), run `bash scripts/install-schema-extensions.sh` and confirm schema extensions and starter templates. Record CLI and runner versions. Avoid floating tags and automatic replacement pulls.
5. **First use.** After startup, register the first administrator, set `AGENTFLOW_ALLOW_SIGNUP=false`, recreate the platform container and verify registration is closed. Check `GET /api/health?ready=1` and workspace sign-in. Select a project and run the model-free script and human approval example.
6. **Stop and recheck.** Stop intake, reconcile active tasks and use `docker compose --profile platform stop` for this project. Restart the same version and verify administrator access, project, settings, original run and artifacts. P01 records installation steps and elapsed time. Introduce live models in P02 and connect an authorized repository with a workflow template in P03.

| Setting | Proposed value and check |
| --- | --- |
| `COMPOSE_PROJECT_NAME` | `tiyloop-loopforge`, distinct from the earlier environment |
| `LOOPFORGE_BIND`, `AGENTFLOW_HTTP_PORT`, `LOOPFORGE_PUBLIC_URL` | `127.0.0.1`, `18090`, `http://127.0.0.1:18090`. Forward the same local port. For remote runners use an existing reachable internal endpoint or managed tunnel and check callback connectivity |
| `LOOPFORGE_MYSQL_PORT` | `33315` on host loopback, subject to availability |
| `DOCKER_HOST`, `LOOPFORGE_DOCKER_SOCKET` | The first can name the actual `unix://` endpoint, the second is the absolute path to the same socket. Mount only into the platform. See [Docker Rootless tips](https://docs.docker.com/engine/security/rootless/tips/) |
| `LOOPFORGE_DATA_DIR` | Expanded absolute path for `$HOME/tiyloop/loopforge/data`, identical on the host and inside the platform for sibling sandbox mounts |
| `LOOPFORGE_IMAGE`, `LOOPFORGE_MYSQL_IMAGE` | Pin the candidate fork image and compatible MySQL image. Check actual platform and default sandbox images. Pin a matching browser sidecar if required |

Use the [Tencent release image](https://github.com/Tencent/LoopForge/releases/tag/v0.4.6) only for comparison. The default `./start.sh` uses a published image and `./start.sh dev` uses a [mutable local tag](https://github.com/Tencent/LoopForge/blob/v0.4.6/compose.dev.yaml). Neither startup alone proves fork acceptance. Transfer only matching image and configuration increments for offline use and verify digests.

## Codex, CI and recovery

- Confirm [machine login](https://github.com/Tencent/LoopForge/blob/v0.4.6/docs/conversation-native-cli.md#L27-L31) under the runner account and use [upstream refresh support](https://github.com/Tencent/LoopForge/blob/v0.4.6/docs/runner-login-refresh.md). Record a gap if only Windows or keychain-only login is available. Do not copy personal credentials between hosts or count an API key as proof of login reuse.
- [Native Windows runner support is an upstream request](https://github.com/Tencent/LoopForge/issues/1939). Use an existing [GitHub Actions](https://docs.github.com/en/actions/reference/runners/self-hosted-runners) or [Gitea runner](https://docs.gitea.com/runner/2/installation/binary/) by label. Verify checkout and toolchain. Exchange minimal inputs, job links, failure summaries and artifact references.
- After interruption inspect the original run, worker, processes and CI job. Hold uncertain attempts until exit is confirmed. Socket access can affect other resources on the daemon. Compose names organize resources. Restrict the pilot to trusted teams and change placement if that boundary is insufficient.
- Before upgrading, consult the [migration list](https://github.com/Tencent/LoopForge/blob/v0.4.6/docs/deployment.md#which-migrations-an-upgrade-needs). Record revisions, images, configuration and schema versions. Drain work and confirm recovery options. Verify that projects, account links, role templates, configuration and run history survive the upgrade without repeating setup. For rollback, restore the verified image and settings only with compatible data. Defer irreversible migrations until an approved database recovery path exists. Stop only pilot services, keep volumes and avoid host-wide cleanup.

---

[← Fork and interface](fork.md) · [P01–P10 acceptance →](acceptance.md)
