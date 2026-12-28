# Windows Runner 移植与服务化设计

[架构总览](overview.md) · [后台接入](loopforge.md) · [R01 计划](../development/r01/README.md) · [R01 验收](../acceptance/r01.md) · [R02 工作台](../acceptance/r02.md)

**设计范围**　首验 Windows 11 x64，保留 Linux 行为。开发已开始。以下执行分工已确定，安装、权限和运行行为仍待实机验证。

## 从固定提交筛选差异

起点为 [Tencent/LoopForge v0.4.6](https://github.com/Tencent/LoopForge/releases/tag/v0.4.6) 的 `86bcbcd7cc033f259ff92d69694b8f1561e48445`。沿用[上游 Go 依赖](https://github.com/Tencent/LoopForge/blob/v0.4.6/go.mod)和原生机器协议。

| 已核对的来源 | 选取范围与缺口 |
| --- | --- |
| 同基线 Fork `bc54a5cfaaf83b88b84504f87de2a5cb8235195c` | 候选为 `internal/` 下 45 个源码文件、17 个测试文件和 `docs/windows-runner-sources.md`。补丁预检仅说明可应用。逐项筛选锁、路径、文件元数据、进程、Git、登录文件与 Gate 适配，保留有效回归测试。不导入整段历史、业务、流水线或无关脚本 |
| [Jian-debug/LoopForge 固定提交](https://github.com/Jian-debug/LoopForge/commit/b18ce22e06fb9378ab7750258f3da02d23e97f58)及[社区整合](https://github.com/Jian-debug/LoopForge/commit/ccdcfcc1081c57666f465ba3115ebf7bfa7010fb) | 按需参考绑定机器[直接运行路径](https://github.com/Jian-debug/LoopForge/blob/b18ce22e06fb9378ab7750258f3da02d23e97f58/internal/runner/daemon.go#L1246)及[进程树测试](https://github.com/Jian-debug/LoopForge/blob/b18ce22e06fb9378ab7750258f3da02d23e97f58/internal/processgroup/process_windows_test.go)，不能直接沿用依赖旧驱动的分支 |
| AaronWangCong 的 [#881 平台适配](https://github.com/Tencent/LoopForge/pull/881)、[#882 任务执行](https://github.com/Tencent/LoopForge/pull/882)、[#875 安装与更新](https://github.com/Tencent/LoopForge/pull/875) | 核对时三项均未合入，#875 为草稿。改动有叠加，按文件与行为去重，不顺次整包合并。脚本适配不能引入现场 Git Bash 依赖 |

保留贡献者、原提交、适用的[上游许可](https://github.com/Tencent/LoopForge/blob/v0.4.6/LICENSE)与[社区许可](https://github.com/Jian-debug/LoopForge/blob/b18ce22e06fb9378ab7750258f3da02d23e97f58/LICENSE)及第三方声明，主体为 MIT。替换后移除重复入口与失效测试，保留能覆盖 Windows 和 Linux 行为的用例。

## 直接运行与工具边界

- 固定版[沙箱契约](https://github.com/Tencent/LoopForge/blob/v0.4.6/docs/api/registry.md#L180-L184)已移除 `local`，`native` 使用 Linux bwrap 或 macOS seatbelt。仅在受信任且明确绑定的机器提供「本机直接运行」，如实报告无沙箱隔离。工作树或独立检出只分开目录。要求隔离时匹配相应环境，缺能力则阻塞，禁止自动降级。
- [Runner 命令路径](https://github.com/Tencent/LoopForge/blob/v0.4.6/internal/runner/daemon.go#L941-L966)使用 `sh -lc`，带执行材料的路径还涉及仓库准备。Windows 默认 PowerShell，按任务使用批处理、Python 或其他已装工具。核对中文与空格路径、参数、工作目录、输出和退出码。研发改动在本地执行机核对 Git 检出、差异和提交。现场纯命令须验证可独立于仓库检出运行，工具缺失明确报缺。
- [下载端](https://github.com/Tencent/LoopForge/blob/v0.4.6/internal/httpapi/runner_binary.go#L97-L116)和 [Gate 查找](https://github.com/Tencent/LoopForge/blob/v0.4.6/internal/runtime/gate_mcp.go#L53-L63)只列 Darwin、Linux。以同一提交构建 `cmd/agentflow-runner` 和 `cmd/agentflow-gate-mcp` 两个 Windows x64 目标，验证同目录的两个可执行文件能被正确找到。首轮本地随包交付，关闭 Runner [自动更新](https://github.com/Tencent/LoopForge/blob/v0.4.6/cmd/agentflow-runner/main.go#L38)，不假定原生下载已支持 Windows。

## 一台机器，一个平台登记身份

同一安装包内的同一 Runner 程序按用途启动。两个 Windows 服务由[服务控制管理器](https://learn.microsoft.com/zh-cn/windows/win32/services/automatically-starting-services)开机自动启动，只有控制服务连接平台。

| 组件 | 启动与权限 | 职责 |
| --- | --- | --- |
| 控制服务 `AgentFlowRunner` | Windows 独立[虚拟服务账户](https://learn.microsoft.com/en-us/windows/win32/api/winsvc/nf-winsvc-createservicew) `NT SERVICE\AgentFlowRunner` | 独占登记、连接、心跳、领任务和回执。执行明确获准的系统操作 |
| 后台执行服务 `AgentFlowRunnerWorker` | 低权限 [LocalService](https://learn.microsoft.com/en-us/windows/win32/services/localservice-account)，无需用户登录 | 默认执行普通后台脚本及其子进程。只接收本机控制服务的任务，不登记、不探测模型 |
| Runner Desktop | [登录触发器](https://learn.microsoft.com/en-us/windows/win32/taskschd/logontrigger)仅针对指定用户，使用其普通权限 | 在用户会话操作窗口、截图。本地研发模式可复用[已有 Codex 登录](https://github.com/Tencent/LoopForge/blob/v0.4.6/docs/runner-login-refresh.md)和用户工具。只向控制服务返回状态与结果，不另行登记 |

沿用 [Go 1.26.12](https://go.dev/doc/devel/release)（[BSD 类许可](https://go.dev/LICENSE)）和 [x/sys v0.50.0 windows/svc](https://pkg.go.dev/golang.org/x/sys@v0.50.0/windows/svc)（BSD-3-Clause）。控制服务分别与 Worker、Desktop 通过 Microsoft [go-winio v0.6.2](https://pkg.go.dev/github.com/Microsoft/go-winio@v0.6.2)（[MIT](https://raw.githubusercontent.com/microsoft/go-winio/v0.6.2/LICENSE)）的本机命名管道交接任务、取消和结果。

**系统操作默认关闭。** 只有安装时明确启用且任务明确选择「系统操作」，控制服务才可在获准范围内执行，无人登录时也无需逐步弹出 UAC。不增加业务审批。未启用或权限不足时明确失败。Worker 不可用时普通任务等待或报错，不能改由控制服务提权执行，也不依赖桌面。

遵循微软[交互式服务](https://learn.microsoft.com/zh-cn/windows/win32/services/interactive-services)和[服务账户](https://learn.microsoft.com/zh-cn/windows/win32/services/localsystem-account)的边界。服务不操作用户桌面，普通任务不继承管理员权限。每机只指定一名桌面用户，核对用户和会话，控制台与远程桌面不混用，不做多用户并发。无目标桌面时提示「等待桌面」，注销后撤下桌面能力，后台继续。现场模式不探测模型、账号或登录状态，不接 AI 角色任务，不强制安装 Git、Git Bash、Python、Docker、WSL 或 AI 客户端。

断线恢复同一机器身份，先回查原运行、尝试和产物。结果未知不得重派。按任务使用 Windows [Job Objects](https://learn.microsoft.com/en-us/windows/win32/procthread/job-objects)回收进程树，确认子进程退出后才从「正在取消」转为「已取消」，工作区按策略处置。进程回收不提供沙箱隔离。

## 安装与仓库分工

1. Fork 负责通用执行、服务、桌面、能力报告和安装逻辑。用 [NSIS 3.13](https://nsis.sourceforge.io/Download)生成单文件 `TiyLoop-Runner-Setup.exe`。[许可](https://nsis.sourceforge.io/License)主体为 zlib/libpng，压缩模块和另有声明的组件按实际选择核对。
2. 主仓负责用途、业务入口、项目关联及状态说明。R01 使用内部一次性非业务登记材料。R02 才从「我的资源」或「现场机器」生成安装材料并关联，用户无需复制命令或密钥。
3. 安装时由 Windows 请求管理员授权，注册两个服务并立即启动。指定用户已经登录时在其会话立即启动 Desktop。授权拒绝、超时、服务启动失败与连接失败分别报告，登记前不显示在线。普通任务权限不足如实失败。本地模型未就绪时指出缺少的能力，由用户在对应机器登录，平台不收集登录凭据。
4. 后续更新或卸载用 Windows 安装机制，先确认在途任务及子进程已停止。更新后核对原身份和新版本，卸载移除两个服务与桌面自启项，保留托管软件和用户数据。
