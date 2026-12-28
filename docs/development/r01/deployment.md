# R01 环境、安装与清理

[阶段计划](README.md) · [服务设计](../../architecture/windows-runner.md) · [任务分配](tasks.md) · [验收](../../acceptance/r01.md)

按实际环境核对以下步骤。先确认授权、可用时段与空间，再安排实际操作。

## 一份平台，三种执行环境

| 位置 | 用途 | 联调前核对 |
| --- | --- | --- |
| 麒麟 Linux | 单份 LoopForge 平台与必要存储 | 系统与处理器架构、Compose 和镜像兼容性、专用目录、可用端口、容量上限及机器通道 |
| A | Windows 11 x64 构建机、正式开发执行机 | Go、NSIS、Git、指定用户已有 Codex 登录、允许修改的样例与可重复检查 |
| B | 已装 Codex 的独立回归机 | 实际系统、可用工具与登录会话。可关闭 AI 能力做早期联调，不能代替无 AI 终验 |
| 现场验证机 | 独立的干净 Windows 11 x64 实机或虚拟机 | 无 AI 客户端、账号或登录材料，仅安装现场执行器。准备可核对的样例版本、失败命令和测试窗口 |

## 离线交付与早验

按固定版[离线安装说明](https://github.com/Tencent/LoopForge/blob/v0.4.6/docs/deployment.md#offline-installation-and-private-registries)、[启动脚本](https://github.com/Tencent/LoopForge/blob/v0.4.6/start.sh)和 [Compose](https://github.com/Tencent/LoopForge/blob/v0.4.6/compose.yaml)核对以下顺序。无需 TiyLoop 工作台。

1. **A 准备材料。** T02 会话先核实 A 的 Linux 镜像构建环境与麒麟 Docker 的处理器架构一致。按提交和摘要配对平台镜像与同版 Windows x64 Runner、Gate。平台有改动时使用对应 Fork 镜像，显式设置 `LOOPFORGE_IMAGE`，不能沿用 Compose 默认的云端上游镜像。备齐 MySQL 8.4 等所需镜像、同版 Compose、启动与配置脚本和迁移文件。A、B 早验使用 Windows 组件，T07 再由 A 生成安装包。
2. **麒麟单份装载。** T06 会话核实 Docker、Compose、Python 3、专用目录和数据卷，按已有占用、归档体积、装载后空间与数据预算核对容量。不足则暂停。按摘要复用已有镜像，缺项从 A 离线交付，按需用 `./start.sh load-images loopforge-images.tar` 装载一次。各会话共用这套 R01 平台，不覆盖共享数据或复制整套环境。
3. **启动并核对。** 在麒麟专用位置核对 `LOOPFORGE_IMAGE` 等本地镜像引用、端口和挂载，凭据由目标环境生成。用 `LOOPFORGE_OFFLINE=1 ./start.sh` 启用 Compose 的 `platform` 配置组。依次核实 MySQL 健康、`artifact-migration` 成功退出、平台启动及新库初始化。已有专用库按版本核对迁移。确认 `/api/health?ready=1` 就绪后，为各机分别准备内部一次性材料，标明站点、用途和指定用户，留在本地。从 A、B 实测机器通道连通和登记身份。
4. **先验两端。** T03 现场命令路径可用后，A 按新提交重建受影响组件并复核配对，T06 按[公开接口早验](tasks.md)在 A、B 验证绑定、请求和回传，不等正式安装包。构建、安装与运行不依赖 GitHub 在线服务，真实 Codex 调用另核账户可用性和授权。

## 安装与联调顺序

1. 核对 T07 安装包与平台候选的配对关系，B 用同一候选独立验证。
2. 运行 `TiyLoop-Runner-Setup.exe`，验证拒绝、超时及允许管理员授权的结果。核对系统操作默认关闭，只有明确选择才启用。授权后核对同一程序的两个服务账户、立即启动和唯一平台登记。已有目标用户登录时当场检查 Desktop，无需注销再登录。
3. 按[九项验收](../../acceptance/r01.md)核对重启、登录和注销前后的身份与能力。先用低成本脚本在 A、B 核对机器绑定、失败回传、重连与取消。重启和断线只作用于获准的验证机，平台变更须错开其他验证。
4. 固定候选后，在 A 验证真实开发，在 A 与干净现场机之间验证请求、执行、回传和判断。只流转必要样例，不复制用户工作区。保留两端运行引用，无法关联时记录阻塞。

## 收尾

回查在途执行并确认停止，恢复系统操作样例。保留验收需要的候选、脱敏结果和失败记录。按实际授权只清理清单中确认不再使用的本次临时文件、登记材料和专用资源。共享目录、卷、镜像、其他任务及用户数据保持原状。仍有引用或归属不清时标明保留位置与占用，不做批量清理。
