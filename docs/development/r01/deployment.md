# R01 环境、安装与清理

[阶段计划](README.md) · [服务设计](../../architecture/windows-runner.md) · [任务分配](tasks.md) · [验收](../../acceptance/r01.md)

试验站只运行在 A 的现有 Ubuntu（WSL2）中。麒麟不再承载试验站。各会话共用同一站点和数据库，不开并行站。操作前核对授权、时段和空间。

## 一份平台，两台执行机

| 位置 | 用途 | 联调前核对 |
| --- | --- | --- |
| A 的 Ubuntu（WSL2） | 运行 LoopForge 和 MySQL | 专用环境总预算 35 GiB，含系统、镜像、构建缓存与数据卷。核对当前占用、构建峰值和数据增长余量 |
| A | Windows 11 x64 构建机、正式开发执行机 | Go、NSIS、Git、指定用户已有 Codex 登录、允许修改的样例与可重复检查 |
| B | Windows 11 x64 独立回归机与低权限现场执行机，可保留协作 Codex | 核对现场 Worker 的账户和接单记录，准备可核对的样例版本、失败命令和测试窗口 |

## 离线交付与早验

按固定版[离线安装说明](https://github.com/Tencent/LoopForge/blob/v0.4.6/docs/deployment.md#offline-installation-and-private-registries)、[启动脚本](https://github.com/Tencent/LoopForge/blob/v0.4.6/start.sh)和 [Compose](https://github.com/Tencent/LoopForge/blob/v0.4.6/compose.yaml)核对以下顺序。无需 TiyLoop 工作台。

1. **配对并复用。** T02 在 A 上按提交和摘要核对 Fork 的 Linux amd64 平台镜像、Windows x64 Runner 与 Gate，备齐同版 Compose、启动与配置脚本、迁移文件及 MySQL 8.4 镜像。显式设置 `LOOPFORGE_IMAGE` 指向配套镜像。复用现有 Rootless Docker 中的镜像和数据卷，仅重建受变更影响的组件。
2. **先查现有站点。** T06 核对 WSL、Docker、Compose 服务和 `/api/health?ready=1`。站点健康时直接复用。WSL 退出或 A 重启后，先恢复原实例并复核端口、挂载和数据卷，再从 A、B 确认入口可达。联调期间保持 WSL 运行。
3. **区分初始化与恢复。** 首次部署用本地镜像离线启动 Compose 的 `platform` 配置组。依次确认 MySQL 健康、`artifact-migration` 成功退出、平台就绪，再按同版顺序完成空库迁移并核对表结构和索引。已有库只补经核实缺失的迁移，恢复服务不重跑初始化。
4. **先验脚本。** T03 现场命令路径可用后，A、B 用配套 Windows 组件核对各自的登记身份，经同一原生入口验证[绑定、请求与回传](tasks.md#t06-公开接口早验)。绑定机直接运行无需沙盒，要求隔离的任务不得降级。T07 再由 A 生成安装包，真实 Codex 调用另核授权。

## 安装与联调顺序

1. 核对 T07 安装包与平台候选的配对关系，B 用同一候选独立验证。
2. 运行 `TiyLoop-Runner-Setup.exe`，验证拒绝、超时及允许管理员授权的结果。核对系统操作默认关闭，只有明确选择才启用。授权后核对同一程序的两个服务账户、立即启动和唯一平台登记。已有目标用户登录时当场检查 Desktop，无需注销再登录。
3. 按[九项验收](../../acceptance/r01.md)核对重启、登录和注销前后的身份与能力。先用低成本脚本在 A、B 核对机器绑定、失败回传、重连与取消。重启和断线只作用于获准的验证机，平台变更须错开其他验证。
4. 固定候选后，在 A 验证真实开发和本机 AI 请求，由 B 的低权限 Worker 执行现场脚本，自动回传 A 判断。核实 B 的 Worker 不探测或调用 AI，开发人员未登录，现场工作区无 Git 检出。只流转必要样例，不复制用户工作区。保留两端运行引用，无法关联时记录阻塞。

## 收尾

回查在途执行并确认停止，恢复系统操作样例。保留验收需要的候选、脱敏结果和失败记录。按实际授权只清理清单中确认不再使用的本次临时文件、登记材料和专用资源。共享目录、卷、镜像、其他任务及用户数据保持原状。仍有引用或归属不清时标明保留位置与占用，不做批量清理。
