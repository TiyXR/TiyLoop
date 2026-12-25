# LoopForge 离线交付与本地部署

[架构](README.md) · [P01 任务](p01/README.md) · [验收](p01/acceptance.md) · [English](../../../en/development/loopforge/deployment.md)

**P01 部署步骤。** 结果记录在本地验收报告中。 GitHub 只承担 TiyLoop 自身研发侧的源码管理、构建和制品存储。交付边界是一份版本化离线包。安装人员取得包后，依靠已有的本地宿主工具即可部署，全程无需 GitHub、GHCR、云端 Runner 或远程仓库。部署端不接收 Actions 发起的连接。

## 实施前核对

- **宿主。** 在麒麟 Linux 核对账号、实际目录、CPU 架构、内存、可用盘、端口、Bash、Python 3、Docker 和 Compose。核对当前 Docker context、`docker info` 的 Rootless 标志、数据根、套接字、配置和守护进程启动方式。保持项目专用 Docker，禁止切换全局服务或放宽 KySec 全机策略。
- **容量。** [上游基础估算](https://github.com/Tencent/LoopForge/blob/v0.4.6/docs/deployment.md#container-installation)为 2 vCPU、4 GiB 内存、20 GiB 可用空间。同机运行沙箱和 Chromium 时建议从 4 vCPU、8 GiB 起。P01 先按 30 GiB 可用空间规划，按镜像、传输包、卷及工作区峰值复核。D 盘为 SSD，F 盘为机械盘。仅按需中转交付包，无需跨盘复制工程。大量复制、额外工程或整套备份仍需先说明来源、目标、占用与保留方式并获准。
- **兼容性。** 先核对目标架构再选同架构构建机。此前麒麟上的 BuildKit 探测曾阻塞，P01 不在目标机编译或运行跨架构探针。确认能以现有网络设施单独验证项目离线运行，保留本地管理连接。

## 研发侧构建与交付

1. 从[团队 Fork](fork.md)默认分支手动触发 GitHub Actions。记录实际检出 SHA，核对主仓库子模块指向同一提交。T03 与 T04 并行时先按冻结的 Fork SHA 构建，待两端一致后再交付。沿用[上游构建步骤](https://github.com/Tencent/LoopForge/blob/v0.4.6/.github/workflows/platform.yml)，不触发正式发布、自动部署或创建版本标签。
2. 首选公开仓库[标准 Linux Runner](https://docs.github.com/en/actions/reference/runners/github-hosted-runners)，目标为 x64 时用 `ubuntu-24.04`。记录耗时、磁盘峰值及用量。空间不足时先减少中间文件，再评估 Team 的 [4 核、150 GB 大型 Runner](https://docs.github.com/en/actions/reference/runners/larger-runners)，按[当期计费与预算](https://docs.github.com/en/billing/concepts/product-billing/github-actions)决定，不自动切换到付费资源。
3. 只用干净的 Fork 检出作为[原有 Dockerfile](https://github.com/Tencent/LoopForge/blob/v0.4.6/Dockerfile)的构建上下文。传 `LOOPFORGE_COMMIT=<完整 Fork SHA>`，镜像标为 `tiyloop/loopforge:sha-<完整 Fork SHA>`。将构建结果加载到该作业的 Docker，核对镜像 ID 和 `/app/loopforge-commit`。按目标架构准备固定补丁版本的 MySQL 8.4，记录其来源摘要。
4. **线上只维护一套可复用内容。** 版本清单按架构引用镜像和安装材料的确定摘要。相同内容跨版本复用，避免将同一完整包重复上传到 [Actions Artifact](https://docs.github.com/en/actions/how-tos/manage-workflow-runs/download-workflow-artifacts)、Release 和镜像仓库。排除 CI 生成的 `.env`、凭据、客户资料、工作区和运行目录。
5. **在交付人员的电脑上制包。** 选择目标版本和架构，用下载工具对照共享缓存，仅补齐缺失内容。逐项校验后只导出本次所需的完整安装材料。首选 [GHCR + regctl](p01/delivery-options.md)。GHCR 仅在研发侧保存分层镜像与安装制品。Windows 制包机用 `regctl` 填充本地 OCI 缓存，并从缓存导出指定架构的镜像和安装文件。现场不依赖该仓库或制包机。
6. **核对离线格式。** 以[上游离线导出](https://github.com/Tencent/LoopForge/blob/v0.4.6/scripts/offline-images.sh#L52-L75)为兼容性参照。在具备 Docker 的制包环境备齐两份镜像、设定本地版本标签并关闭浏览器辅助容器后，可用 `bash start.sh export-images loopforge-images.tar` 作对照。单独导出两份 TAR 时，导入标签必须匹配实际配置。选择一种成品格式，避免同时保留两套大包。

| 交付内容 | 核验办法 |
| --- | --- |
| Docker 可加载的镜像归档 | 平台及默认沙箱共用 Fork 镜像，数据库和一次性迁移任务共用 MySQL 镜像。记录架构、标签、镜像 ID 及可用的仓库摘要 |
| 同一提交的安装文件 | `start.sh`、`compose.yaml`、所需 `scripts/`、`migrations/` 含种子 SQL、许可证和第三方声明。保留路径和 Linux 换行。检查脚本引用和挂载文件齐全，无需复制整个仓库 |
| 版本清单与校验文件 | 上游标签、Fork SHA、构建作业、文件大小和 SHA-256。研发侧交付时补记主仓库提交、gitlink 和包摘要。提供非密配置说明、先决条件、安装与恢复步骤，目标端复核后才启用 |

## 单目录替换旧开发环境

**唯一部署根为 `$HOME/tiyloop/dev`。** 将安装文件和本机 `.env` 放在根下，`data/` 存工作区和 CLI 数据，`images/` 用于临时交付，`evidence/` 存脱敏验收记录。数据库与平台数据使用各自的命名卷。部署工作不进入 JAWorld 目录。

1. 先验证包的完整性、架构、容量、安装依赖及本地恢复材料。清点旧 `tiyloop-dev` 的容器、网络、卷、专用数据库、镜像、挂载目录和启动项。用项目标签、实际路径和引用关系区分旧应用与 Rootless Docker 自身资源。记录其他项目的基线。
2. 正式实施时停止旧派发，核对并结束在途工作。仅移除确认专属于旧应用的组件和废弃数据，取消其自启动。原地复用目录，保留 Docker 程序、运行所需的配置与数据根、Compose、连接和共享资源。不得整目录删除、全机清理或按名称猜测归属。归属不明时暂停对应操作。
3. 不维持第二套环境，不迁移旧数据库，也不以整套备份作为回退方案。替换前检查失败则不拆旧栈。替换后首次安装失败，保留诊断资料并用已核验的本地包修复重装。旧应用数据清理后不能靠 Git 归档恢复。

## 现场配置与启动

下表为开发环境约定。端口冲突时选择经核实的空闲端口，更新实际地址与隧道记录。所有路径先展开为目标机绝对路径。

| 配置项 | 值与要求 |
| --- | --- |
| `COMPOSE_PROJECT_NAME` | `tiyloop-loopforge`。核对实际网络、平台和 MySQL 卷与该项目一致 |
| `LOOPFORGE_BIND`、`AGENTFLOW_HTTP_PORT`、`LOOPFORGE_PUBLIC_URL` | `127.0.0.1`、`18090`、`http://127.0.0.1:18090`。管理员建立同端口 SSH 隧道。远端 Runner 在后续阶段另核对可达性 |
| `LOOPFORGE_MYSQL_PORT` | `33315`，仅宿主回环 |
| `DOCKER_HOST`、`LOOPFORGE_DOCKER_SOCKET` | 前者指向实际的本地 `unix://` 端点，后者为同一套接字的绝对路径。只挂给平台容器。见 [Docker Rootless 文档](https://docs.docker.com/engine/security/rootless/tips/) |
| `LOOPFORGE_DATA_DIR` | `$HOME/tiyloop/dev/data` 展开后的绝对路径，宿主及平台容器内相同，供同级沙箱挂载 |
| `LOOPFORGE_IMAGE`、`LOOPFORGE_MYSQL_IMAGE` | 与交付清单中的本地标签一致，分别核对镜像 ID。不得用浮动标签替代 |
| `LOOPFORGE_OFFLINE`、`LOOPFORGE_RELEASE_CHECK`、`AGENTFLOW_BROWSER` | `1`、`0`、`off`。禁用在线拉取、版本检查和可选浏览器辅助容器。人员仍通过浏览器访问工作台 |

**按包选择启动步骤。** 下文第 1–3 步的脚本命令适用于默认安装。若包内 `version.json` 指定 `install_mode=kylin`，按随包[安装手册](../../../../tools/delivery/INSTALL.md)的麒麟步骤导入、生成配置、启动和导入扩展，保留相同的离线观察、登录与重启检查。遇到空卷属性复制失败时，核实镜像目录后按手册配置 [`nocopy`](https://docs.docker.com/engine/storage/volumes/#mounting-a-volume-over-existing-data)。Compose 按[挂载目标合并](https://docs.docker.com/reference/compose-file/merge/#unique-resources)，逐项核对实际挂载。将站点配置、逐文件审批及重建耗时计入验收。

1. **开始离线观察。** 从交付包到位到 P01-17 结束，按[验收要求](p01/acceptance.md)验证安装端、平台、沙箱和工作台不依赖 GitHub。先核验包及 Docker 端点，按[上游离线安装说明](https://github.com/Tencent/LoopForge/blob/v0.4.6/docs/deployment.md#offline-installation-and-private-registries)在部署根对清单中的每份归档分别执行 `bash start.sh load-images images/<归档名>.tar`，核对实际加载结果。
2. **生成本地配置。** 先设置上表变量，再运行 [`bash scripts/configure.sh`](https://github.com/Tencent/LoopForge/blob/v0.4.6/scripts/configure.sh) 生成本机密钥。核对并补全脚本未持久化的非密值，尤其是套接字、版本检查和镜像标签。按[上游 Compose](https://github.com/Tencent/LoopForge/blob/v0.4.6/compose.yaml)核对实际服务、镜像和挂载，避免输出完整环境。缺文件或镜像时先修正交付包。
3. **离线启动。** 使用 `LOOPFORGE_OFFLINE=1 bash start.sh -d`。核对[安装器离线路径](https://github.com/Tencent/LoopForge/blob/v0.4.6/scripts/install.sh#L175-L178)使用 `--no-build --pull never`，MySQL 健康，`artifact-migration` 正常退出，平台就绪。确认安装器随后完成[扩展和模板导入](https://github.com/Tencent/LoopForge/blob/v0.4.6/scripts/install-schema-extensions.sh)。检查 `GET /api/health?ready=1`。不启用源码构建或在线更新。
4. **本地登录。** 在全新数据库上按[上游账号流程](https://github.com/Tencent/LoopForge/blob/v0.4.6/docs/deployment.md#accounts)注册首位本地管理员。设 `AGENTFLOW_ALLOW_SIGNUP=false`，用同一配置离线重建平台容器，确认既有账号能登录，自助注册已关闭。无需 OAuth、模型密钥或真实仓库。
5. **验收与重启。** 从工作台打开体验项目，完成脚本与人工审批。停止接收任务并核对在途状态，用 `docker compose --profile platform stop` 保留数据，按相同离线路径启动。复核同一运行与产物，再独立运行一次。记录操作步骤、耗时和人工干预项。

## 本地维护与后续接入

- 升级前核对随包提供的[迁移清单](https://github.com/Tencent/LoopForge/blob/v0.4.6/docs/deployment.md#which-migrations-an-upgrade-needs)，保留上一已验证版本的本地包、配置及数据库版本。暂停派发，确认恢复条件，用新包离线更新。复查项目、账号、角色及历史。回退先核实数据兼容性。不可逆迁移缺少获准的数据库恢复路径时不升级。升级及回退须另行实测。
- 运行异常先查原 Run、Runner、进程和 CI 状态。无法确认退出时暂停该任务，禁止直接重派。平台 socket 可以控制同一 Docker daemon 的其他资源，Compose 项目名只区分资源。仅限可信团队，不能满足现场边界时调整部署环境。
- P02 在 Windows 用户会话中启动[原生个人 Runner](p02/windows-runner.md)，沿用 SSH 回环转发连接麒麟。通过[本机登录路径](p02/codex-login.md)调用模型。优先复用[上游机器登录](https://github.com/Tencent/LoopForge/blob/v0.4.6/docs/conversation-native-cli.md#L27-L31)与[续期机制](https://github.com/Tencent/LoopForge/blob/v0.4.6/docs/runner-login-refresh.md)。Windows 负责模型连接，平台保持本地部署。禁止跨机复制个人凭据或以 API Key 代替登录验收。
- P03 在同一麒麟开发栈原位更新至 `0.1.0.6`，复用原 MySQL。Windows A 在原工作区串行运行五个角色，收尾已停止 Runner 和临时转发。旧 P02 角色补填相对材料路径并重新预检。回退前先停止派发，核对角色和流程兼容性，不能用旧 Runner 接收新角色任务。见 [Windows Runner 通用化](p03/windows-runner.md)和[受影响回归](p03/acceptance.md)。
- P04 计划在同一开发栈和 Windows A 上执行[三组对照](p04/experiments.md)。沿用本地认证、临时转发和现有事件通道。T08 单独固定正式候选，核对与 P03 对照的差异。切换与收尾要求见 [P04 技术方案](p04/technical.md)。
- P06 由现有本地 CI 调用自有 Windows Runner 及 .NET、Visual Studio、Unreal Engine 工具链。按标签核对机器、提交和真实作业结果。受管产品的源码、测试、日志和制品留在本地。

---

[← Fork 与界面](fork.md) · [P01 任务与验收 →](p01/README.md)
