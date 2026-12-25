# Offline delivery and local deployment of LoopForge

[Architecture](README.md) · [P01 tasks](p01/README.md) · [Acceptance](p01/acceptance.md) · [简体中文](../../../zh-CN/development/loopforge/deployment.md)

**P01 deployment procedure.** Record the outcome in the local acceptance report. GitHub hosts code, builds and artifacts for TiyLoop development only. A versioned offline package is the handoff. Once operators have the package, they can deploy without GitHub, GHCR, a cloud runner or a remote repository. Actions never connects to the deployment host.

## Preflight

- **Host.** Check the Kylin Linux account, resolved paths, CPU architecture, memory, free space, ports, Bash, Python 3, Docker and Compose. Inspect Docker context, Rootless status in `docker info`, data root, socket, configuration and daemon startup. Keep project-specific Docker. Do not switch to the global daemon or relax host-wide KySec policy.
- **Capacity.** [Upstream estimates](https://github.com/Tencent/LoopForge/blob/v0.4.6/docs/deployment.md#container-installation) start at 2 vCPUs, 4 GiB RAM and 20 GiB free disk, or 4 vCPUs and 8 GiB RAM with colocated sandboxes and Chromium. Plan for 30 GiB free for P01 and check peak use by images, packages, volumes and workspaces. D is the SSD and F the HDD. Transfer packages only as needed. Avoid copying projects between drives. Obtain permission for bulk copies, extra projects or whole backups after explaining source, destination, space and retention.
- **Compatibility.** Match the build machine to the target architecture. BuildKit probes previously stalled on Kylin. Avoid target-side compilation and cross-architecture probes in P01. Confirm the existing network infrastructure can isolate offline testing to this project while preserving the management connection.

## Development build and handoff

1. Trigger GitHub Actions manually on the [team fork](fork.md) default branch. Record the actual checkout SHA and compare it with the parent gitlink. When T03 and T04 overlap, build the frozen fork SHA and reconcile both before handoff. Reuse [upstream build steps](https://github.com/Tencent/LoopForge/blob/v0.4.6/.github/workflows/platform.yml). Skip release workflows, automatic deployment and release tags.
2. Prefer a public repository's [standard Linux runner](https://docs.github.com/en/actions/reference/runners/github-hosted-runners), using `ubuntu-24.04` for x64. Record elapsed time, peak disk and usage. If space runs short, reduce intermediate files first. Evaluate Team's [4-core, 150 GB larger runner](https://docs.github.com/en/actions/reference/runners/larger-runners) against [current billing and budget](https://docs.github.com/en/billing/concepts/product-billing/github-actions). Never switch to paid resources automatically.
3. Use a clean fork checkout as the sole build context for the [existing Dockerfile](https://github.com/Tencent/LoopForge/blob/v0.4.6/Dockerfile). Pass `LOOPFORGE_COMMIT=<full fork SHA>` and tag `tiyloop/loopforge:sha-<full fork SHA>`. Load the result into the job's Docker daemon and check the image ID and `/app/loopforge-commit`. Prepare a pinned MySQL 8.4 patch for the target architecture and record its source digest.
4. **Keep a single online collection of reusable content.** Version manifests reference pinned image and installation material digests per architecture. Reuse identical content across versions. Avoid duplicating a full package in [Actions artifacts](https://docs.github.com/en/actions/how-tos/manage-workflow-runs/download-workflow-artifacts), Releases and the registry. Exclude CI-generated `.env`, credentials, customer material, workspaces and runtime directories.
5. **Package on the delivery workstation.** Select version and architecture. Check a shared cache and fetch only missing content. Verify each item and export only the complete materials required for this installation. Use [GHCR + regctl](p01/delivery-options.md) as the preferred route. Store layered images and installation artifacts in development-side GHCR. On Windows, use `regctl` to populate a local OCI cache and export the selected architecture and installation files from it. The site depends on neither the registry nor the workstation.
6. **Check offline compatibility.** Use [upstream offline export](https://github.com/Tencent/LoopForge/blob/v0.4.6/scripts/offline-images.sh#L52-L75) as a reference. On a workstation with Docker, prepare both images, set local version tags and disable the browser sidecar before using `bash start.sh export-images loopforge-images.tar` for comparison. If exporting two separate TARs, ensure their load names match the effective settings. Keep one output format to avoid redundant copies.

| Package contents | Verification |
| --- | --- |
| Docker-loadable image archives | Platform and default sandbox share the fork image. MySQL and the one-shot migration share the database image. Record architecture, tags, image IDs and available registry digests |
| Installation files from the same commit | `start.sh`, `compose.yaml`, required `scripts/`, `migrations/` including seed SQL, license and third-party notices. Preserve paths and Linux line endings. Verify script dependencies and mounted files without copying the whole repository |
| Version manifest and checksums | Upstream tag, fork SHA, build job, file sizes and SHA-256. At handoff add parent commit, gitlink and package digest. Include nonsecret settings, prerequisites, installation and recovery instructions. Verify on the target before use |

## Replace the old stack in one directory

**Use `$HOME/tiyloop/dev` as the only deployment root.** Keep installation files and local `.env` at the root. Use `data/` for workspaces and CLI state, `images/` for temporary transfers and `evidence/` for redacted records. Store database and platform data in separate named volumes. Stay out of JAWorld directories.

1. Verify package integrity, architecture, capacity, prerequisites and local recovery materials first. Inventory the legacy `tiyloop-dev` containers, networks, volumes, dedicated databases, images, mounts and startup entries. Check project labels, actual paths and references to identify application resources and Rootless Docker dependencies. Record the baseline for unrelated projects.
2. During implementation, stop legacy dispatch and reconcile outstanding work. Remove only verified legacy application components, obsolete data and their startup entries. Reuse the directory in place. Retain Docker binaries, required configuration, data root, Compose, connections and shared resources. No directory-wide deletion, system-wide cleanup or guesses based on names. Pause affected steps when ownership is uncertain.
3. Keep one environment. Migrate no old database and make no full backup for rollback. If preflight fails, leave the old stack in place. If first installation fails after retirement, preserve diagnostics and repair or reinstall from the verified local package. Git history cannot restore removed application data.

## Site settings and startup

The table defines the development target. Resolve port conflicts with verified free ports and update the actual address and tunnel records. Expand paths to absolute host paths.

| Setting | Value and checks |
| --- | --- |
| `COMPOSE_PROJECT_NAME` | `tiyloop-loopforge`. Verify the actual network, platform and MySQL volumes belong to this project |
| `LOOPFORGE_BIND`, `AGENTFLOW_HTTP_PORT`, `LOOPFORGE_PUBLIC_URL` | `127.0.0.1`, `18090`, `http://127.0.0.1:18090`. Administrators forward the same port through SSH. Check remote runner reachability in later stages |
| `LOOPFORGE_MYSQL_PORT` | `33315`, host loopback only |
| `DOCKER_HOST`, `LOOPFORGE_DOCKER_SOCKET` | Actual local `unix://` endpoint and the absolute path to the same socket. Mount only into the platform container. See [Docker Rootless tips](https://docs.docker.com/engine/security/rootless/tips/) |
| `LOOPFORGE_DATA_DIR` | Expanded absolute path of `$HOME/tiyloop/dev/data`, identical on host and platform for sibling sandbox mounts |
| `LOOPFORGE_IMAGE`, `LOOPFORGE_MYSQL_IMAGE` | Local tags from the package manifest. Match image IDs. Do not substitute floating tags |
| `LOOPFORGE_OFFLINE`, `LOOPFORGE_RELEASE_CHECK`, `AGENTFLOW_BROWSER` | `1`, `0`, `off`. Disable online pulls, update checks and the optional browser sidecar. People still use the web workspace |

**Choose the installation path by package.** The script commands in steps 1–3 below apply to the default installation. When `version.json` specifies `install_mode=kylin`, follow the Kylin instructions in the packaged [installation guide](../../../../tools/delivery/INSTALL.md) for loading, configuration, startup and extensions. Keep the same offline observations, login and restart checks. If copying empty-volume attributes fails, check the image directories before configuring [`nocopy`](https://docs.docker.com/engine/storage/volumes/#mounting-a-volume-over-existing-data) as described in the guide. Compose [merges mounts by target](https://docs.docker.com/reference/compose-file/merge/#unique-resources). Verify each effective mount and record site configuration, per-file approvals and recreation time.

1. **Start offline observation.** From local handoff through P01-17, follow the [acceptance criteria](p01/acceptance.md) to check the installer, platform, sandbox and workspace for GitHub dependencies. Verify package and Docker endpoint. Follow [upstream offline installation](https://github.com/Tencent/LoopForge/blob/v0.4.6/docs/deployment.md#offline-installation-and-private-registries) and run `bash start.sh load-images images/<archive>.tar` for each listed archive at the deployment root. Check the actual images loaded.
2. **Generate local settings.** Set the variables above, then use [`bash scripts/configure.sh`](https://github.com/Tencent/LoopForge/blob/v0.4.6/scripts/configure.sh) to generate local secrets. Check and persist nonsecret values the script omitted, especially the socket, release check and image tags. Verify effective services, images and mounts against [upstream Compose](https://github.com/Tencent/LoopForge/blob/v0.4.6/compose.yaml) without printing the full environment. Correct missing files or images in the package first.
3. **Start offline.** Use `LOOPFORGE_OFFLINE=1 bash start.sh -d`. Verify the [offline installer path](https://github.com/Tencent/LoopForge/blob/v0.4.6/scripts/install.sh#L175-L178) uses `--no-build --pull never`, MySQL is healthy, `artifact-migration` exits successfully and the platform becomes ready. Confirm subsequent [extension and template installation](https://github.com/Tencent/LoopForge/blob/v0.4.6/scripts/install-schema-extensions.sh). Check `GET /api/health?ready=1`. Keep source builds and online updates disabled.
4. **Sign in locally.** On the fresh database follow [upstream account setup](https://github.com/Tencent/LoopForge/blob/v0.4.6/docs/deployment.md#accounts) to register the first local administrator. Set `AGENTFLOW_ALLOW_SIGNUP=false`. Recreate the platform container offline with the same settings, confirm sign-in and verify registration is closed. No OAuth, model key or live repository is required.
5. **Accept and restart.** Open the demo project from the workspace and complete the script and human approval. Stop intake and reconcile running tasks. Use `docker compose --profile platform stop` to preserve data. Start through the same offline path. Check the original run and artifacts and then run a separate instance. Record steps, time and operator interventions.

## Local maintenance and future integrations

- Before upgrading, check the packaged [migration list](https://github.com/Tencent/LoopForge/blob/v0.4.6/docs/deployment.md#which-migrations-an-upgrade-needs). Keep the last verified local package, settings and database version. Drain work, check recovery conditions and apply the new package offline. Recheck projects, accounts, roles and history. Confirm data compatibility before rollback. Defer irreversible migrations until an approved database recovery path exists. Test upgrades and rollback separately.
- After interruption inspect the original run, worker, processes and CI job. Hold uncertain attempts until exit is confirmed. Socket access can affect other resources on the daemon. Compose names organize resources. Restrict the pilot to trusted teams and change placement if that boundary is insufficient.
- In P02 run a [native personal Runner](p02/windows-runner.md) in the Windows user session and reach Kylin through SSH loopback forwarding. Use the [local sign-in path](p02/codex-login.md) with [upstream machine login](https://github.com/Tencent/LoopForge/blob/v0.4.6/docs/conversation-native-cli.md#L27-L31) and [refresh support](https://github.com/Tencent/LoopForge/blob/v0.4.6/docs/runner-login-refresh.md) where possible. Windows connects to the model while the platform stays local. Never copy personal credentials across machines or substitute API key success for login acceptance.
- In P06, existing local CI runs on team Windows runners with .NET, Visual Studio and Unreal Engine tools. Verify machine labels, commits and actual jobs. Keep managed product source, tests, logs and artifacts on site.

---

[← Fork and interface](fork.md) · [P01 tasks and acceptance →](p01/README.md)
