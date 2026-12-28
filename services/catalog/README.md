# Catalog 研发范围查询

工作台和 Task 共用 `GET /api/catalog/v1/products/{productId}/development-context`。响应只包含该产品的研发项目、关联仓库、项目写权限、个人默认机与个人研发机。接口字段见 [OpenAPI 契约](openapi.yaml)。

## 接入

调用 `NewLoopForge` 传入受信的内部源站。浏览器入口将 `NewBrowserHandler(lookup, upstream)` 返回的 `http.Handler` 挂到受信的同源业务路由，保留完整路径。站点继续负责原生登录 Cookie 的签发与退出。

- 浏览器每次查询由原站固定 `GET /api/auth/current` 核定唯一有效的 `agentflow_user` Cookie。仅在原站开启认证并确认当前用户为有效非访客时，同一请求才使用该 Cookie 读取该产品对应的原生项目、仓库和机器。Catalog 不续签、不转发原站 Cookie 或登录地址。访客和已失效会话返回 `401`，源站或认证配置无法核对返回 `503`。
- 受信服务已有用户委托时继续使用 `NewHandler(resolve, lookup, upstream)`。浏览器路由使用 `NewBrowserHandler`。

- `resolve` 核验会话，或核验 Task 身份及用户委托，返回同一操作者的正整数原生用户 ID 和其已核验的 LoopForge 会话。缺失依赖返回 `503`。身份无效时返回 `ErrAuthenticationRequired`。请勿将客户端自报用户 ID 或未经验证的 Cookie 直接作为解析结果。
- `lookup` 根据已验证的用户 ID 和产品 ID 读取调用者可见的产品关联及本人研发机绑定。产品不存在或不可见时返回 `ErrProductNotFound`。
- 上游读取使用固定的项目、仓库及项目机器查询，转送该用户的会话。项目机器列表复用 LoopForge v0.4.6 原生选机路径。真实接入前须对 R01 候选验证该路径、会话失效和用户委托。 [原生选机实现](https://github.com/Tencent/LoopForge/blob/86bcbcd7cc033f259ff92d69694b8f1561e48445/web/app/runners.js)
- 在线且已共享只说明两项检查通过。当前适配器没有桌面、账号、目录和单卷空间的核验证据，此时返回 `blocked / unverified`，保留个人默认，在派发前等待必要的核验结果。接口不会自动改选机器。

## 合成需求闭环

工作台与 Task 在隔离联验中共用通过 `NewDemoHandler(resolve, lookup, fixture)` 显式创建的端点。由联验宿主注入合成身份和单产品 `DemoFixture`，通过同一 `lookup` 提供每名操作者的产品可见范围、已绑定机器和个人默认。合成机必须具备样例中明确的项目授权、在线、桌面、账号、目录和单卷空间条件，才返回 `selectable`。查询参数或请求头无法开启合成模式。

JSON 字段和错误码保持一致。工作台把 `source=demo` 显示为演示，Task 只在合成路径消费该结果。真实接入使用 `NewHandler`，并核对 `source=live` 和派发前的真实就绪结果。产品和研发项目已确认可见时，仓库关联不可读返回 `409 development_binding_invalid`。

## Task 内部产品读权

将 `NewReadScopeHandler(resolve, lookup, upstream)` 只挂在 Task 到 Catalog 的内部入口。受信 `resolve` 须同时核验 Task 服务身份与当前用户委托。浏览器、公开业务入口和合成工厂只挂各自的处理器。

`GET /internal/catalog/v1/products/{productId}/read-scope` 返回 `200` 和 `{"productId":"…","developmentProjectId":"…"}`，两项均为非空字符串。该结果经过产品可见性与同一操作者的原生项目读取确认。项目只读成员可使用。仓库关联及执行机准备不参与判定。历史单的目标仍取 Task 保存的执行关联。

| HTTP | 结果 |
| --- | --- |
| `401` | `authentication_required` |
| `404` | `product_not_found`，含原生项目读权拒绝 |
| `409` | `development_project_unconfigured` 或 `development_binding_invalid` |
| `503` | `catalog_unavailable` |

以上响应均带 `Cache-Control: no-store`，失败体为 `{"code":"…"}`。提交和显式继续仍使用完整研发上下文。

## 本机验证

在模块目录使用 Go 1.26.12 运行 `go test -mod=readonly -count=1 -cover ./...`。HTTP 测试通过假上游和测试专用身份验证协议、权限、默认机及失败状态。本机契约测试连通浏览器装配与 LoopForge HTTP 夹具。真实入口、真实绑定数据、机器就绪和需求派发须随候选联验。
