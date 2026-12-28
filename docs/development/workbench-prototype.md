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

## 给产品增加功能

1. 在项目页的产品分组点「需求开发」。输入想要的功能，例如「缺货时提醒采购」，点「开始开发」。演示依次显示分析、开发、评审、测试，完成后进入「待发布」。
2. 点需求旁的「去发布」，版本管理会只勾选这一项。也可以直接点「版本管理」，从已通过验证的需求中勾选本次内容。直接进入默认不选，返回时保留当前产品的选择。多行需求可以展开核对原文。开发中的功能不会进入版本。
3. 点带版本号的按钮，例如「发布 2.6.2.0」。示例按产品当前的目标维护线建议[四段版本号](git-rules.md)。新线首发保留末尾的零，同线再发依次为 `2.6.2.1`、`2.6.2.2`。展开版本记录可查包含的改动和使用中的项目。发布不会改变任何现场版本。
4. 要让现场用上新功能，另点「更新项目」，选择目标后开始更新。核对完成后，「交付项目」和对应项目的「部署记录」同步显示新版本。未选项目保持原版本。

这是工作台原型的业务演示，状态变化使用本地样例。真实开发、构建、发布及现场更新仍按[阶段计划](../architecture/overview.md)接入。

## 评审时试用

1. 提交一句话，观察新任务在列表第一行从「正在调查」到「已解决」。新增和继续处理的任务模拟约 7 秒的进度，预置任务保留不同状态以便对照。
2. 在「出库单打印时出现空白页」旁选择机器，先取消，再选定并继续。只补这一项信息，不重新填写问题。
3. 主动点一条任务，核对原文和处理经过。按 Esc 收起。在不同项目间切换，检查未提交的草稿不会串到别处。
4. 选产品可提研发需求，选项目可报告问题。回到产品或平台的「全部任务」核对同一条任务。用搜索或快捷键 Ctrl+K 查找已有任务。

## 在本机打开

有构建产物时直接用浏览器打开 `artifacts/design/workbench/index.html`。无需启动服务。依赖许可随附于同目录的 `licenses.md`。从源码生成时，在主仓执行以下命令，使用 Node.js 24 和 npm。

```sh
cd apps/workbench
npm ci
npm run build
```

`npm test` 会检查类型、重新构建，并用本机 Edge 无头运行交互用例。已有其他 Playwright 支持的浏览器时可设置 `TEST_BROWSER` 选择对应通道。源码见[工作台模块](../../apps/workbench/src/App.vue)与[浏览器用例](../../apps/workbench/tests/workbench.test.mjs)。

## 设计选型

参考 [GitLab 的发布与部署划分](https://docs.gitlab.com/topics/release_your_application/)，在版本页区分产品发布与项目更新。沿用 Vue 3.5.48 的[多选绑定](https://vuejs.org/guide/essentials/forms)和 Element Plus 2.14.10 的[对话框](https://element-plus.org/en-US/component/dialog)（均为 MIT），复用已有选择、焦点和关闭行为。用独立版本记录替换从项目安装情况反推版本的只读列表，支持一个新版本尚未被任何项目采用。

[npm 的 SemVer](https://github.com/npm/node-semver) 用三段数字表示正式版本，[NuGet 规范化](https://learn.microsoft.com/en-us/nuget/concepts/package-versioning)会省略末位零。原型只从示例产品的目标维护线和既有记录展示建议号，移除三段自增逻辑。正式编号将由 Release 服务统一分配，工作台只显示其结果。

沿用[主仓技术选型](../architecture/technology.md)及 [LoopForge 的视觉约定](https://github.com/Tencent/LoopForge/blob/v0.4.6/design.md)。使用 [Vue 单文件组件](https://vuejs.org/api/sfc-spec.html)和 [Element Plus 抽屉](https://element-plus.org/en-US/component/drawer.html)提供页面和键盘交互。使用 [Lucide Vue](https://lucide.dev/guide/vue/) 的线性图标，保留[来源与许可](https://github.com/lucide-icons/lucide/blob/main/LICENSE)。主题色只用于品牌、明确的状态和主要操作。

用 [vite-plugin-singlefile](https://github.com/richardtallent/vite-plugin-singlefile)（MIT）生成可直接打开的离线演示，使用 [Playwright](https://playwright.dev/docs/browsers)（Apache-2.0）在本机浏览器验证。依赖版本见工作台锁文件。示例任务和进度模拟与界面组件分开，接入真实业务接口时移除模拟逻辑。此次不创建业务服务或修改执行引擎。
