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


## 实机就绪投影

浏览器和 `task-internal` 进程可由受信宿主设置 `TIYLOOP_CATALOG_READINESS_FILE`，指向宿主管理的单个本地只读 JSON 文件的绝对路径。默认不启用。发布方维护文件 ACL，使用完整记录替换，并在该绑定、有效根、会话或预算变化时撤下旧记录或立即更新。文件供 Catalog 只读挂载，浏览器和任务工作区没有写入权限。发布方核原生已登记用户、本人账号引用、实际运行根和 Desktop 普通用户的目录访问，并按解析后的卷标识取当前空间和同一批卷账。

| JSON 对象 | 必填字段 |
| --- | --- |
| `binding` 和 `facts` 的共同范围字段 | `userId` 为正整数。其余字段为字符串，包含 `productId`、`projectId`、`runnerId`、`bindingRevision`、`directory`、`volumeId`、`accountRef`。两份范围须精确一致。 |
| `binding` 的批准值 | `quotaBytes` 和 `budgetBytes` 为正整数。预算来自该产品获准的单一任务模板。未核预算时不发布可选记录。 |
| `facts` 的宿主观测 | `rootMatch` 与 `directoryReady` 为布尔值。`callerFreeBytes`、`usedBytes`、`reservedBytes` 为非负整数字节，零也须显式提供。`measuredAt` 与 `expiresAt` 为 UTC RFC 3339 时间，覆盖同批目录、空间与卷账观测。 |

Catalog 同次读取原生项目范围，核本人绑定、机主、共享、在线、Windows Direct terminal、在线 Desktop 和在线的本机 Codex 非交互能力。政策剩余从额度减已用和未计入已用的预约，物理剩余只从调用者可用字节减预约。两种剩余均须覆盖完整预算。缺证、配置不合、时效失效保持阻塞，公开响应仅返回既有机器状态。该投影无容量写入，派发前仍需在短事务中按机器与卷原子预约，并另行核原生运行准入。 [研发范围契约](../../openapi.yaml)

## Task 单卷预约

只有 `task-internal` 模式可设置 `TIYLOOP_CATALOG_TASK_CAPACITY_PRODUCT_ID`，指定一个获准产品，并使用 `TIYLOOP_CATALOG_READINESS_FILE` 指定绝对路径的受保护事实文件。此模式沿用 Task 专用客户端 CA 和原生用户委托。运行角色在现有只读权限外只需预约与卷账表的 SELECT、INSERT、UPDATE。先由迁移角色调用 Catalog `Store.Migrate`，再启用。公开读进程仍用只读账号。

- `PUT /internal/catalog/v1/products/{productId}/capacity-reservations/{operationId}` 接受 `{"runnerId":"…","templateId":"…"}`，从受信绑定读取模板与预算。
- 同路径 GET 回查原操作。POST 到同路径的 `/finish` 先以 `{"phase":"confirm","outcome":"stopped"}`（或 `not_started`）取得已提交的 `finishConfirmation`。确认后状态为 `finishing`，卷继续占用，Task 停止派发。终态事实齐备后，再 POST `{"phase":"settle","outcome":"stopped","confirmationId":"…"}`。结果未知时只 GET 原操作。
- 启用预约时，批准配置加 `binding.templateId`。宿主收到已提交的确认后才采集同卷用量，包含保留目录，在事实文件提供 `facts.settledOperationId`、`facts.settlementConfirmationId` 及晚于确认的 `measuredAt`。`reservedBytes` 明确为零后，由 Catalog 的事务承担新活动预约；结束测量中的零对应经核实已消除的预约。事实不明时继续持有，状态不靠时间自动释放。
- 同一操作恢复沿用原 ID。修改目录、账号或政策时更新绑定修订。对同一物理卷使用稳定的规范卷 ID。

Task 内侧实时 `development-context` 对符合当前获准模板、绑定和预算的可选机器返回 `capacity` 对象，含 `templateId`、`bindingRevision` 和 `budgetBytes`。该对象来自生成机器状态的同一次就绪读取。Task 用它与原预约和计划逐项比对，缺项或漂移时阻断写派发。公开接口省略该对象。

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
