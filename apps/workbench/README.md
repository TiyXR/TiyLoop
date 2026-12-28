# 工作台单产品验证入口

默认构建保留离线原型。启用接口时，由 TiyLoop 同源入口在 `#app` 上输出以下属性，值取自已核验的产品上下文。示例值仅用于说明接口。

```html
<div id="app" data-workbench-mode="live" data-product-id="sample"
     data-product-name="验证产品" data-maintenance-line="2.6.1"></div>
```

- `live` 要求 Catalog 返回相同产品和 `source=live`，且当前用户和所选本地执行机均可用。Task 再核验同一会话、资源和只读计划，返回实际起始版本与业务状态。
- `demo` 读取 `source=demo` 的研发上下文，展示合成机器与就绪状态，提交停用。定向测试通过浏览器拦截同源请求模拟接口闭环。
- 已知原单由同一标签页的会话存储保留业务定位，页面刷新只调用原单 GET。收到不明确的提交回执且缺少任务编号时，保留待核对标记。该标签页等待受信的原单定位能力，页面不会重发原请求。浏览器仅保存定位或待核对标记。

`WORKBENCH_PREVIEW` 可指定供现有浏览器测试使用的本地构建文件。真实会话、Catalog 实机就绪、Task 的只读模板和执行证据由对应服务及环境联验。
