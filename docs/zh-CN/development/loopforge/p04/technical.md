# P04 技术方案与部署边界

[计划](README.md) · [注意力保护](focus.md) · [偏离纠正](correction.md) · [工作台](workbench.md) · [对照实验](experiments.md) · [24 项验收](acceptance.md) · [English](../../../../en/development/loopforge/p04/technical.md)

**设计边界。** 延续 [P03 Windows Runner](../p03/windows-runner.md)。主仓维护角色契约、实验和判定，Fork 在现有工作流、Runner 和工作台里补足已证实的缺口。运行时不部署第二套调度、存储、检索或评测服务。

## 先核对现有路径

| P03 固定实现 | 已有能力 | P04 要验证的差距 |
| --- | --- | --- |
| [角色组装](../../../../../contracts/loopforge/roles/assemble.py)与[规则绑定](../../../../../contracts/loopforge/roles/registry.json) | 发布简报、五个角色及共同规则，默认每节点尝试一次 | 如何表达非目标、替代关系、停止条件和证据引用，同时保留旧模板的明确版本 |
| [角色输入](https://github.com/TiyXR/LoopForge/blob/29fd7f6378095ebbf074b61bd8ebdc2d5ce082dd/internal/domain/windows_delivery.go) | 按当前尝试选择需求、设计、候选和反馈。测试输入排除开发自评及评审结论 | 检查设计正文、公共输入和返工反馈是否泄露无关材料、旧要求或独立评审答案 |
| [宿主绑定](https://github.com/TiyXR/LoopForge/blob/29fd7f6378095ebbf074b61bd8ebdc2d5ce082dd/internal/runtime/windows_codex_binding.go)与[命令组装](https://github.com/TiyXR/LoopForge/blob/29fd7f6378095ebbf074b61bd8ebdc2d5ce082dd/internal/runtime/windows_codex.go) | 使用临时 HOME、角色权限、材料路径、`developer_instructions` 和标准输入 | 在最后一次组装后核对角色指令与标准输入，区分已提交正文、路径引用及后续工具结果 |
| [工具事件](https://github.com/TiyXR/LoopForge/blob/29fd7f6378095ebbf074b61bd8ebdc2d5ce082dd/internal/runtime/windows_codex_tools.go) | 核对命令事件顺序，记录命令摘要及退出码 | 哪些受控读取可以核对内容和范围，哪些操作只留下调用记录 |
| [重做检查](https://github.com/TiyXR/LoopForge/blob/29fd7f6378095ebbf074b61bd8ebdc2d5ce082dd/internal/domain/windows_role_retry.go) | 确认失败和退出后才能定向重做。改简报或已有候选后重做设计需要重新预检 | 保留这些检查，验证同因失败、失效期间的迟到结果及新旧运行关联 |

[通用提示词组装](https://github.com/Tencent/LoopForge/blob/v0.4.6/internal/engine/prompt.go)与 Windows 五角色路径分别核对。对前驱输出、显式产物占位符、公共输入和反馈逐一做展开测试，不能从一条路径的结果推断另一条。

**规则核对分两条路径。** 两仓的干净会话分别按 [AGENTS.md 发现规则](https://developers.openai.com/codex/guides/agents-md/)核对实际适用文件和覆盖关系。P03 Windows 执行器设置 `project_doc_max_bytes=0`，由[角色组装逻辑](https://github.com/TiyXR/LoopForge/blob/29fd7f6378095ebbf074b61bd8ebdc2d5ce082dd/internal/runtime/windows_codex_role.go)合并已绑定的规则和角色提示。逐一核对来源、版本、优先级和最终指令摘要。不能以文件存在或一次手动读取证明两个入口均已加载。

## 技术选型和取舍

以下资料用于制定探测计划。T01 仍由设计 Agent 联网复查确切版本、维护状态、许可、兼容性、配置、替代方案和维护成本。记录采用依据、未覆盖行为与可删除项。接入成熟实现时同步删除被替换的代码、入口、配置、依赖和失效测试，保留行为回归。

- **编排。** 优先使用 [LoopForge v0.4.6](https://github.com/Tencent/LoopForge/releases/tag/v0.4.6) 及现有 Fork 的[运行、产物、事件和人工动作](https://github.com/Tencent/LoopForge/blob/v0.4.6/docs/api/orchestration.md)。保留 [MIT 与第三方声明](https://github.com/Tencent/LoopForge/blob/v0.4.6/LICENSE)。原生运行评测在终态后手动触发，不承担运行中阻止派发的职责。
- **执行。** 保留 [Codex 非交互模式](https://developers.openai.com/codex/noninteractive/) 的 `codex exec --json` 和结构化输出。按 [CLI 0.179.0 事件定义](https://github.com/openai/codex/blob/rust-v0.179.0/codex-rs/exec/src/exec_events.rs)探测命令结果、文件变更和调用关联。将客户端升级与实验变量分开。用量归属沿用 [P02 分层核验](../p02/acceptance.md)。
- **观察。** 在固定版本和临时 HOME 下探测 [Codex Hooks](https://learn.chatgpt.com/docs/hooks) 的 `PreToolUse`、`PostToolUse`，包括事件缺失、报错和超时。覆盖不足就标明缺口。明确违规仍由平台和 Runner 在可控边界检查。无需新增强制 Skill 或自研权限系统。
- **测试。** 优先用现有 Go 测试、Python `unittest` 和 Playwright。[Go testing/synctest](https://pkg.go.dev/testing/synctest) 适合进程内退避和定时器，[Playwright Clock](https://playwright.dev/docs/api/class-clock) 可验证界面时间。真实连接、断线和进程退出另做集成验证。[Promptfoo 断言](https://www.promptfoo.dev/docs/configuration/expected-outputs/)只作为对照评测候选，已有断言足够时不引入新依赖。

## 现场与版本

1. 复用[本地部署](../deployment.md)。麒麟仅使用 `$HOME/tiyloop/dev` 内的 Rootless Docker、MySQL 与现有应用。Windows A 在机主会话运行原生 Runner 和 Gate，沿用回环转发及[本机登录](../p02/codex-login.md)。角色串行，各次尝试新会话。禁止静默换机、换号、换模型或改用 Key。
2. 沿用[工作区规则](../../../agents/git-workspaces.md)。小型合成材料仅放本地任务分支和忽略目录。隔离、身份、进程和网络沿用基础设施。严重问题依[逐项例外规则](../../../agents/service-scope.md)处理。实验结果、账号、源码材料、日志和凭据不送入公开搜索或 GitHub。
3. T08 固定主仓提交、子模块指针、Fork、制品摘要、Runner、Gate、CLI、角色、规则、简报和测试入口。需要更新时遵循现有离线制包和原位升级流程。停派并核实活动任务后切换，先验证无模型路径和旧模板兼容性。回退前同样停派，核对应用、数据和角色配置兼容性。
4. 收尾核对无待处理任务、旧进程、临时 HOME 或测试监听，停止本次临时转发，复查原登录。平台保留可追溯的运行与候选记录。版本或模板变化后重测受影响项并重新独立复核。
