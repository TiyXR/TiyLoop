# Windows Runner 服务化

[架构总览](overview.md) · [后台接入](loopforge.md) · [R01 验收](../acceptance/r01.md) · [R02 验收](../acceptance/r02.md)

**一个安装入口，区分本地执行机与现场执行器。** 复用机器连接、进程和桌面操作能力。开发者的本地执行机可以运行 AI 任务。项目的现场机器只安装执行器，不安装 AI 客户端、不探测模型或账号、不运行 AI 任务。需要图形操作时现场桌面组件也只执行具体操作。

## 安装和运行

1. 本地执行机从开发者「我的资源」登记，现场执行器从项目的「现场机器」登记。主仓负责生成带站点、用途、目标范围和一次性登记信息的安装材料。安装人员运行 `TiyLoop-Runner-Setup.exe`，无需手工复制命令或密钥。
2. 安装时由 Windows 请求管理员确认，为 Runner Service 授予执行所需的系统管理权限，注册自动启动服务并立即启动。授权被拒绝、安装中断或启动失败时，显示实际停止位置。未登记成功的机器不能显示在线。
3. 服务经机器入口向 LoopForge 登记、连接并报告能力。重启由 Windows 自动拉起服务。断线后恢复原身份，先核对在途任务。更新或重新连接不重复创建机器。
4. 目标用户登录后，Runner Desktop 在该用户的会话中自动启动。桌面退出、注销或不可用时更新能力，后台服务继续运行。安装时已有登录会话的机器也要核实桌面组件是否就绪。
5. 更新和卸载走 Windows 标准机制。先核实正在执行的工作，正常结束本次进程及其子进程。更新后复核机器身份和版本，卸载后停止组件、移除服务及自启项，保留托管软件与用户数据。

## 任务在哪个环境执行

| 组件 | 身份与启动条件 | 适合的任务 |
| --- | --- | --- |
| Runner Service | 安装时授权的 Windows 服务身份，开机自启，支持无人登录 | 机器连接、后台采集、非交互脚本、已授权的安装更新与系统服务管理 |
| Runner Desktop | 当前目标用户登录后启动，使用该用户已有权限和工具环境 | 本地执行机可复用本机 Codex 登录、开发和测试。现场仅提供图形软件启动、操作和截图等执行能力 |

Windows 服务处于非交互会话，服务身份也不自动继承登录用户的配置。服务负责已授权的系统操作，无需每一步重复弹出 UAC。桌面组件和普通 AI 任务不继承后台服务的管理员权限。实际权限不足时报告具体操作和原因，不将其记为执行成功。见微软的[交互式服务](https://learn.microsoft.com/zh-cn/windows/win32/services/interactive-services)和[服务账户说明](https://learn.microsoft.com/zh-cn/windows/win32/services/localsystem-account)。

受信任机器可使用「本机直接运行」。根据任务选择所需环境中已安装的 PowerShell、批处理、Python 等工具，记录执行环境、退出状态和产物。用 Git 工作树或独立检出区分工作目录，如实展示隔离能力。强制隔离的任务只交给具备相应能力的环境。

## 工作台怎样解释机器状态

| 观察到的状态 | 工作台提示和处理 |
| --- | --- |
| 后台在线，桌面不可用 | 显示「后台可用」。后台任务可继续，需图形交互的任务显示「等待桌面」 |
| 桌面可用，所选模型尚未就绪 | 指出机器和缺少的能力。需要用户登录时在对应机器完成登录，工作台不收取模型凭据 |
| 现场只有执行器 | 正常状态。LoopForge 调用本地执行机指挥调查和修复，现场执行器按指令采集、更新和复测 |
| 执行中断线或注销 | 保存最后确认的步骤，回连后核对原任务、尝试与产物。更新结果未知时先查实际版本 |
| 用户请求取消 | 区分「正在取消」和「已取消」。核实相关进程退出，按策略保留或回收本次工作区，不停止其他任务或整台服务 |

## 复用范围与仓库归属

R01 从 [Tencent/LoopForge v0.4.6](https://github.com/Tencent/LoopForge/releases/tag/v0.4.6) 的提交 `86bcbcd7cc033f259ff92d69694b8f1561e48445` 开始。先核对原生[本机登录](https://github.com/Tencent/LoopForge/blob/v0.4.6/docs/runner-login-refresh.md)与社区的 [Windows 平台适配](https://github.com/Tencent/LoopForge/pull/881)、[任务执行](https://github.com/Tencent/LoopForge/pull/882)、[安装与更新](https://github.com/Tencent/LoopForge/pull/875)。这些是待验证的复用来源，不能据此判定 Windows 已可用。

- **LoopForge Fork** 负责通用安装、服务和桌面组件、机器身份、路径和文件锁、进程树回收、脚本与 Git 兼容、机器能力识别。优先采用 Windows [服务控制管理器](https://learn.microsoft.com/zh-cn/windows/win32/services/automatically-starting-services)和 Go [windows/svc](https://pkg.go.dev/golang.org/x/sys/windows/svc)，保留适用的上游许可和贡献来源。
- **TiyLoop 主仓** 负责安装包的业务入口、项目关联、机器用途、状态说明、部署和复测规则。R01 使用内部非业务登记材料验证执行端，R02 再验收通过工作台取得安装包和完成关联的全过程。
