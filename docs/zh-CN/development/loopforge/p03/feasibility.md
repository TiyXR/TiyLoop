# P03 A 批 · 可行性验证

[实施顺序](README.md) · [验收标准](acceptance.md) · [English](../../../../en/development/loopforge/p03/feasibility.md)

2026-12-25，主仓 `e325615`，Fork `b9d34b99`，麒麟开发栈沿用 P02 `0.1.0.5`。**P03-01 通过，进入 B 批。** 本轮验证哪些原生能力可用，哪些约束必须调整。五角色尚未在同一工作台 Run 中交付业务结果。此处的预期失败证明存在缺口，不能算作最终候选的拒绝验收。

## T01 · 选型

设计 Agent 在 12 月 25 日联网查询腾讯发布、社区 Windows 适配、Codex 权限与结构化结果，再查固定版本的源文件和许可。探测后维持 `implement`，仅补业务差异和调用衔接。无新增依赖，无安全例外。以下成本包含在文末工作量中。

| 能力 | 已核实的选择和限制 |
| --- | --- |
| 工作台和执行器 | [腾讯 v0.4.6](https://github.com/Tencent/LoopForge/releases/tag/v0.4.6) 的[许可](https://github.com/Tencent/LoopForge/blob/v0.4.6/LICENSE)为 MIT，保留第三方声明。官方发行未提供本轮所需的 Windows 协作链。[社区 #875](https://github.com/Tencent/LoopForge/pull/875)、[#881](https://github.com/Tencent/LoopForge/pull/881)、[#882](https://github.com/Tencent/LoopForge/pull/882) 和[适配提交](https://github.com/Jian-debug/LoopForge/commit/ccdcfcc1081c57666f465ba3115ebf7bfa7010fb)有可复用的部分。沿用 P02 已选择性移植的代码，保留机器目录、租约、流程、审批、Gate、进程回收和原有数据库 |
| 调用和工作区 | [Codex 0.179.0](https://github.com/openai/codex/releases/tag/rust-v0.179.0)（[Apache-2.0](https://github.com/openai/codex/blob/rust-v0.179.0/LICENSE)）的 [MXC](https://github.com/openai/codex/blob/rust-v0.179.0/codex-rs/mxc-sandbox/README.md) 在本机可用。复用[非交互输出](https://developers.openai.com/codex/noninteractive/)、[搜索和配置](https://developers.openai.com/codex/config-basic/)及本机 [Git 2.55.0.windows.2](https://github.com/git-for-windows/git/releases/tag/v2.55.0.windows.2)（[GPL-2.0 及文件例外](https://github.com/git-for-windows/git/blob/v2.55.0.windows.2/COPYING)）。执行机按单写者串行，登录额度和搜索由该机提供 |
| 产物和规则 | 复用[项目角色](https://github.com/Tencent/LoopForge/blob/v0.4.6/docs/api/registry.md)、[声明产物与条件路由](https://github.com/Tencent/LoopForge/blob/v0.4.6/docs/sop-conditional-routing.md)和 Go 现有 JSON 类型。[jsonschema v6.0.3](https://pkg.go.dev/github.com/santhosh-tekuri/jsonschema/v6@v6.0.3)（Apache-2.0）可验证结构，但不能核实实际搜索、当前修订或审批主体。本次没有需增加库和离线维护成本的结构缺口 |

## T02–T04 · 实测与边界

- **运行。** 原有 19 项和 3 项补充测试通过。两个角色分别通过单节点预检，组合被拒。仓储夹具中首节点成功、任务租约已释放，Run 租约仍有效。按整条 Run 去重仍拒绝第二节点。对照夹具直接入队后能领取一次。排队后更新角色，旧任务仍能领取，已在启动前取消。现有实现禁用搜索、项目规则及附加产物。
- **真实 CLI。** 用两份临时 HOME 依次执行需求和设计探测，线程不同，角色指令和结构化字段符合预期。每轮恰有一次 `submit_gate_result`，与 `--output-schema` 指定的结论字段一致。设计记录 3 个完成的网页工具事件，分别为 `search`、`other`、`open_page`，核对了 [Python CSV 文档](https://docs.python.org/3/library/csv.html)。共计 95,448 个输入输出 token，含缓存输入。两轮实际均为 `gpt-6.3-astra/high`，归属为 `codex/turn_context`，服务端未核实。登录前后一致，临时目录清空。这是独立探测，未通过工作台派发。
- **原位 Git。** 本地样例分支仅增加两个合成文件，宿主精确提交 `61ca524`。五种权限配置共 35 项，7 次获准，28 次明确拒绝且目标摘要未变。只有开发能写业务子目录。评审和测试期间候选一致，Python 3.14.5 读入两行并只写独立测试目录。Git 元数据拒写使用合成标记。清理五套临时目录后已恢复原分支。样例不合入开发线。没有探测硬链接或网络连通性。
- **本地流程。** 41 个 Go 顶层用例和 15 个工作台 jsdom 用例通过。无设计仍可发布，只有网址、旧修订或新增依赖仍可使开发就绪。指定审批人能拒绝普通未指定用户，但负责人选项允许自批，管理员可直接批准。条件脚本缺路由时人工跳过被拒，注入旧路由后可通过。后者只证明注入状态的行为。本机审批使用模拟身份，新增对照用例关闭了调度与 Worker。

麒麟另用真实工作台、API 与脚本运行四条无模型流程。按工作流 ID 前缀 `p03-a-` 查验。共 19 次脚本启动与结束，0 个模型事件，Runner 任务总数两次采样均为 10。汇总计数无法证明某一尝试未领取或未启动。没有改动真实审批或启用安全例外。

| 后缀 | 实际观察 |
| --- | --- |
| `implement-failed` | 设计选中编码。必要脚本退出 19，工作台人工跳过返回 200，审批后节点和 Run 均为成功。节点错误和 `process.finished` 仍保留失败 |
| `configure` | 跳过开发，停在审批。从 API 退回设计，设计、配置和检查按第二次尝试重跑，再由工作台批准，最终步骤仅执行一次 |
| `reuse` | 只执行设计、复用、检查和最终脚本。工作台批准前未执行最终步骤 |
| `default` | 设计文件只有 `{}` 和换行。错误的默认边仍启动了开发标记脚本。未启动开发模型 |

## A 批出口

1. **T05** 使用五个项目私有角色、共同规则与短交接。向 Windows 直接传入当前规则。每次尝试用独立目录和线程，Gate 管流程决定，每项业务事实只有一份声明产物。移除生产库存路径、固定答案与只允许单次读取的判断，保留 P02 行为回归。
2. **T06–T07** 禁止默认进入开发。用当前修订和真实证据在派发、领取时复核。去重粒度改为 Run、节点、业务尝试。必需检查核对退出记录。独立审核与管理员操作按问题、阶段、范围和候选逐项核验。复用现有登录和权限。
3. **T08** 绑定机主核准的原位目录。模型无 Git 元数据写权限，宿主负责精确提交。移除单节点界面提示及不再适用的断言，复测旧 Runner 和清理路径。不得把现有检出交给克隆、重置或任务目录清理函数。失败停派，核对原尝试，保留 P02 配套制品供回退。

A 批按等效工程人时估算投入 15，T01–T04 分别为 2、5、3、5。此数衡量工作量，未按并行 Agent 的墙钟时间计费。初估总量 82–140，现估 105–153，剩余 90–138。其中 T05 为 14–22，T06 为 17–26，T07 为 10–14，T08 为 25–38，C 批为 24–38。增量主要来自按节点拆分冻结信息、领取时复核、人工跳过及审批失效。保持全部 24 项，无工时硬上限。

## B 批工时更新

T05 估算投入 18 等效人时。模板 7、执行与交接 11，已含模板纠正和检索证据修复复测。累计 33，预计剩余 76–116，合计 109–149。T06 估算投入 22。设计与路由 8、版本绑定 3、队列与租约 8、独立评审后修复复测 3。累计 55，预计剩余 59–90，合计 114–145。额外复核集中在两个进程的退出记录、调度器接管、首次启动前的失效窗口和审批之后的真实状态。仍保留全部 24 项。

T07 估算投入 11 等效人时，其中接口与证据设计 3、账号和流程实测 5、修复复测与复审 3。累计 66，剩余 49–76，合计 115–142。沿用了平台身份和审批接口。补充工作主要是核对认证操作者、处理管理员代审、账号限流与候选变更。

脱敏证据留在本地 `artifacts/verification/p03/`。按 `T01-design.md`、`T01-exit.md`、`T02-runtime/REPORT.md`、`T02-probe/verified.json`、`T03-workspace/summary.md`、`T03-workspace/restored.json`、`T04/REPORT.md`、`T04-site/platform-counts.json` 和 `T04-site/reconciled.json` 复核。真实五角色、Windows 端到端拒绝、逐问题审批和候选失效仍需在同版候选单独验证。
