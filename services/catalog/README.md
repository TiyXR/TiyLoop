# Catalog 研发范围查询

工作台和 Task 共用 `GET /api/catalog/v1/products/{productId}/development-context`。响应只包含该产品的研发项目、关联仓库、项目写权限、个人默认机与个人研发机。接口字段见 [OpenAPI 契约](openapi.yaml)。

## 独立只读服务

在本模块运行以下命令。

```powershell
go run -mod=readonly ./cmd/catalog-readhost
```

独立交付可用 `go build -mod=readonly ./cmd/catalog-readhost`。通过受信宿主为进程传入以下配置。

| 配置 | 用途 |
| --- | --- |
| `TIYLOOP_CATALOG_READHOST_LISTEN` | 默认 `127.0.0.1:8082`。独立部署时可指定已有受信入口可达的地址。 |
| `TIYLOOP_CATALOG_MYSQL_DSN` | 已显式迁移并导入数据的 Catalog MySQL 8.4 专库。使用仅有查询权限的运行账号，DSN 必须指定库名并禁用多语句。 |
| `TIYLOOP_CATALOG_LOOPFORGE_ORIGIN` | 受信的内部 LoopForge 源站，只填 HTTP 或 HTTPS 源站。 |

服务启动时只核数据库连接，不执行迁移。监听器只提供 `GET /api/catalog/v1/products` 和 `GET /api/catalog/v1/products/{productId}/development-context`。由既有同源入口挂载这两个路径并保留前缀，原生登录及 Cookie 签发仍由认证方负责。服务不读取登录密码，不记录会话、DSN 或原站响应。测试命令为 `go test -mod=readonly -count=1 -v ./cmd/catalog-readhost`，只用本机 HTTP 和 SQL 夹具。

## 接入

调用 `NewLoopForge` 传入受信的内部源站。浏览器入口将 `NewBrowserHandler(lookup, upstream)` 返回的 `http.Handler` 挂到受信的同源业务路由，保留完整路径。站点继续负责原生登录 Cookie 的签发与退出。

- 浏览器每次查询由原站固定 `GET /api/auth/current` 核定唯一有效的 `agentflow_user` Cookie。仅在原站开启认证并确认当前用户为有效非访客时，同一请求才使用该 Cookie 读取该产品对应的原生项目、仓库和机器。Catalog 不续签、不转发原站 Cookie 或登录地址。访客和已失效会话返回 `401`，源站或认证配置无法核对返回 `503`。
- 受信服务已有用户委托时继续使用 `NewHandler(resolve, lookup, upstream)`。浏览器路由使用 `NewBrowserHandler`。

- `resolve` 核验会话，或核验 Task 身份及用户委托，返回同一操作者的正整数原生用户 ID 和其已核验的 LoopForge 会话。缺失依赖返回 `503`。身份无效时返回 `ErrAuthenticationRequired`。请勿将客户端自报用户 ID 或未经验证的 Cookie 直接作为解析结果。
- `lookup` 根据已验证的用户 ID 和产品 ID 读取调用者可见的产品关联及本人研发机绑定。产品不存在或不可见时返回 `ErrProductNotFound`。
- 上游读取使用固定的项目、仓库及项目机器查询，转送该用户的会话。项目机器列表复用 LoopForge v0.4.6 原生选机路径。真实接入前须对 R01 候选验证该路径、会话失效和用户委托。 [原生选机实现](https://github.com/Tencent/LoopForge/blob/86bcbcd7cc033f259ff92d69694b8f1561e48445/web/app/runners.js)
- 在线且已共享只说明两项检查通过。字段缺证时返回 `blocked / unverified` 并保留个人默认。已批准的接线可将受信宿主记录与同次原生桌面及本机账号能力一起用于 [只读就绪投影](cmd/catalog-readhost/README.md#实机就绪投影)。接口不会自动改选机器。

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

## Catalog 自有库装配

在独立 Catalog MySQL 8.4 库注入 `NewStore(db)`，由迁移角色显式调用 `Migrate(ctx)`。迁移逐条创建 Catalog 关联表与单卷预约表，服务启动不跑迁移。运行角色使用既有表，仅需相关读写权限。若迁移中断，先核已有表结构再重试。导入是受信宿主操作，公开入口不提供写路由。

- `NewStoredCatalog(store, upstream).BrowserHandler()` 挂同源业务入口，提供可见产品列表和原有研发上下文。产品列表调用默认原生可见项目数组。成功响应包含 `products` 和同一请求已核用户的 `actorId`，包括空产品列表。`actorId` 是正十进制字符串，供工作台划分本地回查状态。响应缺失、包含限制摘要、有续页信号或读取失败时拒绝返回部分结果。
- `DevelopmentHandler(resolve)` 和 `ReadScopeHandler(resolve)` 分别挂到 Task 的受信调用路径。沿用已有委托与响应，后者只查产品关联和当前研发项目读权。
- `ImportProduct` 仅用于导入宿主已核准的既有产品关联。宿主校验函数接收已核用户 ID 和完整记录，Catalog 再查原生项目与仓库归属。同一内容可重试，冲突不覆盖。此入口不规定未来产品创建政策。
- `SavePersonalBinding` 要求宿主校验该用户和 Runner 的已核本地研发登记，再用同一会话查原生机主。未验证的用途不能由标签替代。默认与绑定一并保存，已有偏好需要明确选择才替换。

当前在线或已共享均不代表执行条件已核实，缺少证据的真实机器仍不可选。现有合成、旧注入装配可继续使用。已关联的项目读权无法确认时，避免从未授权的本地记录泄露产品存在性。

## 独立登记确认

已获准的写宿主可用 `StoredCatalog.EnrollmentHandler(approval)`，以精确用户 ID、产品关联、本人研发机 ID 和本站 Origin 装配。只挂 `GET` 与 `POST /api/catalog/v1/products/{productId}/enrollment`，保持浏览器 Host 和 Origin。现有 `catalog-readhost` 不挂此处理器，继续使用只读连接。 [接口合同](openapi.yaml)

GET 核对现有会话、项目写权、仓库归属和原生机主，返回待确认的名称及 ID，不写业务记录。POST 需明确确认并带回这三个原生 ID，通过原生重核后将产品导入、本人绑定和默认写入同一事务。配置必须来自宿主核准的关联与研发机登记，不能以客户端提交值配置机主或用途。已存在的关联不同则保留原记录。写入完成后从既有研发上下文读取机器状态。

## MySQL 8.4 定向验收

合成测试默认跳过 `TestCatalogMySQL84`。独立验收使用获准的、空的专用 MySQL 8.4 schema，名称须以 `tiyloop_catalog_test_` 开头。通过现有方式在进程环境提供 `TIYLOOP_CATALOG_TEST_MYSQL_DSN` 和完全一致的 `TIYLOOP_CATALOG_TEST_MYSQL_SCHEMA`，关闭 DSN 的 `multiStatements`。在此模块运行。

```powershell
go test -mod=readonly -count=1 -v -run '^TestCatalogMySQL84$' .
```

测试核对数据库和版本后才迁移，随后保留测试表与样例行供验收。复测选用另一个已授权的空测试专库。

## 本机验证

在模块目录使用 Go 1.26.12 运行 `go test -mod=readonly -count=1 -cover ./...`。HTTP 测试通过假上游和测试专用身份验证协议、权限、默认机及失败状态。本机契约测试连通浏览器装配与 LoopForge HTTP 夹具。真实入口、真实绑定数据、机器就绪和需求派发须随候选联验。
