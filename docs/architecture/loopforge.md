# LoopForge 后台接入

[架构总览](overview.md) · [技术选型](technology.md) · [工作台设计](../development/ui-design.md) · [R02 验收](../acceptance/r02.md)

## 唯一用户入口

用户和平台管理员都在 TiyLoop 登录、配置和排障。浏览器只加载 TiyLoop 页面，调用同源业务接口。保留 LoopForge 原生前端源码，便于跟进上游。交付环境不发布原生站点，不嵌入其页面，也不提供跳转到后台的链接。

| 访问方 | 可用路径 | 边界 |
| --- | --- | --- |
| 浏览器 | Caddy → 工作台、登录入口、TiyLoop 业务 API 和进度流 | 仅开放产品定义的操作。页面、附件、错误、重定向和高级设置均留在本站 |
| 业务服务 | 内部网络 → LoopForge 公开接口、Git、Buildbot 和制品服务 | 按业务动作调用所需接口。调用者不能传入任意后台路径、请求方法或目标地址 |
| Runner | 独立机器通信入口 → 引擎的登记、心跳、领取、回传等原生通信 | 只提供实际使用的机器协议。机器入口不承载工作台、原生页面或管理功能 |

「公开接口」指上游提供给集成方的稳定用法。部署时用 [Compose 网络](https://docs.docker.com/compose/how-tos/networking/)和 [Caddy 路由](https://caddyserver.com/docs/caddyfile/patterns)限定可达范围。不能照搬上游示例的宿主机端口发布，也不能将整个原生 API 前缀透传给浏览器。数据库、Buildbot 控制台和制品库管理入口同样不向用户开放。

## 一次登录

首次设置、登录、会话过期和退出均由工作台呈现。优先复用 [LoopForge 的原生认证](https://github.com/Tencent/LoopForge/blob/v0.4.6/docs/api/README.md)和同源入口。登录信息只经受信入口送交原认证方，业务服务只使用已核验的身份、作用范围和权限结果。工作台不要求用户生成个人 Token、复制绑定命令或再次登录原站。

R02 要实测当前版本对登录、项目核权、代用户执行、进度订阅及会话失效的支持。对后台请求仍须核对实际操作者和目标项目。仅能反向代理、收到 HTTP 成功状态或看到页面，都不足以证明统一登录成立。遇到缺口先核实上游能力，保留具体阻塞，不以共享管理员账号或开放后台临时代替。

## 从业务动作到原生执行

| 工作台动作 | TiyLoop 的处理 | 后台事实 |
| --- | --- | --- |
| 绑定本地执行机 | Catalog 关联开发者、机器、工作目录、容量和本人 AI 账号引用 | LoopForge 登记、关联和探测，[Windows 服务](windows-runner.md)上线 |
| 开始处理 | Task 记录本次开发者选机与资源，选取主仓模板，创建或关联 Issue，核对派发条件 | LoopForge 按指定执行机运行，核对实际机器、账号和原生 Task、Run |
| 查看进度 | Task 将当前步骤、阻塞、结果转换为业务用语，仅按需取详情 | 原生 Run、尝试、事件和产物 |
| 取消或继续 | 先核对原任务，区分仍在运行、等待输入、已失败和结果未知 | 原生取消、补充输入或明确发起的新尝试 |
| 构建版本 | Release 使用指定提交请求构建并登记实际制品 | Buildbot 作业、实际提交、制品摘要 |
| 调查或更新现场 | Site 确定现场执行器、版本及复测条件。Task 在一个业务任务下关联两端各自的原生执行 | LoopForge 调用本地执行机安排调查、分析与修复，现场执行器只执行命令并回传结果 |

## 两端执行与换机

固定版 [v0.4.6 的工作区绑定](https://github.com/Tencent/LoopForge/blob/86bcbcd7cc033f259ff92d69694b8f1561e48445/internal/engine/workflow_runner_binding.go#L89-L110)要求共享检出的步骤绑定同机。[已有工作区](https://github.com/Tencent/LoopForge/blob/86bcbcd7cc033f259ff92d69694b8f1561e48445/internal/engine/workflow_runner_binding.go#L205-L245)限制换机。[Issue 选机](https://github.com/Tencent/LoopForge/blob/86bcbcd7cc033f259ff92d69694b8f1561e48445/internal/httpapi/issue_runner.go)检查项目可用性，不能据此推断可迁移工作区。

[R01](../acceptance/r01.md)先验证公开接口和原生配置能否让 LoopForge 分别调度本地 AI 和无 AI 的现场命令。两端使用独立执行上下文，只传必要指令和结果材料。若无法回传或关联，记录实际阻塞，再判断是否存在必须修改 Fork 的通用缺口。

未开始时可直接改选本地执行机，派发前按新选择准备工作区。运行中不换机，失联先回查。确认中断或失败且旧执行已停后，换机须复核资源与写锁，按已保存的提交和材料在新工作区发起新执行。Task 保留原任务、旧尝试、失败原因和新关联。缺少提交或材料时指出缺项与无法恢复的部分，不承诺延续未保存的改动。

## 派发、等待与恢复

1. 对已建 Issue 使用 [Issue 派发](https://github.com/Tencent/LoopForge/blob/v0.4.6/docs/api/collaboration.md)。原生要求澄清或前置任务未完成时，原页保留输入并指出缺项。同一提交重复点击只产生一次派发。
2. `POST /api/issues/{issueId}/dispatch` 返回 201 表示已创建原生任务。保存业务任务、Issue、原生 Task、Run 和模板版本的对应关系。启动成功后继续跟踪结果。
3. 每个活跃运行共享一个[事件订阅](https://github.com/Tencent/LoopForge/blob/v0.4.6/docs/api/orchestration.md)。重连时分别传入遥测 `after` 和日志 `logsAfter`，事件 `id` 表示运行修订。按运行及尝试核对原始结果，事件截断时回查详情。
4. 派发响应丢失时通过 `GET /api/issues/{issueId}/runs` 核对已有运行。运行中断线时通过 `GET /api/runs/{runId}` 核对状态。无法确认就显示「正在核对结果」，不自动重发或将超时判作失败。事件不可用时按[等待规则](../development/agent-rules.md)限频回查。
5. Task 依据完成条件判断业务结果。失败的 CI 保持失败，现场问题须取回 Site 的复测结论。工作台只展示当前所需信息，下一角色按需取得相关材料。

## 两个仓库的修改界线

主仓维护业务 UI、模板与五角色拓扑、交接语义、设计分支、退回目标、CI 接入和验收规则。优先通过[配置接口](https://github.com/Tencent/LoopForge/blob/v0.4.6/docs/api/registry.md)与原生工作流交付。协议适配放在调用方使用的客户端内，无需另建转发服务。

Fork 负责通用执行能力，包括 Windows 适配、机器能力、任务进程、运行事实和恢复。只有能复现且必须由执行端解决的通用缺口才修改 Fork。R01 可在内部验证原生流程。R02 的用户路径必须独立走完，不接受以打开原生页面补步骤的结果。
