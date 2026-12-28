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

## 开发者和本地执行机

「我的资源」是平台下的独立页面。点「设置」修改本人的本地执行机。选择该机已登录的本人 AI 账号、允许用于开发测试的文件夹和每块盘的容量上限。可设为个人默认。点「绑定执行机」可试用其他已登记的示例设备。

每台机器旁有「删除绑定」。先显示机器名和删除范围，取消或按 Esc 可放弃。确认后移除个人设置，保留实际文件、本机登录、已安装的执行机和历史任务。离线也能删除。任务正在使用时显示原因，结束后可删。删除默认机不自动指定替代机，最后一台移除后可重新绑定。

「需求开发」和「现场问题」只在提交按钮旁显示一个执行机下拉框，默认沿用个人默认机。展开后列出本人绑定的全部本地执行机，选择即切换本次任务。在「我的资源」管理后，点「返回任务」接着填写。离线、未登录或空间不足时保留输入，指出原因，允许改选。进入任务详情才显示开发者、执行机、目录、账号和容量。执行中调整默认值不会改派。

演示的当前开发者是林舟。每台机器的目录和账号来自固定样例，每盘选一个已探测的工作目录，可启用多盘。新任务演示需在单盘放下 12 GB，按顺序选取首个满足条件的目录。可用量取磁盘剩余和个人上限扣除已用量后的较小值。原型只演示选择与记录，不读取真实机器、文件夹或登录信息，不分配磁盘空间，不执行脚本。

现场问题另有项目自己的现场机器。开发者选择的本地执行机负责 AI 分析和修复，现场执行器只负责采集、复现、应用变更和原机复测。可以在原问题详情对照两台机器及各自的步骤。

待补充现场机器、待继续修复或需重新调查的任务在任务行用同样的下拉框更换本地执行机。因现场换版或本线已有新补丁而需要重新核对时，也要重新检查原执行资源。若原机器的账号、目录或容量设置已变化，先在原任务重新选机，保留旧结果。重新选机本身不启动任务，也不会改变现场目标。

## 现场问题如何交付

项目管理员在「现场问题」点一次「开始处理」。调查后，原问题只显示当前需要的动作。无需再提一份研发需求或手选维护线。以下为固定演示情形，原型不会分析文字或实际诊断现场。

| 可试用的现场问题 | 处理结果 | 下一步 |
| --- | --- | --- |
| 杭州中心仓 · 批量导出盘点表时软件闪退 | 修改程序，评审和测试已通过 | 点「发布补丁 2.6.1.2」，再点「更新并复测」。前一步只生成产品版本，后一步只更新杭州 |
| 宁波配送仓 · 库存明细看不到批次号 | 现场为 `2.6.1.0`，已有 `2.6.1.1` 包含修复 | 点「更新并复测」，不重复发版。已经安装时只需复测 |
| 杭州中心仓 · 出库单打印时出现空白页 | 选定机器后模拟调整本机打印设置，交付物没变 | 自动在原机复测，无需发布 |

新提交的问题演示需要新补丁的情况。用现场实际版本定位产品和维护线，从同线最新正式版本修复，和当前浏览的开发线无关。只将这次修复写入发布记录，不夹带待发布需求。发布、更新、原机复测分别记录。核对版本并按原步骤复测通过后才显示「已解决」。其他项目如需升级，可在「版本管理」单独选择。

## 选择维护线

维护线写三段，发布版本写四段。「需求开发」和「版本管理」共用当前产品的维护线选择。选择器直接显示开发中的线或该线当前的正式版本。

1. 在任一页点「新建维护线」。核对起始版本，填写三段编号，预览首发号，再点「创建并切换」。例如从 `2.6.1.1` 建立 `2.7.0`，首发为 `2.7.0.0`。重复、缺段和填了补丁号时原处提示。取消不改变目标。
2. 在「需求开发」选择目标维护线再点「开始开发」。提交后的任务固定在该线。产品的「全部任务」可以跨线查找，点「去发布」会回到该需求所属的线。
3. 要给旧版打补丁，在「版本管理」的已发布版本中找到目标线的最新版本，点这一行的「打补丁」。描述要修复的问题，点「开始开发」。例如选 `2.6.1.1`，验证通过后可发布 `2.6.1.2`。更早的同线版本保留历史，补丁号不回退。

每条线的发布选择独立保留。已提交的任务、发布中的版本和更新中的项目不会跟随下拉框切换。发布与更新分别操作，旧线补丁只更新已在该线的项目。演示允许新线首发时主动选择升级较早版本的项目，不做降级。

## 同一条线正在使用

在同一浏览器的两个窗口打开同一份原型，分别选择同一产品的同一条维护线。第一个窗口开始开发，另一个窗口显示「另一窗口正在开发」，保留草稿，阻止再次开发、修复与发布。另一条线仍可用。原操作完成后恢复入口，不替任何人自动提交。现场仍可报障，需改代码时在原问题中提示等待，解锁后点「继续修复」。调整设置和复测不占用代码维护线。

演示按窗口区分操作人，只共享占用状态，各窗口的示例任务和版本各自独立。关闭演示窗口会终止其本地计时任务。正式环境依赖[服务端记录与原运行核对](../architecture/overview.md)，不能用关页解除后台任务的占用。

## 给产品增加功能

1. 在项目页的产品分组点「需求开发」。输入想要的功能，例如「缺货时提醒采购」，点「开始开发」。演示依次显示分析、开发、评审、测试，完成后进入「待发布」。
2. 点需求旁的「去发布」，版本管理会只勾选这一项。也可以直接点「版本管理」，从本线已通过验证的需求中勾选本次内容。直接进入默认不选，返回时保留本线选择。多行需求可以展开核对原文。开发中的功能不会进入版本。
3. 点带版本号的按钮，例如「发布 2.6.2.0」。示例按产品当前的目标维护线建议[四段版本号](git-rules.md)。新线首发保留末尾的零，同线再发依次为 `2.6.2.1`、`2.6.2.2`。展开版本记录可查包含的改动和使用中的项目。发布不会改变任何现场版本。
4. 要让现场用上新功能，另点「更新项目」，选择目标后开始更新。核对完成后，「交付项目」和对应项目的「部署记录」同步显示新版本。未选项目保持原版本。

这是工作台原型的业务演示，状态变化使用本地样例。真实开发、构建、发布及现场更新仍按[阶段计划](../architecture/overview.md)接入。

## 评审时试用

1. 提交一句话，观察新任务从「正在调查」到出现发布补丁的动作。约 7 秒后可试用发布、更新和原机复测。在发布与更新之间核对「部署记录」，现场仍应在原版。
2. 在「出库单打印时出现空白页」旁选择现场机器，先取消，再选定并继续。只补这一项信息，不重新填写问题。
3. 主动点一条任务，核对原文和处理经过。按 Esc 收起。在不同项目间切换，检查未提交的草稿不会串到别处。
4. 选产品可提研发需求，选项目可报告问题。回到产品或平台的「全部任务」核对同一条任务。用搜索或快捷键 Ctrl+K 查找已有任务。

## 在本机打开

有构建产物时直接用浏览器打开 `artifacts/design/workbench/index.html`。无需启动服务。依赖许可随附于同目录的 `licenses.md`。从源码生成时，在主仓执行以下命令，使用 Node.js 24 和 npm。

```sh
cd apps/workbench
npm ci
npm run build
```

`npm test` 会检查类型、重新构建，并用本机 Edge 无头运行交互用例。已有其他 Playwright 支持的浏览器时可设置 `TEST_BROWSER` 选择对应通道。源码见[工作台模块](../../apps/workbench/src/App.vue)、[常用操作用例](../../apps/workbench/tests/workbench.test.mjs)与[多线发布用例](../../apps/workbench/tests/maintenance.test.mjs)。

## 设计选型

「我的资源」复用工作台的平台导航和主内容区。选机复用 [Vue 的表单绑定](https://vuejs.org/guide/essentials/forms.html)与[原生下拉框](https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Elements/select)，移除选机面板与常驻机器列表。任务详情、绑定、编辑和确认删除复用 [Element Plus 2.14.10](https://github.com/element-plus/element-plus/releases/tag/2.14.10) 的[居中对话框](https://element-plus.org/en-US/component/dialog)（[MIT](https://github.com/element-plus/element-plus/blob/2.14.10/LICENSE)），按 [WAI-ARIA 模态对话框模式](https://www.w3.org/WAI/ARIA/apg/patterns/dialog-modal/)处理键盘和焦点。移除右侧滑出面板和多级返回，窄屏只保留左侧导航。个人绑定归主仓管理，不调用引擎注销机器。

已核对 [LoopForge v0.4.6](https://github.com/Tencent/LoopForge/releases/tag/v0.4.6) 的[个人机器与工作目录](https://github.com/Tencent/LoopForge/blob/v0.4.6/docs/deployment.md#workers-and-runners)、[工作根目录接口](https://github.com/Tencent/LoopForge/blob/v0.4.6/docs/api/openapi.yaml)和[许可](https://github.com/Tencent/LoopForge/blob/v0.4.6/LICENSE)（主体 MIT）。优先复用机主登记、本机登录、能力探测和工作目录，沿用 Vue 3.5.48 [表单](https://vuejs.org/guide/essentials/forms.html)和 Element Plus 2.14.10 [对话框](https://element-plus.org/en-US/component/dialog)，均为 MIT。主仓补充个人资源设置、单任务选机和本地与现场的分工，替换只记录一台现场机器的表示。原生默认根目录与会话选机不足以证明每个工单能指定机器、目录和容量，此项留到实机验收，不新增调度器或修改 Fork。

同一浏览器的离线演示使用浏览器原生 [Web Locks](https://developer.mozilla.org/en-US/docs/Web/API/LockManager/request) 独占写操作，借助 [Broadcast Channel](https://developer.mozilla.org/en-US/docs/Web/API/Broadcast_Channel_API) 告知其他窗口动作。无需新增依赖、轮询或用本地存储抢锁。按产品和维护线统一限制开发、修复和发布，取代仅依赖发布中标志的判断。跨设备的正式裁决沿用[既定技术栈和许可](../architecture/technology.md)，用 [GORM 事务](https://gorm.io/docs/transactions.html) 与 [MySQL 8.4 行锁](https://dev.mysql.com/doc/refman/8.4/en/innodb-locking-reads.html)保护占用登记，不另建锁服务。

参考 [GitLab 的发布与环境部署记录](https://docs.gitlab.com/user/get_started/get_started_deploy_release/)，复用现有发布和项目更新逻辑、[Vue 3.5.48 的计算属性](https://vuejs.org/guide/essentials/computed.html)与 [Element Plus 2.14.10 的对话框](https://element-plus.org/en-US/component/dialog)（均为 MIT）。工作台补充现场问题和修复版本的关联、原项目操作与复测结论，移除所有现场问题到时自动解决的演示逻辑。不增加依赖，不接入外部发布平台。

参考 [GitLab 选择分支起点的方式](https://docs.gitlab.com/user/project/repository/branches/)，本原型仅从当前产品已发布的版本中选择起点。复用 [Vue 3.5.48](https://github.com/vuejs/core/releases/tag/v3.5.48) 的[原生下拉框绑定](https://vuejs.org/guide/essentials/forms.html)与 [Element Plus 2.14.10](https://github.com/element-plus/element-plus/releases/tag/2.14.10) 的表单对话框。两者均为 MIT，无需增加依赖。移除产品固定单一目标和按全产品最后一次发布推断更新目标的逻辑。维护线归属、四段编号和按项目选择是工作台的业务交互。本地演示不创建真实 Git 分支。

参考 [GitLab 的发布与部署划分](https://docs.gitlab.com/topics/release_your_application/)，在版本页区分产品发布与项目更新。沿用 Vue 3.5.48 的[多选绑定](https://vuejs.org/guide/essentials/forms)和 Element Plus 2.14.10 的[对话框](https://element-plus.org/en-US/component/dialog)（均为 MIT），复用已有选择、焦点和关闭行为。用独立版本记录替换从项目安装情况反推版本的只读列表，支持一个新版本尚未被任何项目采用。

[npm 的 SemVer](https://github.com/npm/node-semver) 用三段数字表示正式版本，[NuGet 规范化](https://learn.microsoft.com/en-us/nuget/concepts/package-versioning)会省略末位零。原型只从示例产品的目标维护线和既有记录展示建议号，移除三段自增逻辑。正式编号将由 Release 服务统一分配，工作台只显示其结果。

沿用[主仓技术选型](../architecture/technology.md)及 [LoopForge 的视觉约定](https://github.com/Tencent/LoopForge/blob/v0.4.6/design.md)。使用 [Vue 单文件组件](https://vuejs.org/api/sfc-spec.html)和 [Element Plus 对话框](https://element-plus.org/en-US/component/dialog)提供页面和键盘交互。使用 [Lucide Vue](https://lucide.dev/guide/vue/) 的线性图标，保留[来源与许可](https://github.com/lucide-icons/lucide/blob/main/LICENSE)。主题色只用于品牌、明确的状态和主要操作。

用 [vite-plugin-singlefile](https://github.com/richardtallent/vite-plugin-singlefile)（MIT）生成可直接打开的离线演示，使用 [Playwright](https://playwright.dev/docs/browsers)（Apache-2.0）在本机浏览器验证。依赖版本见工作台锁文件。示例任务和进度模拟与界面组件分开，接入真实业务接口时移除模拟逻辑。此次不创建业务服务或修改执行引擎。
