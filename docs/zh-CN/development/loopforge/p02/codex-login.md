# Codex 本机登录复用与真实调用

[P02 计划](README.md) · [Windows 移植](windows-runner.md) · [验收](acceptance.md) · [English](../../../../en/development/loopforge/p02/codex-login.md)

**首选路径**为同一 Windows 用户在同一台机器上复用已有的 Codex CLI ChatGPT 登录。平台登录识别操作者，个人机器绑定识别 Runner，Codex 登录决定模型调用身份。三者分别核验。在另一台机器重新登录同一账号，无法证明复用了现有登录。

## 先核对现状

- **CLI。** 调研时 Windows CLI 为 `0.179.0`，P01 Linux 镜像打包的是 `0.162.1`。T05 重新确认 Windows 实际执行文件、版本、用户及有效 `CODEX_HOME`。执行 `codex login status` 仅核对认证方式。不得读取或打印凭据内容来做验收。
- **认证来源。** [OpenAI 认证说明](https://developers.openai.com/codex/auth/)区分文件、系统凭据库、自动选择与临时存储。[上游登录入口](https://github.com/Tencent/LoopForge/blob/v0.4.6/internal/runtime/conversation_runner_login.go#L105-L172)从 `CODEX_HOME/auth.json` 或默认位置准备任务登录。文件存在不能证明当前使用它。用同用户的实际 CLI 状态和账号查询交叉确认。
- **两条调用路径。** [模型发现](https://github.com/Tencent/LoopForge/blob/v0.4.6/internal/runtime/conversation_login_models.go#L134-L180)通过本机 `codex app-server` 查询账号与模型。单节点 LOOP 优先沿用[内置执行器](https://github.com/Tencent/LoopForge/blob/v0.4.6/internal/repo/catalog.go#L397-L402)的 `codex exec --json` 及[官方事件流](https://developers.openai.com/codex/noninteractive/)。无需新增常驻 App Server 网关、调度协议或 OAuth 服务。

## 从绑定到回查

1. 操作者在工作台绑定自己的 Windows 机器，在 Codex 行选择「账号登录」。核对该机器所有者与任务执行身份。上游[按用户选择认证来源](https://github.com/Tencent/LoopForge/blob/v0.4.6/internal/domain/runner.go#L514-L532)，共享机器和他人发起场景不纳入首轮。禁用自动分配，不使用[可回退到 Key 的定时任务](https://github.com/Tencent/LoopForge/blob/v0.4.6/internal/httpapi/schedule_runner_login_test.go#L197-L223)。
2. 复用上游本地标准输入输出会话，依次执行 `initialize`、`initialized`、`config/read`、`modelProvider/list`、`account/read`（`refreshToken=false`）、分页 `model/list`，最后再读一次账号。对照预期账号和工作区，只在本机形成脱敏别名。上游发现逻辑检查账号非空，模型列表本身没有身份证明能力。身份无法核对时停止。不要将完整账号响应或邮箱传入任务。
3. 显式选择可用模型 ID 及该模型支持的推理设置。核对机器认证模式 `authMode=local` 和[实际领取任务](https://github.com/Tencent/LoopForge/blob/v0.4.6/internal/engine/runner_dispatch.go#L215-L237)的 `credentialSource=local`，避免将个人 Key 模式 `personal` 误判为账号登录。冻结任务修订、机器 ID、账号与工作区别名、认证来源、模型、CLI 版本和材料范围。领取后复核，遇到账号变化、列表缺项或能力失效，终止该次尝试并显示原因。不得使用默认模型兜底。检查个人配置、环境变量与提供方覆盖项是否可能改变来源，只记录命中类别。
4. 经确认后，从工作台发起[虚构任务](acceptance.md)。Runner 用独立任务目录和官方只读沙箱运行。保留必要的 CLI 事件、退出码、用量与结果。机器页的「测试」也可能发出真实模型请求，须计入本次调用范围，不能替代正式 Run。
5. 按 Run ID 串联节点、Runner 任务、机器、身份、官方线程及结果。清理前按下述两层核验本轮归属，结束后再查原客户端登录状态与别名。界面选择、请求参数、模型自述或非零用量单独均不足。

## 第 11 项的分层核验

用户批准从第四轮之后的新候选开始采用以下标准。保留全部 18 项，原失败记录不变。

1. **每轮都核对 CLI。** 只读本次任务独立 HOME 中与 `thread.started` 对应的唯一 [官方执行记录](https://github.com/openai/codex/blob/rust-v0.179.0/codex-rs/thread-store/src/local/live_writer.rs#L546-L560)。核实单线程、单轮、正常完成且没有改道。比对 [`turn_context`](https://github.com/openai/codex/blob/rust-v0.179.0/codex-rs/core/src/session/turn_context.rs#L1029-L1061) 的模型及显式档位与冻结选择。按响应核对[用量记录](https://github.com/openai/codex/blob/rust-v0.179.0/codex-rs/core/src/state/session.rs#L262-L303)的线程、轮次、模型、响应标识和累计用量，最终五项计数须与 [CLI 终态](https://github.com/openai/codex/blob/rust-v0.179.0/codex-rs/exec/src/event_processor_with_jsonl_output.rs#L691-L710)一致。原始会话和响应内容不上传。
2. **同线程查询服务端一次。** 核对查询前后的本机身份。`account/usage/read` 返回分组时须匹配线程且分组非空，逐组核对模型与档位。仅在 `threadUsage` 明确为 `null` 且第一层完整时，允许交付并在工作台注明「CLI 已核对，服务端未核实」。此时只证明 CLI 本轮生效配置，无法证明服务端实际采用的模型、档位或费用。
3. **冲突或缺证时停止。** 改道、身份变化、模型或档位错配均拒绝交付。记录缺失、计数冲突、RPC 超时、错误、字段缺失及格式异常均不能降级处理。正常读取、Gate、最终文本、材料未变和原登录留存仍须独立验收。

## T05 阶段结果

2026-12-25，Fork `26370068ac` 在同一 Windows 用户下复用了 CLI 0.179.0 的文件式 ChatGPT 登录。首版 `822d15ff` 误拒官方配置中的 `model_provider: null`。按[官方配置协议](https://github.com/openai/codex/blob/rust-v0.179.0/codex-rs/app-server-protocol/schema/typescript/v2/Config.ts)区分默认值、缺失和空字符串，再用 [modelProvider/list](https://github.com/openai/codex/blob/rust-v0.179.0/codex-rs/app-server/README.md#model-provider-configuration) 核实生效的提供方和地址。测试未修改个人配置。

- 麒麟平台的机主接口、Runner 与独立 CLI 核对了账号和工作区别名、9 个可见模型和目标型号的 6 个推理档位。探测后仅开放目录能力。超时离线后目录和身份失效，同一机器重连需重新探测。
- 受控续期和身份切换测试通过。Windows 普通用户因错误 1314 跳过的 4 个文件符号链接场景在麒麟复验通过。未观察到真实续期，未调用模型。T08 继续单列真实续期观察结果。

## T06 工作台预检

- 机主通过工作台主动探测。Windows Runner `0.13.10` 与 Codex CLI `0.179.0` 报告的 9 个模型、目标模型的 6 档推理设置以及账号和工作区别名，与独立 CLI 检查一致。选择 `gpt-6.3-astra` 和 `high`。工作台与接口返回相同的单次选择，绑定机主、执行机、角色与 LOOP 版本、说明摘要、材料路径和文件摘要。
- 预检会阻止缺失摘要和额外输入。材料摘要改动后即使改回原值也要重新预检，确认框默认不勾选。测试在确认前取消，未创建 Run。先确认真实调用范围，再重新连接、探测和预检。
- T07 核对领取字段、读取事件、两层归属来源和工作台终态。仅保留必要的脱敏字段。

## T07 实测与复验

- 冻结版 `868662c0` 的预检、Run 和领取任务的 19 个字段一致。指定 Windows 机手动运行一次，沙箱检查退出 0。真实 CLI 创建线程后退出 1。无文件读取事件、Gate、答案或 `usage.final`。同线程只读查询未返回用量分组，不能推断实际模型或是否消耗额度。
- 失败后临时 HOME 与续期监听已消失。模型目录失效时清理任务仍在排队，经机主重新探测后，同一台机器完成清理，原登录和材料摘要未变。应检查清理任务和实际目录是否消失，不能只看平台的清理时间。首轮未触发自动重试。
- 离线回放证明多种失败共用一条提示，无法从该记录确定上游原因。新的诊断仅记录第一个拒绝类别和阶段，不保留自由文本。用户随后批准 P02 开发和同范围复测，无需逐次申请。每次仍冻结同源候选、更新虚构批次、核对机主选择后手动启动一次。第三轮后用户取消 P02 工时硬上限，保留工时报告和全部验收项。
- 第二轮 `0.1.0.2`（`f252bc97`）在命令开始前拒绝了一个未支持的事件项。无读取或用量分组。现场分类未保留具体类型。空登录回环复现官方 CLI 的 [Code Mode 包装](https://github.com/openai/codex/blob/rust-v0.179.0/codex-rs/exec/src/event_processor_with_jsonl_output.rs#L387-L476)和 [MXC 临时目录警告](https://github.com/openai/codex/issues/59856)，无法由此断言两次现场失败的具体原因。
- 第三轮 `0.1.0.3`（`d7aa4a5f`）使用同版 Windows Runner、内置 Gate 和麒麟平台。19 项一致，只派发一次。沙箱检查退出 0，命令开始后材料核验失败（`material_read`），CLI 退出 1。无成功读取事件、Gate 或答案。无法从分类确定具体不符项。同线程用量仍缺失，不推断实际模型或计费。原登录和源材料未变，临时 HOME 和监听消失，机主重新探测后同机清理成功。

### 第四轮同线程证据

- 同源候选 `0.1.0.4` 在首次预检发现角色版本未递增，未派发。按[工作台保存方式](https://github.com/TiyXR/LoopForge/blob/24769fd60957f98979926747d71ec13a5e46ef37/web/app/agents.js#L694)补正为第 2 版。仅更新读取说明及虚构批次，指定 [Get-Content](https://learn.microsoft.com/en-us/powershell/module/microsoft.powershell.management/get-content) 原生命令，不更改 [PowerShell 语言限制](https://learn.microsoft.com/en-us/powershell/module/microsoft.powershell.core/about/about_language_modes)。重新预检 19 项后手动执行一次。两个进程均退出 0，读取内容与输入摘要一致，CLI 的 Gate 事件与最终答复成对，实际单行摘要与独立预期一致。缺少落盘 Gate 文件复核和平台最终文本。
- 有同线程 token 用量，但执行端单次 `account/usage/read` 及原 CLI 约 41 秒后的独立核对均为 `threadUsage=null`。当前认证不在[客户端的线程用量支持范围](https://github.com/openai/codex/blob/rust-v0.179.0/codex-rs/protocol/src/account.rs#L70-L84)。[App Server](https://github.com/openai/codex/blob/rust-v0.179.0/codex-rs/app-server/src/request_processors/account_processor.rs#L1353-L1435) 会将多种状态转为空值。不能倒推具体 HTTP 响应、费用或实际模型。平台终态为失败。
- [个人任务分析](https://github.com/openai/codex/blob/rust-v0.179.0/codex-rs/tui/src/analytics/tasks.rs#L40-L109)与[按线程查询](https://github.com/openai/codex/blob/rust-v0.179.0/codex-rs/app-server-protocol/src/protocol/common.rs)走不同接口。前者从本地会话列表发现任务。未扫描个人会话、转发凭据或直连内部服务。无可验证的同线程来源时继续阻塞，避免按原条件重复调用模型。

## 第四轮的单线程补查

2026-12-25，在独立临时目录构建 [Codex 0.179.0 的 Rust 客户端](https://github.com/openai/codex/blob/rust-v0.179.0/codex-rs/backend-client/Cargo.toml)。用[官方登录组件](https://github.com/openai/codex/blob/rust-v0.179.0/codex-rs/login/src/auth/manager.rs)限定本机原 ChatGPT 身份。约在第四轮结束 32 分钟后，调用一次 [`get_task_usage`](https://github.com/openai/codex/blob/rust-v0.179.0/codex-rs/backend-client/src/client/task_usage.rs#L12-L137)，仅传该根线程，后代列表为空。未枚举其他会话，未启动模型。查询前后账号、工作区别名和原登录文件元数据一致。

返回唯一匹配行，状态为 `unavailable`，来源为 `unknown`，分组为空，无数据时间。只能确认同线程查询已返回，无法从中验证实际模型、推理档位或费用。第四轮历史 Run 仍为失败，该候选的 10、11、16 保留 `BLOCKED`。未将此组件接入 Runner。专用源码、工具链、缓存与程序均已清理，脱敏结果仅存本机。

## 第五轮实测

候选 `0.1.0.5` 配合 Codex CLI `0.179.0`。在新任务的临时 HOME 内，Runner 核对了本次执行独有的线程、单轮完成记录、明确的模型与推理档位以及逐响应累计用量。CLI 观测到的选择与工作台冻结值一致。读取、材料摘要、Gate 和最终文本都通过核验。

同线程服务端用量为明确空值。工作台展示「CLI 已核对，服务端未核实」。本轮验证了分层交付路径，未证实服务端执行模型、推理深度或费用。服务端非空分组匹配、错配、缺失及调用异常通过受控用例验证。升级 CLI 后需重新核实记录格式及受影响的验收项。

## 登录兼容与异常

| 情形 | 现场处理 |
| --- | --- |
| 文件式登录可用 | 优先复用 [LoopForge 任务凭据和续期](https://github.com/Tencent/LoopForge/blob/v0.4.6/docs/runner-login-refresh.md)。验证独立 CLI HOME、临时授权、宿主续期和退出清理。原始刷新凭据留在执行机原来源，禁止整目录拷贝及任务文件整体回写 |
| 只有系统凭据库或临时状态 | 先验证官方 CLI 在同用户下能否沿用现有登录且维持任务隔离。若上游私有 HOME 路径无法兼容，记录具体缺口并停止。不得导出钥匙串、切换个人存储方式或静默要求重新登录 |
| 未登录、过期、换号、CLI 不可用 | 使用独立的空测试配置或受控测试身份，验证明确失败。不得对个人账号执行 `logout`、删除或篡改登录文件，禁止回退到 API Key、其他身份或另一台机器 |
| 桌面端与 Runner 并存 | 上游的刷新锁不能约束独立 CLI。先串行执行。用上游测试及受控凭据模拟并发、冲突、取消与响应丢失，核对无旧状态覆盖、无错误续接。真实调用前后复核原登录。没有自然续期时，记录真实续期未观察到，不把模拟结果写成真实续期成功 |

## 范围与后续路线

个人凭据、会话缓存、完整原始事件和绑定码不得进入平台业务字段、Git、构建包或模型输入。只允许确认过的任务说明和虚构材料进入模型。工作台记录最少的运行关联数据，现场证据本地脱敏。功能不足时先查官方配置与上游修复，按[安全例外规则](../../../agents/service-scope.md)处理严重缺口。

Linux 另行授权、WSL 和远程 App Server 均保留为评估选项。`0.179.0` 的[远程执行参数限制](https://github.com/openai/codex/blob/rust-v0.179.0/codex-rs/exec/src/remote.rs#L9-L58)涉及工作目录、沙箱和配置覆盖，不能直接沿用本地执行参数。本阶段只验证本地研发。OpenAI 的 [App Server 认证说明](https://developers.openai.com/codex/app-server/)对商业或托管服务有明确限制。产品交付前另核对 [Sign in with ChatGPT 的适用范围](https://developers.openai.com/siwc/quickstart/)及可用的正式接入方式。
