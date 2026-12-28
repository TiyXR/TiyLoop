# 技术选型与复用

[服务边界](overview.md) · [执行引擎](loopforge.md) · [Windows Runner](windows-runner.md) · [界面规则](../development/ui-design.md)

## 选型依据

以 [LoopForge v0.4.6](https://github.com/Tencent/LoopForge/releases/tag/v0.4.6) 的 [Go 依赖](https://github.com/Tencent/LoopForge/blob/v0.4.6/go.mod)和[部署配置](https://github.com/Tencent/LoopForge/blob/v0.4.6/compose.yaml)为对照。下表的版本用于说明已查过的基线。实际交付版本以各模块依赖锁定文件、子模块提交和制品清单为准。

| 用途 | 采用的技术与来源 | 采用理由与自研范围 |
| --- | --- | --- |
| 工作台 | [Vue 3](https://vuejs.org/guide/typescript/overview)、[TypeScript](https://github.com/microsoft/TypeScript)、[Vite](https://github.com/vitejs/vite)、[Element Plus](https://element-plus.org/en-US/guide/theming) | 复用构建工具、表格、树、表单和弹窗。主仓负责业务交互、版式和主题 |
| 业务服务 | [Go 1.26.12](https://go.dev/doc/devel/release)、[Gin 1.12.0](https://github.com/gin-gonic/gin/releases/tag/v1.12.0)、[GORM 1.31.2](https://github.com/go-gorm/gorm/releases/tag/v1.31.2) | 与引擎共用工具链。每个服务单独构建，独立管理业务模型，不引用 Fork 内部包 |
| 持久化 | [MySQL 8.4 LTS](https://dev.mysql.com/doc/refman/8.4/en/mysql-releases.html) | 起步共用一个实例，Catalog、Task、Site、Release、LoopForge 各用独立数据库与账号，按阶段创建 |
| 接口与进度 | HTTP JSON、[OpenAPI 3.1](https://github.com/Tencent/LoopForge/blob/v0.4.6/docs/api/openapi.yaml)、[SSE](https://github.com/Tencent/LoopForge/blob/v0.4.6/docs/api/orchestration.md) | 每个服务发布自己的契约。按需接入原生事件，断线后回查原运行 |
| 入口与部署 | [Caddy 2](https://caddyserver.com/docs/caddyfile/patterns)、[Docker Compose](https://docs.docker.com/compose/how-tos/production/) | 统一站点、静态资源和受控路由。单机起步，服务间使用独立地址，允许分机或集群部署 |
| AI 执行 | [LoopForge](https://github.com/Tencent/LoopForge)、Windows 原生 Go Runner、[Windows Service Control Manager](https://learn.microsoft.com/zh-cn/windows/win32/services/automatically-starting-services) | 复用工作流、调度和系统服务管理。通用 Windows 缺口在 Fork 处理 |
| 源码与 CI | Git、[Buildbot 4.3.0](https://github.com/buildbot/buildbot/releases/tag/v4.3.0) | 关联实际检出的提交、作业和结果。采用[固定修订](https://docs.buildbot.net/latest/developer/raml/sourcestamp.html)，分支名不能证明实际受测版本 |
| 制品与交付 | 本地 OCI 制品库、[regctl 0.12.0](https://github.com/regclient/regclient/releases/tag/v0.12.0) 和产品已有打包工具 | 按摘要复用已有层，支持[本地 OCI 目录和差量传输](https://regclient.org/cli/regctl/image/copy/)。普通 Windows 大文件的二进制差分另在 R05 按实际数据验证 |

### 许可与交付

- [Vue](https://github.com/vuejs/core)、Vite、[Element Plus](https://github.com/element-plus/element-plus)、[Gin](https://github.com/gin-gonic/gin) 和 [GORM](https://github.com/go-gorm/gorm) 使用 MIT 许可。[Go](https://go.dev/LICENSE) 和 [x/sys](https://pkg.go.dev/golang.org/x/sys@v0.50.0/windows/svc/mgr) 使用 BSD 类许可。
- TypeScript、[Caddy](https://github.com/caddyserver/caddy)、[Compose](https://github.com/docker/compose) 和 [regclient](https://github.com/regclient/regclient) 使用 Apache-2.0。[LoopForge](https://github.com/Tencent/LoopForge/blob/v0.4.6/LICENSE) 主体使用 MIT，第三方组件沿用各自许可。
- [MySQL](https://dev.mysql.com/doc/refman/8.4/en/what-is-mysql.html) 提供 GPL 和商业许可选择，[Buildbot 主程序](https://github.com/buildbot/buildbot/blob/v4.3.0/master/COPYING) 附 GPL v2 文本。交付前按实际随包分发的组件、镜像和素材分别核对来源、许可、声明和源码提供要求。

### 维护线与选择发布

R02 复用 [MySQL 8.4 锁定读](https://dev.mysql.com/doc/refman/8.4/en/innodb-locking-reads.html)在短事务内核对并更新维护线占用。事务结束即释放行锁，跨运行占用由 Release 的业务记录保持，替代仅靠浏览器互斥的演示。

R05 复用 [Git 2.55 的 cherry-pick](https://git-scm.com/docs/git-cherry-pick)（[GPL v2](https://github.com/git/git/blob/v2.55.0/COPYING)）按提交应用变更，替代直接打包开发分支头。Git 可报告合并冲突，业务依赖和所选范围由 Release 核对。保留原验收提交与新提交的对应关系，交给 Buildbot 验证组合结果。

## 主仓目录约定

以下为开发时的归属。按阶段创建实际使用的目录，避免提前生成服务骨架。

```text
apps/workbench/                统一工作台与主题
services/
  catalog/                     产品、项目、设置与资源关联
  task/                        业务任务、流程选择与结果
  site/                        现场调查、投放与复测
  release/                     维护线与写锁、版本、清单和交付策略
integrations/
  loopforge/                   已有子模块，固定 Fork 提交
  loopforge-client/            公开接口的协议适配
  buildbot/                    构建配置和作业结果适配
workflows/
  software-development/        研发角色、规则和原生流程模板
  field-diagnosis/             现场调查与复测模板
deploy/
  compose/                     本地部署组合
  caddy/                       工作台、业务和机器路由
```

每个业务服务独立维护 Go Module、API 定义、数据库迁移和测试。共享客户端只处理必要的协议转换，业务规则留在所属服务。工作台使用一套组件和导航，服务拆分不增加用户操作步骤。

## 暂缓引入的组件

LoopForge 已负责运行编排，首条任务沿用原生事件和查询接口。起步不引入第二个工作流引擎、消息队列、Redis、独立搜索集群或 Kubernetes。若出现原生接口无法满足的投递、容量或多机运维需求，先记录可复现的缺口，再按[协作规则](../../AGENTS.md)联网复核方案。采用开源实现后清除被替代的代码、配置和依赖，保留有效行为测试。
