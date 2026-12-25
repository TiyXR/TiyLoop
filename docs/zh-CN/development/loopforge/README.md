# TiyLoop 研发架构调整

[TiyLoop](../../../../README.zh-CN.md) · [目录](../../README.md) · [English](../../../en/development/loopforge/README.md)

**TiyLoop 维护腾讯 LoopForge 的独立 Fork。** P01、[P02](p02/acceptance.md) 和 [P03](p03/acceptance.md) 已通过。麒麟平台已在 Windows 个人执行机上验证单节点只读任务和五角色协作。[P04](p04/README.md) 将验证注意力与目标纠正。主仓库通过子模块固定 Fork 提交，提供[离线制包工具](../../../../tools/delivery/README.md)。1B.4 及之前的实现已在本地归档。

| 要做的决定 | 阅读入口 |
| --- | --- |
| 两个仓库如何协作、如何定制界面和选择性更新 | [Fork、主仓库引用与界面](fork.md) |
| 如何在麒麟和 Windows 上验证实际运行环境 | [部署方案](deployment.md) |
| 如何交付第一个离线包、分配任务和判定通过 | [P01 计划](p01/README.md) · [17 项验收](p01/acceptance.md) |
| 如何适配 Windows 执行机并复用 Codex 登录 | [P02 方案](p02/README.md) · [移植](p02/windows-runner.md) · [登录](p02/codex-login.md) · [18 项验收](p02/acceptance.md) |
| 如何在编码前核实设计并安排五个角色协作 | [P03 计划](p03/README.md) · [角色](p03/roles.md) · [设计检查](p03/design-gate.md) · [24 项验收](p03/acceptance.md) |
| 如何保护 Agent 注意力并纠正偏离 | [P04 计划](p04/README.md) · [输入与交接](p04/focus.md) · [纠正](p04/correction.md) · [工作台](p04/workbench.md) · [24 项验收](p04/acceptance.md) |
| 如何判断可以用它开发 TiyLoop | [P01–P10 验证计划和验收标准](acceptance.md) |

## 产品范围

面向中小企业和由本团队操作的客户现场。保留[从客户反馈到现场复测](../../overview/product.md)的产品目标。优先保护 AI 的注意力、保证规则生效、交付可验证的代码。业务按职责拆分，服务仍是单个开发 Agent 的默认最大范围。已有平台可独立部署，TiyLoop 只补业务功能、必要的接口适配和自有界面。

## 研发与本地运行的边界

TiyLoop 自身研发可使用 GitHub 与 Actions。研发侧按固定提交构建，交付人员按目标版本取回缺失内容、在制包机组包，核验后交给本地管理员。实际部署、产品管理和 Agent 调度留在本地。下图描述受管产品的运行路径。Git、CI、Runner、身份与存储均使用本地服务，模型接入单独配置。详见[本地部署独立性](../../overview/product.md)。

```mermaid
flowchart TD
    U[管理员与研发团队] --> UI[TiyLoop 工作台 · Fork 定制界面]
    UI --> B[TiyLoop 业务服务]
    UI --> L[LoopForge 流程与审批]
    B -->|需求与目标修订| L
    L -->|运行状态与产物引用| B
    L --> A[角色与 Codex 执行环境 · Windows / Linux]
    A --> G[本地 Git 工作分支与评审]
    G --> CI[本地 CI]
    CI --> W[Windows 原生编译与测试]
    CI --> X[Linux 与容器测试]
    CI -->|固定提交的结果| B
    B --> R[版本、客户投放与生效核验]
```

## 谁负责什么

| 事实或操作 | 唯一负责方 | TiyLoop 的衔接方式 |
| --- | --- | --- |
| 产品、客户问题、需求目标、维护线和验收条件 | TiyLoop 业务服务 | 登记任务修订、目标服务、基线、允许材料及排除项。向 LoopForge 发送精简任务 |
| Agent 角色、模型、规则、工作区、排队、运行、中断、退回和人工节点 | LoopForge 自托管平台 | 通过[公开 API](https://github.com/Tencent/LoopForge/blob/v0.4.6/docs/api/README.md)关联 Issue、Task、Run 和节点。按需读取详情，禁止跨库写入 |
| 分支、差异、提交、PR 和合并历史 | Git 与托管平台 | 评审和测试绑定具体提交。遵循[工作区与合并规则](../../agents/git-workspaces.md)，推送前由用户确认 |
| Windows 原生工具链、Linux 测试、构建状态及产物 | 已有 CI 和制品存储 | 关联作业、提交、日志和制品摘要。用 CI 执行 .NET 与 Unreal Engine，不再自建 Windows 调度器 |
| 发布、客户范围、安装意愿和实际生效版本 | TiyLoop 业务服务与产品适配器 | 开发验收、正式发布、客户安装分别决定。现场沿用已有远程操作和诊断工具，按应用及插件实测版本回填 |

首次接入以一条关系串联两端，`业务任务及修订 → Issue → Task → Run → 工作分支和提交 → CI 作业 → 评审与验收`。保存可回查的标识和链接。SSE 用于刷新视图，重连后复查服务端状态。受理只表示开始，模型自述、节点成功或一份日志均不能代替验收。失联且结果不明时先按原标识查证，避免重复派发或重复推送。

## 工作流与注意力

功能研发流程设五个角色，所有功能都经过设计。主控按当前需求修订安排节点和依赖，优先用 LoopForge 的[角色配置](https://github.com/Tencent/LoopForge/blob/v0.4.6/docs/api/registry.md#L93-L100)、流程和现有 CI 执行[设计与评审规则](../../agents/service-scope.md)。P03 已验证缺少有效设计时开发节点不会启动。仅在提示词中提醒开发者自行检查，不能满足这一要求。

1. **需求分析**明确目标、非目标、服务范围和验收条件，拆出跨服务任务。
2. **设计**是开发的必经前置节点。联网核查现有能力和成熟开源方案，交付带来源的选型、自研边界、清理清单和验证办法。小任务可用短结论。缺项、过期或无依据时退回设计，不能派发开发。仅需配置时不再安排编码。
3. **开发**在任务分支按设计实现。选型不适用或需要新增依赖时退回设计。交接提交、修改摘要、风险和待复查文件。
4. **独立评审**用新会话核对固定提交、设计结论、代码质量和旧路径清理。无关问题单独记录。
5. **测试**核对实际 CI 与验收条件。失败时只交回反例和必要日志，修正后重测并重新评审。人工确认候选时查看实际结果，手动推进节点不能代替检查通过。

[上游通用提示词](https://github.com/Tencent/LoopForge/blob/v0.4.6/internal/engine/prompt.go#L122-L149)会汇入本次输入和[直接前驱的非空输出](https://github.com/Tencent/LoopForge/blob/v0.4.6/internal/engine/prompt.go#L179-L189)。[Windows 五角色路径](p04/technical.md)单独选择交接产物。两条路径都应只传当前必要结论和引用。用户更正时标明替代关系，同因连续失败两次后停止原方案并重新分析。P04 通过[三组对照](p04/experiments.md)核对客户端实发输入、受控读取和实际行为。

## 技术取舍和迁移

- 以 [LoopForge v0.4.6](https://github.com/Tencent/LoopForge/releases/tag/v0.4.6) 为首个对照版本。复用其角色、流程、运行管理和审批能力。借鉴 [Symphony 的任务隔离和仓库工作流](https://github.com/openai/symphony/blob/v0.0.3/elixir/README.md)，本轮不并行部署 Symphony、Temporal 或另一套派发队列。
- 身份、凭据、访问控制、进程隔离、网络和提权交给基础设施。缺能力时先调整需求、配置或现有组件。仅当确实严重且仍无法解决时，按[安全例外流程](../../agents/service-scope.md)逐个问题独立审核，管理员批准后才能开发。放行前须复测、独立评审并由管理员逐项批准具体候选。
- 新基线不带入旧调度器、消息库、Runner、Codex 执行器、独立证据服务或试验脚本。按需要从旧验收场景提取仍有效的业务行为，每种操作只保留一条生效路径。P01 已在唯一的 `$HOME/tiyloop/dev` 退役旧开发环境，保留 Rootless Docker，未迁移旧数据。本地 Git 归档仍留作参考。
- P01–P05 通过后直接用 P10 验证一项小型自身开发任务。P10 通过后可继续同类工作，并行验证 P06–P09。十项全部通过后再决定全面采用和客户投放。
- 关键场景未通过时记录具体缺口，先核对上游修复、配置和现有 CI。确需改变路线时再评估其他产品。保留旧方案供对照，不自动恢复 1B.4 开发。

---

[← 产品与使用流程](../../overview/product.md) · [Fork 与界面 →](fork.md)
