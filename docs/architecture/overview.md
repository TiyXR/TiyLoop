# 架构与执行边界

[项目首页](../../README.md) · [协作规则](../../AGENTS.md)

## 从一项任务开始

用户选定产品和项目，描述要解决的问题。工作台从项目取得执行机器、目标版本和默认配置。TiyLoop 将必要材料和任务交给 LoopForge，保存业务任务与原生运行的关联。用户在原页看到进度、下一步和可验证的结果。

| 责任方 | 管理的内容 | 如何核实结果 |
| --- | --- | --- |
| TiyLoop | 工作台、产品与项目、业务规则、流程模板、版本与现场交付 | 关联需求、运行、提交、制品和现场实际版本 |
| LoopForge | AI 调用、原生工作流、任务调度、工作区、取消与执行记录 | 通过公开接口查询本次运行和尝试 |
| 执行机器 | 运行本机工具、脚本、构建和产品自动化接口 | 返回退出状态、输出和实际产物 |
| Git 与 CI | 源码、评审对象、测试作业 | 核对同一提交的真实结果 |

各服务独立演进，公开接口是协作边界。业务服务不直接写执行引擎的数据库。先复用已具备的能力，有实际需求再增加服务。GitHub 只参与本项目研发，现场管理、构建、更新和回退都能在本地完成。

## Windows 通用执行

研发、构建和现场共用 Runner。受信任机器可直接运行 PowerShell、批处理、Python 等已安装工具。普通步骤使用机主当前权限。需要管理员权限的步骤调用 Windows 自带的[提权机制](https://learn.microsoft.com/windows/security/application-security/application-control/user-account-control/how-it-works)，由操作系统处理同意或拒绝。拒绝、超时和执行失败分别记录。强制隔离的任务只能发往具备相应能力的机器。

## R01 基线与验证

采用 [Tencent/LoopForge v0.4.6](https://github.com/Tencent/LoopForge/releases/tag/v0.4.6) 的提交 `86bcbcd7cc033f259ff92d69694b8f1561e48445`。子模块固定提交。先验证原生功能和[平台适配](https://github.com/Tencent/LoopForge/pull/881)、[任务执行](https://github.com/Tencent/LoopForge/pull/882)、[安装与更新](https://github.com/Tencent/LoopForge/pull/875)的适用性，按实测缺口选择最小改动。保留上游许可、第三方声明及社区贡献来源。

先验证注册、选机、脚本、取消与退出，再用非业务材料验证本机 Codex 登录、改动文件、执行测试、Git 提交和原生结果回看。单独核对提权同意、拒绝与无人响应。此处列的是验收目标，基线本身不证明任务已跑通。
