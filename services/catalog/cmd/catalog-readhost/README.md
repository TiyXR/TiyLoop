# Catalog 宿主

缺省使用浏览器模式，在 `127.0.0.1:8082` 提供产品列表和研发上下文。Task 配套进程使用同一可执行文件，设 `TIYLOOP_CATALOG_READHOST_MODE=task-internal` 后默认为 `127.0.0.1:8084`，只提供以下两个 GET。

- `/internal/catalog/v1/products/{productId}/read-scope`
- `/api/catalog/v1/products/{productId}/development-context`

两个模式均可通过 `TIYLOOP_CATALOG_READHOST_LISTEN` 指定受信监听。复用 `TIYLOOP_CATALOG_MYSQL_DSN` 的已迁移只读专库和 `TIYLOOP_CATALOG_LOOPFORGE_ORIGIN` 的固定原生源。Task 模式只在项目内监听，把以下文件配置交给 Go 的标准 TLS 验证。

| 配置 | 文件 |
| --- | --- |
| `TIYLOOP_CATALOG_TASK_TLS_CERT_FILE` | Catalog 服务器证书和中间证书链 |
| `TIYLOOP_CATALOG_TASK_TLS_KEY_FILE` | 对应的 Catalog 服务器私钥 |
| `TIYLOOP_CATALOG_TASK_TLS_CLIENT_CA_FILE` | 基础设施提供的独立 Task 客户端 CA PEM，仅用于该 Task 服务 |

Task 设置 `TIYLOOP_TASK_CATALOG_ORIGIN` 为内部 HTTPS 源，并使用其已有的客户端证书、私钥和 Catalog 服务端信任根配置。Catalog 在 TLS 握手要求客户端证书并核验证书链。信任范围取决于专用 CA 的签发范围，部署需确认该 CA 专用于获准 Task。每个 HTTP 请求仍使用固定原生源重新验证委托会话及本人权限。Task 模式缺少证书配置时启动失败。


## 登记写宿主

为独立进程设置 `TIYLOOP_CATALOG_READHOST_MODE=enrollment`。默认监听 `127.0.0.1:8085`，可通过 `TIYLOOP_CATALOG_READHOST_LISTEN` 指定受信监听。沿用 `TIYLOOP_CATALOG_LOOPFORGE_ORIGIN` 指定已核原生源，`TIYLOOP_CATALOG_MYSQL_DSN` 使用已迁移 Catalog 专库的登记写角色。公开只读与 Task 内侧进程继续使用各自的只读连接。启动不执行迁移。

| 配置 | 来源 |
| --- | --- |
| `TIYLOOP_CATALOG_ENROLLMENT_USER_ID` | 已获准用户的原生 ID，使用无前导零的正十进制整数 |
| `TIYLOOP_CATALOG_ENROLLMENT_PRODUCT_ID`、`TIYLOOP_CATALOG_ENROLLMENT_PRODUCT_NAME` | 已批准登记的产品 |
| `TIYLOOP_CATALOG_ENROLLMENT_PROJECT_ID`、`TIYLOOP_CATALOG_ENROLLMENT_REPOSITORY_ID` | 已批准的原生研发项目与仓库 |
| `TIYLOOP_CATALOG_ENROLLMENT_RUNNER_ID` | 已批准的本人研发机 |
| `TIYLOOP_CATALOG_ENROLLMENT_ORIGIN` | 对外站点的精确 Origin，无尾斜线 |

同源入口只将该产品的 `GET` 和 `POST /api/catalog/v1/products/{productId}/enrollment` 转给写宿主，保留公共 Host、Origin、Cookie 和 Fetch Metadata。宿主在每次请求重新核验会话与资源关系。GET 返回预览，POST 需要用户明确确认。 [接口合同](../../openapi.yaml)
