# LoopForge Fork、主仓库引用与界面

[架构调整](README.md) · [目录](../../README.md) · [English](../../../en/development/loopforge/fork.md)

**采用 TiyXR 组织下的公开 GitHub Fork。** 主仓库引用团队开发分支，固定每个交付版本的提交。按 [GitHub 的 Fork 可见性规则](https://docs.github.com/en/pull-requests/reference/forks)，公开上游的 Fork 同样公开。两仓只承载 TiyLoop 自身研发。[团队分支](https://github.com/TiyXR/LoopForge/tree/codex/tiyloop)已设为默认，子模块已登记到 [.gitmodules](../../../../.gitmodules)。

## 两个仓库如何配合

| 位置 | 约定 | 责任 |
| --- | --- | --- |
| 腾讯上游 | `upstream = Tencent/LoopForge` | 只读跟踪正式标签、变更说明和修复。首个基线为 [v0.4.6](https://github.com/Tencent/LoopForge/releases/tag/v0.4.6)，提交 `86bcbcd7cc033f259ff92d69694b8f1561e48445` |
| 团队 Fork | `origin = TiyXR/LoopForge`，默认长期分支 `codex/tiyloop` | `main` 保留作上游参考。长期分支从上述标签的实际提交建立。任务使用 `codex/lf-<任务>` |
| TiyLoop 主仓库 | `integrations/loopforge` | 维护业务服务、部署、契约、文档和子模块指针。主仓库的 `origin` 保持不变 |

## P01 首次接入

1. 先查组织权限、可见性和同名仓库。使用 GitHub 原生 Fork，核对父仓库为 `Tencent/LoopForge`。设置 `upstream`，获取 `v0.4.6`，用 `git rev-parse 'v0.4.6^{commit}'` 核对实际提交，不能把附注标签对象当成提交。
2. 在主仓库 `integrations/loopforge` 保留唯一的本地检出，预留约 1 GiB，首次检出前核对实际空间。用 `codex/lf-p01` 提交必要的规则和构建配置，保留工程约束、MIT 许可和第三方声明。P01 原样使用上游界面。首次真实界面改动放到 P10。
3. 按授权将初始配置合入并推送到 `codex/tiyloop`，将其设为 Fork 默认分支。审核上游工作流的触发条件和权限，只启用本次所需的构建。将[手动构建入口](https://docs.github.com/en/actions/how-tos/manage-workflow-runs/manually-run-a-workflow)放在默认分支上。冻结同一提交给主仓库和 CI。
4. 在主仓库开发线登记以下 `.gitmodules` 和 gitlink。复用上述检出，不另克隆。T03 核对指针，T04 生成镜像，交付前按 [P01 计划](p01/README.md)核对两者。

```ini
[submodule "loopforge"]
    path = integrations/loopforge
    url = https://github.com/TiyXR/LoopForge.git
    branch = codex/tiyloop
```

- [`branch`](https://git-scm.com/docs/gitmodules) 指定主动查询更新时跟踪的分支。主仓库的 Git 树条目（gitlink）记录准确的 Fork 提交。正常构建只在需要该组件且工作区获准时使用 [`git submodule update --init --checkout -- integrations/loopforge`](https://git-scm.com/docs/git-submodule)。核对主仓库 `git ls-tree HEAD -- integrations/loopforge` 的 `160000` 提交与子模块 `HEAD` 一致。禁止在日常构建或部署中自动运行 `--remote`。
- 修改 Fork 时先切任务分支，避免在子模块的分离头指针上工作。一个任务只有一个写入者。主仓库与 Fork 的修改分别提交、评审，跨仓变更用同一需求编号关联。主仓库只提交指针及自身变更，不复制上游源码。
- 本地候选可先用精确提交联调。确认推送后，先保证 Fork 发布给团队的分支包含目标提交且 CI 可取回，再提交或发布依赖它的主仓库指针。不得让共享主仓库引用只存在于个人电脑的提交。发布记录关联上游标签、Fork 提交、主仓库提交和镜像摘要。

## 界面如何形成 TiyLoop 自己的风格

在 Fork 的 [`web/`](https://github.com/Tencent/LoopForge/tree/v0.4.6/web) 中集中维护品牌资源、主题样式和导航。以[产品工作流](../../overview/product.md)安排信息层级，中文优先，保留英文入口。具体配色和组件样式在设计稿中确认。

| 界面 | TiyLoop 定制范围 | 沿用的能力 |
| --- | --- | --- |
| 登录与工作台 | 产品标识、字体、色彩、间距、导航、当前产品与维护线、待处理事项 | 原有登录、团队和项目能力 |
| 研发任务与运行详情 | 突出目标、服务范围、当前角色、阻塞原因、提交、测试与审批。长日志默认折叠 | 流程设计器、运行事件、产物、退回和重试 |
| 客户与交付 | 按客户、问题、版本、投放和实际生效组织业务页面 | 从 TiyLoop 业务 API 读取记录，关联同一次 LoopForge 运行 |

保持一套面向用户的导航。优先使用现有主题入口和独立样式资源，避免大面积改写上游模板。业务规则归主仓库，界面定制与上游更新分别提交。保留 [MIT 许可及第三方声明](https://github.com/Tencent/LoopForge/blob/v0.4.6/LICENSE)，产品标识使用自有资源。仅为改品牌不复制调度器、登录流程或审批引擎。

## 主仓库、Fork 与角色如何同步规则

以主仓库 [AGENTS.md](../../../../AGENTS.md) 和[设计与评审规则](../../agents/service-scope.md)为共同规则来源。[Codex 按项目路径加载指令](https://developers.openai.com/codex/guides/agents-md/)，独立打开 Fork 时不能假定主仓库文件已生效。建立 Fork 时同步以下内容。

| 位置 | 做法 |
| --- | --- |
| Fork 的 `AGENTS.md` | 保留上游工程、目录、测试和贡献要求。用短条款写明设计先行、联网选型、逐项安全例外、服务范围、事件等待、轮询上限、质量与 Git 规则，注明对应的主仓库规则提交和文档路径。独立会话无需读取整个主仓库 |
| Fork 的 `design.md` 与 `AGENTS.md` | [上游界面约定](https://github.com/Tencent/LoopForge/blob/v0.4.6/AGENTS.md#L80-L86)中与自有视觉冲突的部分，明确改用 TiyLoop 的品牌、布局和组件规范。仅覆盖相冲突的视觉条款，保留其他工程约束和许可 |
| LoopForge 角色和任务 | 角色模板注明相同规则版本，按职责引用短条款。等待任务的角色须带上[等待规则](../../agents/service-scope.md#等待任务)，交接注明观察者、原任务及尝试编号、事件来源、截止时间和回退查询间隔。每项任务补充有效目标、需求修订、目标仓库、基线、服务范围和验收条件 |

规则版本取自定义该版条款的主仓库提交，更新子模块指针不需要反向修改 Fork 的规则版本。首次接入、规则变更和合入上游时，在主仓库和 Fork 分别开启干净会话，用 P03、P04 核对实际加载的文件、角色和有效要求。缺失、过期或冲突时先修订并复验，暂停受影响的开发。

## 何时合入腾讯的修改

1. **选择时机。** 关注[发布记录](https://github.com/Tencent/LoopForge/releases)和[升级说明](https://github.com/Tencent/LoopForge/blob/v0.4.6/CHANGELOG.md)。新版本解决实际问题、带来所需功能或修复关键缺陷时评估，日常不自动跟随上游主分支。
2. **独立集成。** 在 Fork 获取上游标签，检查前后差异、API、Runner、数据库迁移、许可证和本地界面改动。从当前 `codex/tiyloop` 建 `codex/lf-sync-<版本>`，合并选定的上游标签并保留合并历史。紧急单项修复可挑选明确的提交并记录来源。禁止强制覆盖长期分支。参考 [GitHub Fork 同步机制](https://docs.github.com/en/pull-requests/how-tos/work-with-forks/syncing-a-fork)。
3. **解决冲突。** 对照上游行为与 TiyLoop 需求逐处处理，重点检查样式、导航、翻译、登录、审批和 API。复核两份规则文件及角色版本，重跑 P03、P04 的规则用例。运行上游检查、相关 [P01–P10](acceptance.md) 和界面回归。对照同一组数据检查桌面和窄屏上的登录、任务、运行、审批及错误状态。结果附版本、截图和阻断项。
4. **晋级与回退。** 评审通过后按授权合入 Fork 长期分支，验证最终提交构建的镜像，再单独更新主仓库指针。失败则保持原指针。研发侧用新提交回退指针。现场使用本地保存的匹配包和配置，按[部署回退方案](deployment.md)先核实数据库兼容性，不依赖 GitHub 拉取旧版本。

---

[← 架构调整](README.md) · [部署方案 →](deployment.md)
