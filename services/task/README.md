# Task 服务｜R02 单条需求

[OpenAPI 契约](openapi.yaml)固定工作台提交和原单回查接口。表单中的 `executionBindingId` 取当前产品研发上下文中本人选中的 `machines[].id`。未指定时由 Task 重新查询 Catalog 并使用有效的个人默认机。合成来源 `source=demo` 保留原单并阻断真实派发。工作台仅持久化产品 ID、`Idempotency-Key` 和已知的业务 ID。取得业务 ID 后，通过返回的 `url` 刷新进度。

`201` 表示业务记录已保存，`200` 可返回同一记录。界面以 `status` 和可选的 `blocker`、`result.summary` 呈现进度。服务器每次重新核对产品权限，并且只使用原操作者的委托刷新原生状态。`unknown` 表示正在核对，`blocked` 表示当前无法继续，`passed` 只表示本次只读需求通过。任务结果无发版资格。初始开发输入、原生 ID 和实际检查引用保存在 Task 数据库，通过同一业务 ID 关联。

## 接入

### 独立 HTTP 宿主

在本模块运行 `go run -mod=readonly ./cmd/task-host`。独立构建用 `go build -mod=readonly ./cmd/task-host`。通过受信宿主传入进程配置。

| 配置 | 用途 |
| --- | --- |
| `TIYLOOP_TASK_HOST_LISTEN` | 默认 `127.0.0.1:8083`，只供受信同源入口接入。 |
| `TIYLOOP_TASK_MYSQL_DSN` | 已显式迁移的 Task MySQL 专库。账号只访问该库，DSN 必须具名且关闭多语句。启动做连接检查，不执行迁移。 |
| `TIYLOOP_TASK_LOOPFORGE_ORIGIN` | 固定可信的内部 LoopForge HTTP(S) 源站。使用既有登录、退出和原生会话。 |
| `TIYLOOP_TASK_CATALOG_ORIGIN` | 固定可信的内部 Catalog HTTP(S) 源站，须提供下述两个路径并核 Task 服务身份。 |
| `TIYLOOP_TASK_CATALOG_TLS_CERT_FILE`、`TIYLOOP_TASK_CATALOG_TLS_KEY_FILE` | 可选的宿主提供的标准 TLS 客户端证书及私钥文件。仅在 HTTPS 下成对配置。 |
| `TIYLOOP_TASK_CATALOG_TLS_CA_FILE` | 可选的 Catalog HTTPS 服务端信任根 PEM。提供时只用该信任池，省略时保留系统信任与主机名校验。 |

同源入口只将 `GET /api/task/v1/tasks/{taskId}` 和 `POST /api/task/v1/products/{productId}/requirements` 接到此监听器，保留 HTTP 方法、完整路径、公共 Host、原生 `agentflow_user` Cookie 及 POST 原幂等键。Go 的跨源浏览器写保护基于现有请求头。登录正文由既有入口直接送原生认证方，Task 不挂登录、通用原生代理或内部端点。Task 入口通过固定原生 `GET /api/auth/current` 核会话，无效为 `401 authentication_required`，身份源不可核为 `503 authentication_unavailable`。基于原生用户数字 ID 形成稳定 Actor，业务处理器只取得已核身份和请求内委托，原始 Cookie 与 Authorization 头在进入 Handler 前移除。

Task 的 Catalog 客户端向内部源站请求 `GET /internal/catalog/v1/products/{productId}/read-scope` 与 `GET /api/catalog/v1/products/{productId}/development-context`，只委托当次已核的原生 Cookie。Catalog 必须在受信入口独立核 Task 服务身份，再核同一用户委托。公开 `catalog-readhost` 不具备该内部路由。HTTPS 客户端证书可交既有 mTLS 入口核验；使用 HTTP 须由部署提供受信通道及独立服务身份核验。HTTP 地址、普通私网和用户 Cookie 本身均不证明服务身份。命令不接受用自报身份头或共享用户代替信任装配。

同源工作台在两个 Task 路由上发送单值 `X-TiyLoop-Expected-Actor`，值取挂载时 Catalog 返回的 `actorId` 字符串。入口保留该请求头。Task 先核原生会话，再做精确比较。请求头为空、重复或与原生操作者不一致时，在接触业务存储及下游之前返回 `409 actor_changed`。该请求头仅用于一致性比较，不转送下游。不带此字段的调用沿用现有合同。工作台收到该错误后应重新核会话，保留原单索引和提交键，等待用户操作。

本命令尚未接入已核验的执行提供方。`VerifyReadOnly` 留空，业务按现有上下文和 blocker 记录提交。缺可用执行机时为 `execution_machine_unavailable`，即使机器可选也需已有 Release 占用或获准只读提供方。该命令当前不会发出原生 Issue、预检或派发写入，已有运行仍可按原关联回读。

Go 1.26.12、Gin 1.12.0、GORM 1.31.2。调用 `NewStore` 时注入连接到 Task 自有 MySQL 的 GORM 句柄，按部署流程显式运行 `Migrate`。`NewHandler` 返回独立 HTTP 处理器，由统一入口挂载。接入方注入经验证的用户和独立的 Catalog、LoopForge 委托回调。真实入口和用户委托的有效性留到联验。模块不自启对外监听或读取原站数据库。

Task 在当前用户范围查询 Catalog 的 `/api/catalog/v1/products/{productId}/development-context`。只有真实上下文和可选的指定或默认执行机才进入后续核对。没有经验证的只读计划时，按需要 Release 占用的需求保留原单。真实入口可在 R01 联验后注入 `VerifyReadOnly`，仅许可已批准的固定验证样例。计划必须核实候选运行器能强制只读、固定有效流程版本和资源约束，拒绝可被其他用户改写的模板。原生 Issue 和派发 API 无法单独证明这些条件。现阶段真实提供方尚未接入。

GET 原单和仅回查通过既有 Catalog 委托访问内部 `/internal/catalog/v1/products/{productId}/read-scope`。Catalog 继续核对操作者的产品可见性和原生研发项目读权。仓库、Runner 和研发写权限只用于新建及明确继续的完整研发上下文。当前可读项目与冻结的原单项目一致时，Task 才允许原操作者用自己的委托刷新原执行。改绑后仍有读权时返回原单保存的状态与结果。

验证基线由服务端 `VerifyReadOnly` 随获准的固定样例提供，包含原目标维护线上的四段版本和核准的 Git 提交。工作台只提交 `maintenanceLine`，收到 `startVersion` 后可展示。只读验证模板通过当前结果节点和尝试的 JSON 制品提供实际检出的 `startCommit`、`exitCode` 和 `summary`。Task 核对原生 Issue、Task、Run、项目、工作流版本、机器及操作者，再与核准的起始提交比对并检查退出码。 [上游 OpenAPI](https://github.com/Tencent/LoopForge/blob/v0.4.6/docs/api/openapi.yaml) · [运行与制品](https://github.com/Tencent/LoopForge/blob/v0.4.6/docs/api/orchestration.md)

首次提交回执丢失时，向同一 POST 路径发送 `{"mode":"recover"}`，附原提交键。Task 按已核验的操作者、产品和键查原单，查无或不可见返回 `404 task_not_found`。切换会话后保留待核对状态，切回原账号即可再次核对。普通同键重复提交只返回已有原单。

业务单已保存但初始提交超过 30 秒仍无原生写入登记时，GET 显示 `blocked/submission_not_dispatched`。原操作者明确点击「继续提交」后，向同一 POST 路径发送 `{"mode":"recover","continueIfUnsent":true}`，附原提交键。Task 重新核对权限并从原单读取正文，条件更新只允许一个请求接手。查回和继续都沿用原业务 ID。

每次原生写入前保存阶段。创建 Issue 回执丢失时按既定 Issue ID 查，确认 Issue 后显示尚未派发。派发回执丢失时查同一 Issue 的运行列表，再通过 `GET /api/tasks/{id}` 验证 Run 与原生 Task 双向关联，并确认原生 Task 是 `primary/manual`。如果只有后续重跑、关联无法核对或存在多个首次派发候选，原单继续等待核对。原生写入已登记的操作即使使用原键提交，也只返回原 Task。

## 验证

运行 `go build ./...` 和 `go test ./...`。测试通过 HTTP 合成双后端和测试存储验证契约、并发只派一次、两处丢回执、空或歧义回执、访问范围、缺失前提、旧尝试制品与非零退出。正式 MySQL 迁移、统一认证、真实 R01 Windows Runner、账号目录容量和 Release 占用联验待主控安排。

### MySQL 8.4 定向验收

`TestTaskMySQL84` 默认跳过。独立验收使用获准的空 MySQL 8.4 专库，库名以 `tiyloop_task_test_` 开头，测试账号仅能访问该库。通过受信方式把 `TIYLOOP_TASK_TEST_MYSQL_DSN` 和一致的 `TIYLOOP_TASK_TEST_MYSQL_SCHEMA` 注入测试进程，关闭 DSN 的 `multiStatements`。在 Task 模块运行一次。

```text
go test -mod=readonly -count=1 -timeout 60s -v -run '^TestTaskMySQL84$' .
```

测试先核对实际版本、指定库名和空库，再用现有 Store 迁移。通过真实数据库核对同键提交、跨人拒绝和关闭连接后回查，Catalog 和 LoopForge 仅使用本机合成夹具。测试保留一张表及一条合成记录供验收方复核，专库清理由验收方处理。
