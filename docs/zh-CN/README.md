# TiyLoop 设计文档

[首页](../../README.zh-CN.md) · [English](../en/README.md)

## 产品与架构

- [产品、现场诊断、版本和交付](overview/product.md)
- [LoopForge 架构调整与职责划分](development/loopforge/README.md)
- [Fork 开发分支、子模块、界面与上游同步](development/loopforge/fork.md)

## P01 · 从公开 Fork 到本地部署

- [五项决定、八个任务与执行顺序](development/loopforge/p01/README.md)
- [P01-01 至 P01-17 验收条件与证据](development/loopforge/p01/acceptance.md)
- [GHCR + regctl 增量下载、离线制包与选型依据](development/loopforge/p01/delivery-options.md)

## 验证与开发

- [麒麟 Linux、Rootless Docker、Codex 与 Windows CI 部署](development/loopforge/deployment.md)
- [P01–P05 基础验收、P10 自身开发与 P06–P09 扩展验证](development/loopforge/acceptance.md)
- [设计 Agent 选型、注意力、代码质量与安全例外审批](agents/service-scope.md)
- [工作区、提交和合并](agents/git-workspaces.md)
