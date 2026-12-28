# 工作台交互原型

[界面规则](ui-design.md) · [R02 验收](../acceptance/r02.md)

## 首次使用

首次打开从示例项目「杭州中心仓」开始，后续优先回到上次选择的项目。首屏只回答三件事，当前在哪个项目、如何提出问题、哪些问题需要我处理。先直接描述问题，点击「开始处理」。附件、完成条件按需添加。只有确实需要用户选择时，才在原任务旁显示具体动作。

| 范围 | 常用操作 | 主动打开后才显示 |
| --- | --- | --- |
| 平台 | 查找产品、查看跨项目任务和待办 | 哪个项目、哪条任务的处理经过 |
| 产品 | 提出研发需求，查看项目与版本 | 需求原文、完成条件和处理结果 |
| 项目 | 报告现场问题，查看哪些问题仍需处理 | 相关机器、原始材料和复测经过 |

打开任务、补充信息和切换范围是三个独立动作。提交、进度变化、失败和完成均不自动展开详情。无需用户干预时只更新当前状态。任务和分项目草稿留在浏览器内存，刷新后恢复初始样例。浏览器可记住主题、侧栏宽度和最近选择的示例项目。附件仅显示文件名。原型不登录、不发送附件、不连接现场或调用模型。演示结果不能作为 R01、R02 运行证据。

## 评审时试用

1. 提交一句话，观察新任务在列表第一行从「正在调查」到「已解决」。新增和继续处理的任务模拟约 7 秒的进度，预置任务保留不同状态以便对照。
2. 在「出库单打印时出现空白页」旁选择机器，先取消，再选定并继续。只补这一项信息，不重新填写问题。
3. 主动点一条任务，核对原文和处理经过。按 Esc 收起。在不同项目间切换，检查未提交的草稿不会串到别处。
4. 选产品可提研发需求，选项目可报告问题。回到平台核对同一条任务。用搜索或快捷键 Ctrl+K 查找已有任务。

## 在本机打开

有构建产物时直接用浏览器打开 `artifacts/design/workbench/index.html`。无需启动服务。依赖许可随附于同目录的 `licenses.md`。从源码生成时，在主仓执行以下命令，使用 Node.js 24 和 npm。

```sh
cd apps/workbench
npm ci
npm run build
```

`npm test` 会检查类型、重新构建，并用本机 Edge 无头运行交互用例。已有其他 Playwright 支持的浏览器时可设置 `TEST_BROWSER` 选择对应通道。源码见[工作台模块](../../apps/workbench/src/App.vue)与[浏览器用例](../../apps/workbench/tests/workbench.test.mjs)。

## 设计选型

沿用[主仓技术选型](../architecture/technology.md)及 [LoopForge 的视觉约定](https://github.com/Tencent/LoopForge/blob/v0.4.6/design.md)。使用 [Vue 单文件组件](https://vuejs.org/api/sfc-spec.html)和 [Element Plus 抽屉](https://element-plus.org/en-US/component/drawer.html)提供页面和键盘交互。使用 [Lucide Vue](https://lucide.dev/guide/vue/) 的线性图标，保留[来源与许可](https://github.com/lucide-icons/lucide/blob/main/LICENSE)。主题色只用于品牌、明确的状态和主要操作。

用 [vite-plugin-singlefile](https://github.com/richardtallent/vite-plugin-singlefile)（MIT）生成可直接打开的离线演示，使用 [Playwright](https://playwright.dev/docs/browsers)（Apache-2.0）在本机浏览器验证。依赖版本见工作台锁文件。示例任务和进度模拟与界面组件分开，接入真实业务接口时移除模拟逻辑。此次不创建业务服务或修改执行引擎。
