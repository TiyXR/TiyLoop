# Release 维护线占用

独立 Go 服务，当前只为受信 Task 提供[既有维护线的开发占用](openapi.yaml)。无浏览器入口，不创建维护线、Git 分支或发布记录。

## 准备

用 Go 1.26.12 在本目录执行 `go build -mod=readonly -o release-host .`。数据库和证书由基础设施提供，配置不入库。

- `TIYLOOP_RELEASE_MYSQL_DSN` 指向 Release 独立的 MySQL 8.4 数据库，关闭 multiStatements。单独用迁移角色执行 `release-host -migrate`，建表后退出。常驻进程不执行迁移。
- 在 `maintenance_lines` 预置已核实的 `product_id, maintenance_line, repository_id, start_version, start_commit, base_branch`。产品和线构成主键，编号按字节区分大小写。线用规范三段数字，起始版本保留四段，可来自所选旧线。提交用完整小写 Git SHA。基线分支填写实际已核分支，试验线不能据此认定为正式发布。占用中不得改线。
- 运行账号只需读取这两张表和对 `line_writes` 插入、更新。设置 `TIYLOOP_RELEASE_TLS_CERT_FILE`、`TIYLOOP_RELEASE_TLS_KEY_FILE` 和 `TIYLOOP_RELEASE_TLS_CLIENT_CA_FILE` 后启动 `release-host`。默认监听 `127.0.0.1:8086`，可用 `TIYLOOP_RELEASE_LISTEN` 指定内部监听地址。客户端 CA 只签发给 Task。沿用 Catalog 内部模式的 Go 双向 TLS 校验，Task 校验服务端证书。无需用户登录材料，禁止接入公网路由。

## 交互

Task 核实开发权、用户和目标后，先保存全局唯一操作号。首笔可用业务任务号，后续尝试另取新号。对 `/internal/release/v1/products/{productId}/lines/{line}/writes/{operationId}` 操作。

1. PUT 申请。传业务任务、实际操作者、仓库与动作 `develop`。已知预期提交时传 `expectedStartCommit`。首次 201，同参返回 200 原记录。核实 `held`、归属和冻结的版本、提交、仓库与基线分支后，Task 仍须按自身派发记录防重。409 `line_busy` 返回占用人和动作，保留草稿。
2. GET 只查原操作。响应丢失、503、失联或运行结果不明时按原号核对，不更换操作号、不重派、不超时释放。
3. POST 到原路径的 `/finish`。Task 先核实本次执行已停止写入，保存结论，再传原操作号、业务任务号、终态、停写确认和本次原生 Issue、Task、Run 引用。只有已确认未派发且原操作已终止时才用 `not_dispatched`，可带 Issue。Release 依赖 Task 核实运行事实。重交相同回执返回原记录，改动回执或缺少停止证据会被拒绝。

InnoDB 短事务先按产品和线锁定既有行，再核对原操作及占用者。唯一索引约束每条线只允许一个 `active=1`。精确结束只更新本次占用，将 active 置为 NULL 并保留回执。事务外无需持有数据库连接。

## 验证

`go test -mod=readonly -count=1 -v .` 默认只跑离线合成用例。可选的 MySQL 实验需显式提供 `TIYLOOP_RELEASE_TEST_MYSQL_DSN` 和完全同名的 `TIYLOOP_RELEASE_TEST_MYSQL_SCHEMA`，使用独立空库 `tiyloop_release_test_[a-z0-9_]+` 与专用账号。执行 `go test -mod=readonly -count=1 -timeout 45s -v -run '^TestReleaseMySQL84$' .`，用两个连接池核对同线并发、回查、跨线、旧回执和唯一索引。测试会建表并留下合成记录，由专库提供方统一清理。
