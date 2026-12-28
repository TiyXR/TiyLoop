# TiyLoop 同源入口

此入口只提供单产品 live 工作台、原生登录和退出，以及 Catalog 的两项浏览器只读查询。Task 路径返回 404。使用 Caddy 2.11.9 的标准模块，入口监听 Windows A 的 IPv4 回环。 [Caddy v2.11.9](https://github.com/caddyserver/caddy/releases/tag/v2.11.9) · [许可](https://github.com/caddyserver/caddy/blob/v2.11.9/LICENSE)

| 环境变量 | 值 |
| --- | --- |
| `TIYLOOP_ENTRY_SITE` | 浏览器实际同源地址，例如 `https://localhost:18444`，含 scheme 和非默认端口，无尾斜杠。使用已确认空闲的回环端口。 |
| `TIYLOOP_ENTRY_ROOT` | 只含交付静态文件的目录，`index.html` 为已组装的 TiyLoop 单文件构建。live ID 与下列产品一致，维护线为已核三段编号。 |
| `TIYLOOP_ENTRY_PRODUCT_ID` | 唯一产品 ID，仅字母、数字、下划线及连字符。 |
| `TIYLOOP_ENTRY_NATIVE` | Caddy 可直达的固定 LoopForge 内部源站，包含 scheme 和地址，无路径。例如 A 原站回环 `http://127.0.0.1:18090`。 |
| `TIYLOOP_ENTRY_CATALOG` | Caddy 可直达的独立 Catalog 回环 HTTP 地址，格式同上。Catalog 已连接专库并指向同一固定 LoopForge 源。 |
| `TIYLOOP_ENTRY_STORAGE` | 本入口独占证书存储绝对路径，限制到运行身份。浏览器须正常信任该入口证书。配置不自动导入根证书。 |
| `TIYLOOP_ENTRY_ADMIN` | 默认 `off`。仅在隔离验证时用独占回环管理地址，便于通过 `caddy stop --address` 正常退出。 |

从本目录用现有二进制执行 `caddy validate --config Caddyfile --adapter caddyfile`，再在获准窗口运行 `caddy run --config Caddyfile --adapter caddyfile`。同一浏览器登录和退出，分别由 Catalog 产品列表的 200 与 401 确认当前会话。运行前核对前台 Host、HTTPS、原生 Cookie 的生效范围、原站可达性及 Catalog 在 Windows 回环的接入。数据库保持原私网或 Unix socket。认证只投影 HTTP 状态和成功时的 Cookie 头，页面不读取会话值。保留空 200 以匹配工作台的状态处理。

在已指定的本地取证目录中设置 `TIYLOOP_ENTRY_TEST_DIR`，将 `TIYLOOP_ENTRY_CADDY` 指向现有官方二进制，执行 `node --test entry.test.mjs`。该用例使用临时回环 HTTPS、合成上游和仅测试进程信任的临时 CA，覆盖请求形状、身份边界、状态投影、原生 Cookie、默认 404 及清退。
