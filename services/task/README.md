# Task 服务｜R02 单条需求

[OpenAPI 契约](openapi.yaml)固定工作台提交和原单回查接口。同一次提交保留 `Idempotency-Key`。提交成功后保留返回的 `id` 和 `url`。回查只用这个 URL。表单中的 `executionBindingId` 取本人当前 Catalog 研发上下文返回的 `machines[].id`。未取到任务 ID 时，可以用原键和原正文重取。

`201` 表示业务记录已保存，`200` 可返回同一记录。界面以 `status` 和可选的 `blocker`、`result.summary` 呈现进度。服务器每次重新核对产品权限，并且只使用原操作者的委托刷新原生状态。`unknown` 表示正在核对，`blocked` 表示当前无法继续，`passed` 只表示本次只读需求通过。任务结果无发版资格。初始开发输入、原生 ID 和实际检查引用保存在 Task 数据库，通过同一业务 ID 关联。

## 接入

Go 1.26.12、Gin 1.12.0、GORM 1.31.2。调用 `NewStore` 时注入连接到 Task 自有 MySQL 的 GORM 句柄，按部署流程显式运行 `Migrate`。`NewHandler` 返回独立 HTTP 处理器，由统一入口挂载。接入方注入经验证的用户和独立的 Catalog、LoopForge 委托回调。真实入口和用户委托的有效性留到联验。模块不自启对外监听或读取原站数据库。

Task 在当前用户范围查询 Catalog 的 `/api/catalog/v1/products/{productId}/development-context`。只有真实上下文和可选的指定或默认执行机才进入后续核对。没有经验证的只读计划时，按需要 Release 占用的需求保留原单。真实入口可在 R01 联验后注入 `VerifyReadOnly`，仅许可已批准的固定验证样例。计划必须核实候选运行器能强制只读、固定有效流程版本和资源约束，拒绝可被其他用户改写的模板。原生 Issue 和派发 API 无法单独证明这些条件。现阶段真实提供方尚未接入。

只读验证模板通过本次指定结果节点和当前尝试的 JSON 制品提供 `startCommit`、`exitCode` 和 `summary`。Task 核对原生 Issue、Task、Run、项目、工作流版本、机器及操作者，再检查起始提交和退出码。发布或现场动作没有入口。LoopForge 采用固定版 v0.4.6 的协作、预检、派发及 Run API。 [上游 OpenAPI](https://github.com/Tencent/LoopForge/blob/v0.4.6/docs/api/openapi.yaml) · [运行与制品](https://github.com/Tencent/LoopForge/blob/v0.4.6/docs/api/orchestration.md)

写入前保存阶段，重新打开只通过 GET 回查。原生创建 Issue 回执丢失时按既定 Issue ID 查，确认 Issue 后显示尚未派发。派发回执丢失时查同一 Issue 的运行列表，仅采用唯一匹配的 Run。候选执行详情按同一 Task ID 共享至少 30 秒的读取间隔。没有调度队列、自动重新执行或后台补发。首次调用前后中断留下的待核对记录可被原单读回。

## 验证

运行 `go build ./...` 和 `go test ./...`。测试通过 HTTP 合成双后端和测试存储验证契约、并发只派一次、两处丢回执、空或歧义回执、访问范围、缺失前提、旧尝试制品与非零退出。正式 MySQL 迁移、统一认证、真实 R01 Windows Runner、账号目录容量和 Release 占用联验待主控安排。
