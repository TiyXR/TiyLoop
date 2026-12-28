# 工作台单产品验证入口

默认构建保留离线原型。启用接口时，由 TiyLoop 同源入口在 `#app` 上输出以下属性，值取自已核验的产品上下文。示例值仅用于说明接口。

```html
<div id="app" data-workbench-mode="live" data-product-id="sample"
     data-maintenance-line="2.6.1"></div>
```

- `live` 挂载前同源查询 `GET /api/catalog/v1/products`，按宿主指定 ID 取唯一可见产品的名称，并校验同一响应的正十进制字符串 `actorId`。会话失效或产品不可见时本页关闭旧作用域，历史缓存恢复时重新核准。宿主通过完整页面重新进入来切换会话。Task 仍独立核验原单读权。新建及继续须满足完整研发上下文和已有写入条件。
- live 入口收到 Catalog 401 时显示本站登录表单。宿主将同源 `POST /api/auth/password` 和 `POST /api/auth/logout` 接到既有原生认证并保留 Cookie 响应头。工作台使用 `{login,password}` 提交登录，退出 POST 无正文。登录成功和退出都用 Catalog 回查确认。退出未确认时，历史恢复及重载只复核会话，保留手动重试并撤下工作台。工作台不读取原生响应正文或跟随跳转。重新登录只恢复已知原单读取或待核状态。
- `demo` 沿用宿主的 `data-product-name`，读取 `source=demo` 的研发上下文，展示合成机器与就绪状态，提交停用。定向测试通过浏览器拦截同源请求模拟接口闭环。
- 已知原单由同一标签页的会话存储保留业务定位，刷新用原单 GET 回查，无需等待研发上下文。Task 明确返回 `blocked/submission_not_dispatched` 时提示尚未派发及核对方式。未取得任务编号且回执不明确时保留待核对标记，锁定新提交。只有 Task 契约明确的入库前拒绝才允许生成新提交键。
- Task 恢复模式按受信会话中的操作者查询。回执丢失时点击「核对原单」，沿用原 POST 和原 `Idempotency-Key`，正文为 `{"mode":"recover"}`。原单明确尚未派发时，只有点击「继续提交」才附加 `continueIfUnsent: true`。纯核对无需等待研发上下文，查不到时保持锁定。继续仍要求完整研发上下文，并由 Task 核对写权限和无原生写入登记。浏览器按已核账号、产品和维护线分区，只保存原幂等键和已知业务任务编号。旧槽不参与当前账号的原单或提交锁。只有明确点击「核对旧提交」且 Task 按当前账号和旧键查到匹配原单，才移入空的当前分区。旧槽缺键时请管理员核对。
- 在线 Task GET 和 POST 用 `X-TiyLoop-Expected-Actor` 传同一次产品响应确认的账号。入口仍以当次会话为准，`409 actor_changed` 会撤下旧作用域、重新核对 Catalog，保留两侧索引及旧槽。工作台等用户主动回查或提交，原操作不会自动重发。

`WORKBENCH_PREVIEW` 可指定供现有浏览器测试使用的本地构建文件。真实会话、Catalog 实机就绪、Task 的只读模板和执行证据由对应服务及环境联验。
