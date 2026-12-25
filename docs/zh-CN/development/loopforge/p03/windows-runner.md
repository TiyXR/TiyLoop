# Windows Runner 通用化与现场验证

[P03 计划](README.md) · [角色协作](roles.md) · [设计检查](design-gate.md) · [验收](acceptance.md) · [English](../../../../en/development/loopforge/p03/windows-runner.md)

**目标**　在 Windows A 上复用一次本地账号绑定，让五个不同角色在同一 LOOP 的不同节点执行，按职责读写、提交和核验。P02 的库存任务继续作为只读回归用例。下表左侧为固定版本的实际限制，右侧为待验证方案。

## 沿用一个执行器

| Fork `b9d34b99` 的现状 | P03 变更及验证 |
| --- | --- |
| [流程选择](https://github.com/TiyXR/LoopForge/blob/b9d34b996396cbbb52f75405a8649d97436c4d59/internal/engine/windows_codex.go#L10-L49)限制单个 Agent，无边、无仓库、无退回或重试 | 复用工作流与节点状态。手动启动已指定机器的项目流程，允许核准的节点关系、仓库和受控退回。共享工作区各节点绑定同一机器。拒绝旧版本 Runner 领取超出能力的任务 |
| [角色与领取检查](https://github.com/TiyXR/LoopForge/blob/b9d34b996396cbbb52f75405a8649d97436c4d59/internal/domain/windows_codex.go#L104-L179)固定材料、角色文本和 Gate，拒绝规则及额外产物 | 从已确认的任务、角色、材料清单和产物契约取得参数。去掉生产逻辑对库存路径、示例指令、固定答案格式的依赖。保留角色版本、材料摘要、模型、身份与提交核对 |
| [运行配置](https://github.com/TiyXR/LoopForge/blob/b9d34b996396cbbb52f75405a8649d97436c4d59/internal/runtime/windows_codex.go#L32-L51)使用只读 MXC，关闭项目文档与搜索 | 按节点选用官方权限配置，核对生效的项目指令与角色 Rules。允许每个角色按需使用官方实时搜索，设计节点必须实际搜索。验证真实工具事件和引用，禁止把普通 Shell 联网当成搜索前提 |
| [事件解析](https://github.com/TiyXR/LoopForge/blob/b9d34b996396cbbb52f75405a8649d97436c4d59/internal/runtime/windows_codex_events.go)和[单轮核验](https://github.com/TiyXR/LoopForge/blob/b9d34b996396cbbb52f75405a8649d97436c4d59/internal/runtime/windows_codex_rollout.go)服务于 P02 单次任务 | 将核验单位落到节点的本次尝试。用固定 CLI 实测搜索、结构化结果、工作区修改、命令退出与取消的事件形态。扩展必要类型并拒绝归属不明的证据。移除被替代的旧入口、配置、解析分支及无效测试 |

只在现有 Fork 的工作流、任务契约和运行时补缺口。沿用机主绑定、登录租约、模型目录、进程树回收、清理和[分层归属核验](../p02/codex-login.md)。不得为五个角色复制五套 Runner，也不另建登录、权限或进程管理服务。

## 节点生命周期

1. **预检。** 工作台选择项目、仓库、任务分支和基线，显式绑定 Windows A。核对机主、账号和工作区别名、CLI、模型目录、`gpt-6.3-astra/high` 与所需能力。默认 30 秒心跳，探测后跨下一心跳复核。离线、目录撤销或身份变化时先停止派发并查原任务。
2. **冻结。** 沿用 P02 对执行选择的核对，扩展到每个节点。关联需求修订、流程快照、角色和规则版本、服务、材料与设计产物摘要、权限配置、基线或候选 SHA。把 Run、节点、尝试、Runner 任务与线程逐一关联。开发任务还须通过[派发前检查](design-gate.md)。领取时重新核对，过期任务不能启动 CLI。
3. **执行。** 由现有 Runner 调用官方 `codex exec`，每次尝试新建独立会话和临时 HOME。保留任务所需的本机登录租约，禁止跨机传递个人凭据。不同角色间不使用 `resume`，不继承开发对话。按[配置说明](https://developers.openai.com/codex/config-basic/)验证 `web_search="live"` 的实际生效结果。搜索仅使用公开问题，时间和次数不限。
4. **回传。** 先验证现有 `submit_gate_result` 与声明产物。对需要稳定字段的输出试验[官方非交互模式](https://developers.openai.com/codex/noninteractive/)的 `--json`、`--output-schema` 与现有 Gate 的兼容性。每项业务结论只认一份产物，避免两个结果互相覆盖。只读角色可经受控输出通道交付，不因此获得源码写权限。
5. **核验及回收。** 在清理前核对本线程和实际轮次、模型、档位、用量、改道及终态。需要读取本次执行记录时不得开启会阻止落盘的 `--ephemeral`。服务端分组非空时逐组一致，仅在显式空值且 CLI 证据完整时标明「CLI 已核对，服务端未核实」。缺失、错误、超时或冲突均停止交付。成功、失败、取消后回收本任务进程树、临时 HOME 和刷新入口，验证原登录仍可用。

## Git 与读写边界

- 复用获准的 TiyLoop 检出。示例使用本地 `codex/` 任务短分支和专用验证目录，仅增加必要的虚构源码、数据和测试。记录执行前分支、HEAD 和已有差异。一次仅有一位写入者。平台程序继续运行固定制品，候选源码不覆盖在线安装。
- 需求、设计、独立评审及测试默认只读业务源码。开发角色仅能修改当前服务和已批准的测试、接口文件。测试工具可写获准的临时目录。用合成标记验证目标内写入成功、目标外写入被拒、文件摘要不变。测试失败即停，不降级为无限制执行。
- 优先使用现有 Git 和官方沙箱分别完成工作区操作和权限限制。T03 要验证提交操作所需的 Git 元数据写入能否由现有受控步骤完成，避免扩大模型写权限。提交前核对工作区、实际差异和路径，仅暂存本任务文件。评审和测试读取相同、未夹带额外修改的候选。
- 如现有仓库接入强制另建检出或复制工程，先评估原位方式。确需额外目录或大批复制时按[磁盘和工作区约定](../../../agents/git-workspaces.md)说明源、目标、占用和保留方式，经用户同意后再做。示例分支与产品实现分离，不合并示例，不自动推送。

## 部署、观察与恢复

1. 沿用[本地部署流程](../deployment.md)。冻结主仓 gitlink、Fork SHA、平台镜像与离线包、Windows Runner 和 Gate 的摘要、CLI 版本、规则和角色快照。产品构建按既有交付路径进行，执行现场无需 GitHub。回归材料、凭据和运行证据留在本机。
2. 在唯一麒麟开发栈核对平台就绪、镜像与数据库兼容性。Windows A 在机主会话中经 `127.0.0.1:18090` 连接平台。先验证无模型节点、工作区和拒绝路径，再开展最小探测和完整五角色流程。无有效路由时不得改由 Linux 代跑。
3. 先订阅现有事件再对账，按任务及尝试过滤，终态以平台记录和真实命令结果为准。复用[等待规则](../../../agents/service-scope.md)，断线后查原标识。超时且结果不明时不重派。
4. 异常时停派、核实在途任务、回收测试资源并保存脱敏记录。需要回退时先核实数据库兼容性，按既有流程恢复匹配的已验平台、Runner 与 Gate。保留原绑定与登录，复查 P01 无模型流程和 P02 只读样例。记录实际恢复范围。

## T08 接入步骤与限制

1. **机主准备。** 在私有项目登记仓库并保存它的 ID，选定项目原生沙箱、Windows 机器和本机模型。五角色要求 `0.13.11` 和 `windows_codex_loop_v2`。旧机器只作单节点只读兼容。P02 角色升级时在工作台补填 `windowsMaterialPath`，任务书包含同一路径。把本次文件置于 Runner 工作区根的 `materials/` 内，保存并重新预检材料摘要。生产配置没有默认库存文件。
2. **原位工作区。** 机主在工作区根放置不入库的 `windows-checkout.json`。字段为 `projectId`、`repository`、`root`、`taskBranch`、`baselineSha`、`service`、`allowedFiles`、`pythonBinary`、`testEntry`、`configuration`。仓库根与解释器为本机绝对路径。服务、已跟踪的现有可写文件及只读测试入口均相对仓库根。任务分支以 `codex/` 开头，工作区和子模块须干净。各节点前后另核对本机配置、测试入口和解释器摘要，平台只显示命令别名。当前 CLI 会把带方括号的文件名当作模式，使用普通文件名。
3. **生成配置。** 将仅含 `projectId`、`runnerId`、`sandboxProfileId`、`prefix`、`workflowId`、`name`、`brief` 的本地 JSON 交给[模板组装器](../../../../../contracts/loopforge/roles/assemble.py)的标准输入。为每组新角色指定唯一前缀。简报只含 `requirementId`、`revision`、`repository`、`taskBranch`、`baselineSha`、`service`、`goal`、`acceptanceIds`、`allowedFiles`、`dependencies`、`removeDependencies` 和可选的 `configuration`。范围及依赖空集写成空数组。使用 [Python JSON 标准库](https://docs.python.org/3.14/library/json.html)组装，自动绑定规则原文、版本和摘要。工具仅向标准输出写入 UTF-8 JSON，不连接平台。
4. **保存与启动。** 用[原生 API](https://github.com/Tencent/LoopForge/blob/v0.4.6/docs/api/registry.md)将输出的 `rules`、`agents` 成员逐条及 `workflow` 对象依次提交到 `PUT /api/rules`、`PUT /api/agents`、`PUT /api/workflows`。回读核对后在[原生流程](https://github.com/Tencent/LoopForge/blob/v0.4.6/docs/api/orchestration.md)发布。在工作台运行页核对机主、五角色及版本、服务、任务分支和基线。确认只使用此次预检。流程按需求、设计、可选开发、评审、测试串行执行。评审退回时不会自动启动测试。
5. **实际测试。** 宿主在独立 MXC 权限下执行 `python -I -S -B`，其后三个参数依次为机主指定的测试入口、单个配置原文（可为空串）、临时输出目录。标准输出为 UTF-8 JSON，`cases` 数组逐项给出 `acceptanceId`、`expected`、`actual`、`status` 四个字符串。报告必须匹配原始输出、命令标识、进程退出值、候选和配置。测试进程、模型和 Gate 的结论分别核对。
6. **退回与回收。** 在失败运行详情选择节点并填写反例。明确的 `rework` 将开发退回设计，评审或测试退回开发，跳过编码时退设计。只有无候选时才允许原地退设计。普通执行失败可重做本节点。只重开目标和后继，新尝试使用新会话。已写业务文件留给机主核对，绝不自动还原。失败任务沿用平台空闲期限（默认一小时）。清理已开始、进程退出缺证、节点间中断而无明确失败节点、已有提交须重选设计时，先核实现状再重新预检。

## T08 本地集成记录

2026-12-26，Fork [`29fd7f63`](https://github.com/TiyXR/LoopForge/commit/29fd7f6378095ebbf074b61bd8ebdc2d5ce082dd)。本机检查使用合成材料。真实五角色派发、现场回归和最终验收另记。

- **流程。** 6 项模板测试通过。用实际组装结果经 HTTP 和 SQLite 保存、发布和执行，Runner 为模拟。编码、配置和直接复用通过，缺检索记录、旧候选和非零测试分别阻塞。另有 5 种退回路径通过。错误角色契约的 117 个变体在保存及预检均被拒绝。
- **修复。** 复核后修复旧绑定覆盖、重做误收旧候选、后台提前清理、退出记录缺失、收尾取消、[计划事件](https://github.com/openai/codex/blob/rust-v0.179.0/codex-rs/exec/src/event_processor_with_jsonl_output.rs#L433-L453)兼容及界面保存与刷新问题。首次调整取消监听漏记事件，已修复并重验进程树退出。Windows 复用控制推送与租约续期，提交前核对任务，移除每秒附加查询。
- **回归。** 88 项 Windows 定向测试通过，机主发现单独通过。通用领域 189 项、存储层 464 项、Go 工作台 160 项、Node 定向 36 项通过。54 项专项存储测试因缺少隔离 MySQL 等条件跳过。早期工作台扩展回归 156/157，画布位置用例在改动前版本 `49a03529` 同样失败。Windows 和 Linux 构建、Gate、静态检查通过。首次构建嵌入主仓修订，已弃用，改为指定子模块 Git 元数据，5 个二进制均核实干净的 Fork 提交。
- **记录。** 本机 `artifacts/verification/p03/` 下的 `T08-api/`、`T08-runtime/`、`T08-build/29fd7f6378/`。本地集成及修复约 39 等效人时，累计 105，现场交付、真实验证与最终复核尚估 32–50，合计 137–155。较 A 批预测增加在真实 Git 范围、进程证据、受控返工和工作台迁移。

## T08 现场交付

2026-12-26，主仓 `fbb631d` 的 gitlink 指向 `29fd7f63`。[手动构建](https://github.com/TiyXR/LoopForge/actions/runs/51825514916) 使用标准 Linux Runner，耗时 305 秒。GHCR 候选摘要为 `sha256:e844b9e7744d39237c1c479e16984865df5d6a6601acaf2f1b6fc43bed9c61b3`。本地制作 `0.1.0.6`，在麒麟唯一的 `$HOME/tiyloop/dev` 原位更新应用。沿用 Rootless Docker，核对 16 个文件，MySQL 容器未换，应用就绪。Windows A 运行同一 Fork 修订的 Runner 和 Gate。

`p03-a-configure` 在现场完成无模型脚本、条件路由、人工批准及收尾。重新下载并核对 5 份产物的大小和 SHA-256，设计决定为 `configure`。本机 `artifacts/verification/p03/T08-build/29fd7f6378/` 保存构建、包与激活记录，`T08-site/confirmed-downloads.json` 保存下载核对。现场交付另计 4 等效人时，累计 109。
