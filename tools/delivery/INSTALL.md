# P01 offline installation / P01 离线安装

For an approved fresh installation on Linux amd64 with Bash, Python 3, GNU tar, sha256sum, a project-specific Rootless Docker daemon and Compose. Confirm available space, ports, recovery materials and the local Docker endpoint. Keep external access disabled. Stop if a check fails or the destination still contains an earlier deployment.

适用于已批准的 Linux amd64 全新安装。需要 Bash、Python 3、GNU tar、sha256sum、项目专用的 Rootless Docker 和 Compose。确认空间、端口、恢复材料及本地 Docker 端点，全程保持外网断开。检查失败或目标仍有旧部署时停止。

In the package directory, compare the first hash with the separate delivery record, then verify every file. Check the version and commits in `version.json`. Follow the default steps if `install_mode` is absent. Use the Kylin steps only for `install_mode` set to `kylin` on a managed Kylin host. Obtain approval for each file under the existing site policy before use, including `configure.py` and the extracted scripts. Stop if approval is missing. Keep KySec policy unchanged.

在交付目录中，将第一条命令的摘要与独立交付记录比对，再校验所有文件。核对 `version.json` 中的版本和提交。无 `install_mode` 时走默认步骤。仅在受控麒麟现场且 `install_mode` 为 `kylin` 时走麒麟步骤。按现场既有策略逐文件审核通过后才能使用，包括 `configure.py` 和解包后的脚本。未获批准即停止，保持 KySec 策略不变。

```bash
sha256sum SHA256SUMS
# Continue only on a match. 摘要一致后才继续。
sha256sum -c SHA256SUMS
cat version.json
```

In every shell, export `DOCKER_HOST=unix://<absolute project socket path>` before loading. Use only the local project endpoint. Check `docker info` for the daemon, Docker root directory and Rootless status. Stop on failure. Compose's `.env` does not configure the parent shell.

每个终端都要在加载前执行 `export DOCKER_HOST=unix://<项目套接字绝对路径>`。只用项目本机端点，用 `docker info` 核实守护进程、Docker 数据根和 Rootless 状态。失败即停止。Compose 的 `.env` 不会回写当前终端。

```bash
package=$PWD
mkdir -p "$HOME/tiyloop/dev" && cd "$HOME/tiyloop/dev" || exit 1
tar -xf "$package/install.tar"
```

| Mode / 方式 | Load LoopForge / 加载平台 | Load MySQL / 加载数据库 |
| --- | --- | --- |
| Default / 默认 | `bash start.sh load-images "$package/loopforge.tar"` | `bash start.sh load-images "$package/mysql.tar"` |
| Kylin / 麒麟 | `docker image load -i "$package/loopforge.tar"` | `docker image load -i "$package/mysql.tar"` |

Run these read-only checks using each component's exact `tag` from `version.json`. Confirm both tags and `linux/amd64`. On Docker 29 with the classic `vfs` driver, compare `.Id` to that component's `id` (configuration digest). With the containerd image store, a single-platform image may report its manifest digest instead. Compare it to the same component's `digest`. Stop on any mismatch.

按 `version.json` 中两个组件各自的 `tag` 执行以下只读检查。核对两个标签和 `linux/amd64`。Docker 29 使用传统 `vfs` 驱动时，将 `.Id` 与对应组件的 `id`（配置摘要）比对。使用 containerd 镜像存储时，单平台镜像可能返回清单摘要，此时与该组件的 `digest` 比对。任一不符即停止。

```bash
docker info --format '{{.Driver}} {{json .DriverStatus}}'
read -r -p 'LoopForge tag> ' platform_tag
read -r -p 'MySQL tag> ' mysql_tag
docker image inspect --format '{{json .RepoTags}} {{.Os}}/{{.Architecture}} {{.Id}}' "$platform_tag" "$mysql_tag"
```

After verification, configure from the deployment root using the command for the selected mode. Keep generated secrets local.

核验通过后在部署根按所选方式生成配置。密钥只留在本地。

- **Default / 默认** `LOOPFORGE_OFFLINE=1 LOOPFORGE_DATA_DIR="$PWD/data" bash scripts/configure.sh`
- **Kylin / 麒麟** `LOOPFORGE_OFFLINE=1 LOOPFORGE_DATA_DIR="$PWD/data" python3 "$package/configure.py"`

Edit the non-secret values in `.env`. Set `DOCKER_HOST` to the verified local `unix://` endpoint and `LOOPFORGE_DOCKER_SOCKET` to its absolute path. Set `LOOPFORGE_IMAGE` and `LOOPFORGE_MYSQL_IMAGE` to the exact tags from `version.json`. Confirm the settings below.

修改 `.env` 非密配置，将 `DOCKER_HOST` 设为已确认的本地 `unix://` 端点，`LOOPFORGE_DOCKER_SOCKET` 设为同一套接字绝对路径。按 `version.json` 中的两个完整标签设置 `LOOPFORGE_IMAGE` 和 `LOOPFORGE_MYSQL_IMAGE`，核对以下配置。

```dotenv
COMPOSE_PROJECT_NAME=tiyloop-loopforge
LOOPFORGE_BIND=127.0.0.1
AGENTFLOW_HTTP_PORT=18090
LOOPFORGE_PUBLIC_URL=http://127.0.0.1:18090
LOOPFORGE_MYSQL_PORT=33315
LOOPFORGE_OFFLINE=1
LOOPFORGE_RELEASE_CHECK=0
AGENTFLOW_BROWSER=off
```

## Default start / 默认启动

Run `LOOPFORGE_OFFLINE=1 bash start.sh -d`, then go to login.

执行 `LOOPFORGE_OFFLINE=1 bash start.sh -d`，随后直接转到登录步骤。

## Kylin start / 麒麟启动

### Site volume settings / 现场卷配置

On a managed Rootless Docker host, initial volume creation can fail while copying the `security.kysec` attribute. If this applies, first verify that the exact MySQL image needs no seed files from `/var/lib/mysql` and that the platform needs none from `/data`. Stop if unsure. For a fresh installation only, merge the following into `compose.override.yaml` beside `compose.yaml`. Preserve existing site settings. Recheck both images after each upgrade.

受管的 Rootless Docker 在首次建卷时可能无法复制 `security.kysec` 属性。遇到这种情况，先核实当前 MySQL 镜像的 `/var/lib/mysql` 和平台镜像的 `/data` 下均无初始化所需的预置文件。无法确认时停止。仅限全新安装，将下列设置合入 `compose.yaml` 同目录的 `compose.override.yaml`，保留已有现场配置。升级镜像后重新核查。

```yaml
services:
  mysql:
    volumes:
      - type: volume
        source: mysql-data
        target: /var/lib/mysql
        volume:
          nocopy: true
  artifact-migration:
    volumes:
      - type: volume
        target: /var/lib/mysql
        volume:
          nocopy: true
  platform:
    volumes:
      - type: volume
        source: platform-data
        target: /data
        volume:
          nocopy: true
```

This skips empty-volume prefill. Check the merged mounts locally without saving the full configuration. MySQL and the platform retain separate named volumes. Migration has its own anonymous volume. Preserve the socket and host data bindings. Keep the same file selection on subsequent commands. Avoid `down -v` as it removes named data volumes too.

这项设置跳过空卷预填充。在本机核对合并后的挂载，避免保存完整配置。MySQL 与平台各自使用原有命名卷，迁移任务单独使用匿名卷。保留套接字和宿主数据绑定，后续命令继续使用相同配置文件。避免执行 `down -v`，该命令也会删除命名数据卷。

### Start and verify / 启动与核验

If site policy requires per-file approvals before starting containers, run `docker compose --profile platform create --no-build --pull never` after checking the tags. Verify each required executable and library against the approved image and use the site's existing approval process. Repeat for recreated containers, including health checks. Keep host policy unchanged.

若现场要求在容器启动前逐文件审批，核对标签后先执行 `docker compose --profile platform create --no-build --pull never`。按已确认镜像核验必要程序与库，沿用现场审批流程。容器重建后重新核验，包括健康检查所需的依赖。保持宿主策略不变。

Check the image names before starting. Wait for healthy MySQL and platform services and a successful `artifact-migration` exit.

启动前核对镜像名。等待 MySQL 和平台健康，确认 `artifact-migration` 成功退出。

```bash
mkdir -p data/home data/workspaces
docker compose --profile platform config --images
# Check both tags before continuing. 核对两个标签后再继续。
docker compose --profile platform up -d --no-build --pull never --wait --wait-timeout 180
docker compose --profile platform ps --all
```

Check for `run_telemetry.adapter` and `run_logs.level` in the local database.

检查本地数据库的 `run_telemetry.adapter` 和 `run_logs.level` 两列。

```bash
docker compose exec -T mysql sh -c 'MYSQL_PWD="$MYSQL_PASSWORD" exec mysql -u loopforge loopforge' <<'SQL'
SELECT table_name, SUM((table_name, column_name) IN
  (('run_telemetry','adapter'), ('run_logs','level'))) AS present
FROM information_schema.columns
WHERE table_schema=DATABASE() AND table_name IN ('run_telemetry','run_logs')
GROUP BY table_name;
SQL
```

Only on a fresh database with **two rows both showing 0**, run the following migration once and repeat the query. Skip it if both rows show 1. Stop if exactly one column is missing, a table is missing, or the check fails.

仅当全新数据库返回**两行且均为 0** 时，执行下方迁移一次并复查。两行均为 1 时跳过迁移。只缺一列、缺表或查询失败时停止。

```bash
docker compose exec -T mysql sh -c 'MYSQL_PWD="$MYSQL_PASSWORD" exec mysql -u loopforge loopforge' < migrations/001_run_obs_generated_columns.sql
```

Only after confirming **both columns are present**, run `bash scripts/install-schema-extensions.sh` to import the extensions and templates.

仅在复核**两列均已存在**后执行 `bash scripts/install-schema-extensions.sh` 导入扩展和模板。

## Login and acceptance / 登录和验收

Check `/api/health?ready=1`, register the first local administrator, set `AGENTFLOW_ALLOW_SIGNUP=false` in `.env` and repeat the same offline start for the selected mode. Confirm login works and signup is closed. Keep the same offline mode for manual approval checks and restarts. On failure, retain logs, volumes and credentials for recovery with the verified package.

检查 `/api/health?ready=1`。注册首个本地管理员，在 `.env` 中设置 `AGENTFLOW_ALLOW_SIGNUP=false`，按同一方式离线重建。复核登录有效且注册已关闭。人工审批验收及重启沿用相同离线方式。失败时保留日志、卷和凭据，使用已核验的包修复。
