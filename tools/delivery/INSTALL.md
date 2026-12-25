# P01 offline installation / P01 离线安装

For an approved fresh installation on Linux amd64 with Bash, Python 3, GNU tar, sha256sum, a project-specific Rootless Docker daemon and Compose. Confirm available space, ports, recovery materials and the local Docker endpoint. Keep external access disabled. Stop if a check fails or the destination still contains an earlier deployment.

适用于已批准的 Linux amd64 全新安装。需要 Bash、Python 3、GNU tar、sha256sum、项目专用的 Rootless Docker 和 Compose。确认空间、端口、恢复材料及本地 Docker 端点，全程保持外网断开。检查失败或目标仍有旧部署时停止。

In the delivery directory, compare the first hash with the separate delivery record, then verify all files. Check the version and commits in `version.json`. Extract to the approved installation root. Use `docker image inspect` to compare each loaded tag, architecture and image ID with `components` in the record.

在交付目录中，将第一条命令的摘要与独立交付记录比对，再校验所有文件。核对 `version.json` 中的版本和提交，解包到指定部署根。加载后通过 `docker image inspect` 逐一核对 `components` 中的标签、架构和镜像 ID。

```bash
sha256sum SHA256SUMS
# Continue only on a match. 摘要一致后才继续。
sha256sum -c SHA256SUMS
cat version.json
```

Before either load, export `DOCKER_HOST=unix://<absolute project socket path>` in the current shell. Check the daemon, Docker root directory and Rootless status with `docker info`. Repeat in each new shell. Compose's `.env` does not configure the parent shell.

加载前先在当前终端执行 `export DOCKER_HOST=unix://<项目套接字绝对路径>`，用 `docker info` 核实守护进程、Docker 数据根和 Rootless 状态。新终端需重新设置，Compose 的 `.env` 不会回写当前终端。

```bash
package=$PWD
cd "$HOME/tiyloop/dev" || exit 1
tar -xf "$package/install.tar" &&
  bash start.sh load-images "$package/loopforge.tar" &&
  bash start.sh load-images "$package/mysql.tar" &&
  LOOPFORGE_OFFLINE=1 LOOPFORGE_DATA_DIR="$PWD/data" bash scripts/configure.sh
```

Keep the generated secrets local. Edit the non-secret values in `.env` before starting. Set `DOCKER_HOST` to the verified local `unix://` endpoint and `LOOPFORGE_DOCKER_SOCKET` to its absolute path. Set `LOOPFORGE_IMAGE` and `LOOPFORGE_MYSQL_IMAGE` to the two exact tags from `version.json`. Confirm the settings below.

生成的密钥只留在本地。启动前修改 `.env` 非密配置，将 `DOCKER_HOST` 设为已确认的本地 `unix://` 端点，`LOOPFORGE_DOCKER_SOCKET` 设为同一套接字绝对路径。按 `version.json` 中的两个完整标签设置 `LOOPFORGE_IMAGE` 和 `LOOPFORGE_MYSQL_IMAGE`，核对以下配置。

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

Start with `LOOPFORGE_OFFLINE=1 bash start.sh -d`. Check `/api/health?ready=1`, register the first local administrator, set `AGENTFLOW_ALLOW_SIGNUP=false` and repeat the offline start. Confirm login works and signup is closed. On failure, preserve logs and correct the issue with the verified package. Keep existing volumes and credentials intact.

执行 `LOOPFORGE_OFFLINE=1 bash start.sh -d`，检查 `/api/health?ready=1`。注册首个本地管理员后，设置 `AGENTFLOW_ALLOW_SIGNUP=false` 并再次离线启动，复核登录有效且注册已关闭。失败时保留日志，使用已核验的包修复，保留已有卷和凭据。
