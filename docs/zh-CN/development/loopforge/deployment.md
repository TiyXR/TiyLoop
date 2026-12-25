# LoopForge 部署方案

[架构调整](README.md) · [目录](../../README.md) · [English](../../../en/development/loopforge/deployment.md)

**计划状态，尚未部署。** 目标是在麒麟 Linux 的项目专用 Rootless Docker 上运行团队 Fork，自有 Windows 机器承担原生 CI。先在可信团队内验证，客户现场无需部署这套研发平台。本文中的路径和端口为建议值，实际值在 P01 登记。

## 运行位置与容量

| 位置 | 计划部署与边界 |
| --- | --- |
| 麒麟 Linux | 在 `$HOME/tiyloop/loopforge` 下管理运行配置和数据，Compose 项目 `tiyloop-loopforge`。保留已有 `tiyloop-dev` 环境，不复用其数据库、卷或网络，不进入其他产品目录 |
| 平台 | Fork 构建的应用、MySQL 8.4、上游迁移任务。MySQL 仅供 LoopForge 使用。平台和数据库用独立命名卷，工作区、对话和 CLI 数据位于 `LOOPFORGE_DATA_DIR`。不挂载整个家目录或 TiyLoop 主仓库 |
| 管理员与使用者 | 管理员先准备现有 SSH 隧道或内网入口，负责维护、Compose 健康检查和脱敏日志。使用者从工作台发起任务、看进度、处理失败和待确认项，日常操作无需登录主机 |
| 执行机器 | 使用上游支持的 Linux 或 macOS Runner 验证 Codex 本机登录。Windows 使用已有 CI Runner、.NET SDK、Visual Studio 和已安装的 Unreal Engine 工具链 |
| Windows 存储 | D 为 SSD 测试盘，F 为机械硬盘测试盘。复用已有下载和构建缓存。只在确有需要时把验收制品归档到 F，不跨盘复制整个工作区 |

上游[容量建议](https://github.com/Tencent/LoopForge/blob/v0.4.6/docs/deployment.md)为基础评估 2 vCPU、4 GiB 内存和 20 GiB 可用空间。同机运行沙箱和 Chromium 时建议从 4 vCPU、8 GiB 起。另计源码构建、镜像与工作区峰值。P01 先查 CPU 架构、内存、可用盘、端口和预计增量。P09 单独核对大型仓库预算。需要大量复制、整套备份或额外工程时，先说明来源、目标、预计用量和保留方式，获得许可后再做。

## 首次部署顺序

1. **核对宿主。** 使用现有项目连接，核对账户、目录归属、Python 3、curl、Git、Docker、Compose 和 BuildKit。核实 Docker context、`docker info` 中的 Rootless 标志及本地 Unix 套接字。使用实际路径，不假定系统 socket。KySec 拒绝执行时记录受阻程序与原因，按目标机现有机制处理。禁止切换全局 Docker、批量放行或关闭主机策略。
2. **选定候选。** 记录[主仓库子模块](fork.md)指向的 Fork 提交和上游标签。使用已有获准检出目录，仅以干净的 Fork 为构建上下文。按其 [Dockerfile](https://github.com/Tencent/LoopForge/blob/v0.4.6/Dockerfile) 构建，传入 `LOOPFORGE_COMMIT`，镜像名带完整 Fork SHA，保存镜像 ID，有仓库摘要时同时记录。保留第三方声明。主仓库、凭据和运行目录不进入构建。
3. **生成配置。** 在部署目录使用同一提交的 Compose、脚本及迁移文件。先设下表变量，使用[上游配置脚本](https://github.com/Tencent/LoopForge/blob/v0.4.6/scripts/configure.sh)生成本地 `.env` 和随机密钥。将未自动保存的 `LOOPFORGE_DOCKER_SOCKET` 等非密设置补入该文件。配置文件只在部署端保留，检查同名旧值和实际生效的非密配置，不输出完整环境。
4. **检查并启动。** 用 [Compose 的 platform 配置](https://github.com/Tencent/LoopForge/blob/v0.4.6/compose.yaml)检查项目名、网络、端口、镜像、数据目录和挂载。提前备好同架构镜像，用 `docker compose --profile platform up -d --no-build --pull never --wait` 启动。确认 MySQL 健康、迁移任务正常退出、平台就绪。再按[上游安装顺序](https://github.com/Tencent/LoopForge/blob/v0.4.6/scripts/install.sh#L210-L220)执行 `bash scripts/install-schema-extensions.sh`，核对扩展和初始模板已导入。记录实际 CLI 和 Runner 版本。禁止用浮动标签或自动拉取覆盖候选。
5. **首次使用。** 平台就绪后注册首位管理员，设 `AGENTFLOW_ALLOW_SIGNUP=false` 关闭自助注册，按上游方式重建平台容器并复核。检查 `GET /api/health?ready=1` 和工作台登录。选择项目，用无模型的脚本和人工审批示例完成首次运行。
6. **停机与复查。** 停止新派发，核对在途任务。用同一项目的 `docker compose --profile platform stop` 保留数据，原版本重启后核对管理员、项目、配置、原运行及产物。P01 记录初装步骤与用时。P02 才引入真实模型，P03 复用预设流程接入获准的仓库。

| 配置项 | 建议值及核对方式 |
| --- | --- |
| `COMPOSE_PROJECT_NAME` | `tiyloop-loopforge`，与原环境区分 |
| `LOOPFORGE_BIND`、`AGENTFLOW_HTTP_PORT`、`LOOPFORGE_PUBLIC_URL` | `127.0.0.1`、`18090`、`http://127.0.0.1:18090`。本机隧道映射相同端口。跨机 Runner 使用已有可达的内网地址或受控隧道，另核对回调可达性 |
| `LOOPFORGE_MYSQL_PORT` | 建议 `33315`，仅宿主回环。冲突时改用已核实的空闲端口 |
| `DOCKER_HOST`、`LOOPFORGE_DOCKER_SOCKET` | 前者可指定 `unix://` 形式的实际端点，后者为同一 socket 的绝对路径。只挂给平台容器。按 [Docker Rootless 文档](https://docs.docker.com/engine/security/rootless/tips/)核对 |
| `LOOPFORGE_DATA_DIR` | `$HOME/tiyloop/loopforge/data` 展开后的绝对路径，宿主与平台容器内路径相同，供同级沙箱挂载 |
| `LOOPFORGE_IMAGE`、`LOOPFORGE_MYSQL_IMAGE` | 固定候选 Fork 镜像和兼容的 MySQL 镜像。核对平台和默认沙箱的实际镜像。浏览器场景另固定匹配的 sidecar |

腾讯[发布镜像](https://github.com/Tencent/LoopForge/releases/tag/v0.4.6)只作差异定位。默认 `./start.sh` 会走发布镜像，`./start.sh dev` 使用[可变的本地标签](https://github.com/Tencent/LoopForge/blob/v0.4.6/compose.dev.yaml)。两者都不能单凭启动成功认定 Fork 已验收。离线传输只带所需同架构镜像和配置增量，核对摘要。

## Codex、CI 和恢复

- 按[本机登录说明](https://github.com/Tencent/LoopForge/blob/v0.4.6/docs/conversation-native-cli.md#L27-L31)在受支持的执行机和对应系统账户中确认登录，复用[上游续期机制](https://github.com/Tencent/LoopForge/blob/v0.4.6/docs/runner-login-refresh.md)。只有 Windows 登录或系统钥匙串时先记为待解决，不跨机复制个人凭据，不用 API Key 的成功替代本机登录验证。
- [原生 Windows Runner 仍是上游需求](https://github.com/Tencent/LoopForge/issues/1939)。选择企业已使用的 [GitHub Actions](https://docs.github.com/en/actions/reference/runners/self-hosted-runners) 或 [Gitea Runner](https://docs.gitea.com/runner/2/installation/binary/)，按标签调用授权机器。核对 CI 拉取的提交和真实工具链。任务只传必要输入，回传作业链接、失败摘要和制品引用。
- 运行异常先查原 Run、Runner、进程和 CI 状态。无法确认退出时暂停该任务，禁止直接重派。平台 socket 可以控制同一 Docker daemon 的其他资源，Compose 项目名只区分资源。仅限可信团队，不能满足现场边界时调整部署环境。
- 升级前对照[迁移清单](https://github.com/Tencent/LoopForge/blob/v0.4.6/docs/deployment.md#which-migrations-an-upgrade-needs)，登记当前提交、镜像、配置和数据库版本。先停接新任务，确认恢复条件。升级后复查原项目、账号关联、角色模板、配置和运行历史，无需重新接入。需要回退且数据兼容时恢复上一个已验证镜像及配置。存在不可逆迁移时，先具备获准的数据库恢复路径，否则不升级。停用试点仅停止本项目，保留卷和记录，禁止全机清理。

---

[← Fork 与界面](fork.md) · [P01–P10 验收 →](acceptance.md)
