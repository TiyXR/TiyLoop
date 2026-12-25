# TiyLoop

[English](README.md) · **简体中文**

TiyLoop 面向中小软件团队，支持自托管。团队从一条客户反馈或主动需求出发，经 AI 研发、独立评审、真实构建和发布审批，追踪到客户现场实际生效的版本。

**P01、[P02](docs/zh-CN/development/loopforge/p02/acceptance.md) 和 [P03](docs/zh-CN/development/loopforge/p03/acceptance.md) 已通过。[P04](docs/zh-CN/development/loopforge/p04/README.md) 待执行。** 操作者已从麒麟工作台发起五角色流程，在 Windows 个人执行机上复用本机 ChatGPT 登录完成验证。主仓以 `integrations/loopforge` 固定[团队 Fork](https://github.com/TiyXR/LoopForge/tree/codex/tiyloop) 的提交。[制包工具](tools/delivery/README.md)可下载候选并导出离线包。[P01 验收](docs/zh-CN/development/loopforge/p01/acceptance.md)覆盖安装和独立运行，验收使用上游界面。

**GitHub 只用于 TiyLoop 自身研发。** 团队通过版本化离线包交付。平台安装、运行、升级、回退和产品管理均在本地完成，不依赖 GitHub 或 GHCR。模型服务单独配置。

**首个真实任务。** P01–P05 通过后即可进入 P10，用平台完成一项 TiyLoop 小改动。P06–P09 单独验证扩大使用范围所需的能力。详见[设计选型、代码质量与安全例外](docs/zh-CN/agents/service-scope.md)。

| 阅读入口 | 主要问题 |
| --- | --- |
| [产品与使用流程](docs/zh-CN/overview/product.md) | 团队、管理员与客户分别决定什么？ |
| [研发架构调整](docs/zh-CN/development/loopforge/README.md) | TiyLoop、LoopForge、Git 和 CI 各自负责什么？ |
| [Fork、主仓库引用与界面](docs/zh-CN/development/loopforge/fork.md) | 如何保留自有界面并选择性合入腾讯更新？ |
| [部署方案](docs/zh-CN/development/loopforge/deployment.md) | 工作台、Codex 和 Windows 原生构建运行在哪里？ |
| [P01 实施计划](docs/zh-CN/development/loopforge/p01/README.md) · [17 项验收](docs/zh-CN/development/loopforge/p01/acceptance.md) | 如何把团队 Fork 部署到本地并验证不依赖 GitHub？ |
| [P02 技术方案](docs/zh-CN/development/loopforge/p02/README.md) · [18 项验收](docs/zh-CN/development/loopforge/p02/acceptance.md) | 如何通过 Windows 原生 Runner 复用本机 Codex 登录？ |
| [P03 方案](docs/zh-CN/development/loopforge/p03/README.md) · [24 项验收](docs/zh-CN/development/loopforge/p03/acceptance.md) | 如何让五个 Agent 协作，并在设计失效时阻止开发？ |
| [P04 方案](docs/zh-CN/development/loopforge/p04/README.md) · [24 项验收](docs/zh-CN/development/loopforge/p04/acceptance.md) | 如何保护 Agent 注意力、发现目标偏离并验证纠正结果？ |
| [P01–P10 验证计划与验收标准](docs/zh-CN/development/loopforge/acceptance.md) | 何时可以用这套平台开发 TiyLoop 自身？ |

[全部设计文档](docs/zh-CN/README.md) · [开发规则](AGENTS.md)

<details>
<summary>MIT 许可 · 中文参考译文</summary>

版权所有 © 2026 TiyXR 和 TiyLoop 贡献者

特此免费授予任何获得本软件及相关文档文件（以下简称“软件”）副本的人不受限制地处置本软件的权利，包括但不限于使用、复制、修改、合并、出版、分发、再许可和销售本软件副本的权利，并允许获得本软件的人享有同样的权利，条件如下。

本软件的所有副本或实质性部分均须包含上述版权声明和本许可声明。

本软件按“原样”提供，不附带任何明示或默示的担保，包括但不限于对适销性、特定用途适用性和不侵权的担保。在任何情况下，对于因本软件、使用本软件或对本软件的其他处置而产生的或与之有关的任何索赔、损害或其他责任，无论其依据为合同、侵权或其他行为，作者或版权持有人均不承担责任。

许可条款以[首页所附英文原文](README.md)为准。

</details>
