# TiyLoop

**TiyLoop 是面向中小软件团队的 AI 研发与交付管理平台。** 团队在同一个工作台提出需求、跟踪代码变更、部署版本、分发增量更新，并在客户现场验证修复效果。

一个平台管理多个产品，每个产品可以交付到多个项目。**TiyLoop 是用户和管理员的唯一入口。** 团队维护的 LoopForge 在后台统一执行 AI 任务。

## 一件事，一个入口

项目管理员选对项目，描述问题，点一次「开始处理」。系统从项目配置取得现场机器、当前版本和对应代码，自动安排调查、修复、评审、构建和复测。日常操作无需选择模型、编排流程或登录执行机器。

> **操作示例　平台 › 托管产品 › 示例项目 › 现场问题**
>
> **托管软件更新后无法启动**　已附 1 张截图
>
> **开始处理**　　▸ 更多设置

提交后，页面在原处显示「正在现场复现」等进展。如果系统无法确定哪台机器受影响，页面会保留已填内容，并提示「请选择出现问题的机器」。处理结束后，首屏显示简短结论，实际生效版本和复测经过在主动打开详情后查看。

要给产品增加功能，在「需求开发」写下想法，点「开始开发」。评审和测试通过后，点这项需求旁的「去发布」。要一起发布多项功能，就在「版本管理」勾选本次内容。发布后，点「更新项目」选择先用新版本的项目。

平台和各产品分别使用[四段版本号](docs/development/git-rules.md) `A.B.C.P`。前三段确定维护线，末段为补丁号。例如 `0.12.5.4` 的下一补丁是 `0.12.5.5`，新维护线 `0.12.6` 从 `0.12.6.0` 开始。把同一个包交给更多项目，版本号保持不变。

[试用工作台交互原型](docs/development/workbench-prototype.md) · 用本地示例体验需求开发、发版、项目更新和现场问题处理。

## 平台、产品、项目

同一个工作台提供三级视图。沿用 LoopForge 的图标栏、二级侧栏、主内容区和右侧详情抽屉。顶部显示当前位置并支持切换，左侧只展示当前范围的分类。团队在产品层管理托管软件的代码和版本，在项目层分别跟踪各现场的部署和使用情况。

| 层级 | 主要入口 | 用户最关心的事 |
| --- | --- | --- |
| 平台 | 总览、全部任务、产品、执行机器、AI 账号、存储、全局设置 | 哪些产品需要处理，哪些机器可用 |
| 产品 | 产品概览、需求开发、代码仓库、版本管理、交付项目、产品设置 | 哪些需求进入了哪个版本，影响哪些项目 |
| 项目 | 项目概览、现场机器、现场问题、部署与更新、项目设置 | 现场运行哪一版，问题是否解决 |

- **设置向下继承。** 平台提供默认值，产品和项目只填写差异。展开设置时能看到当前值及其来源。
- **任务向上汇总。** 同一任务在三级工作台都能找到。多个项目遇到同一缺陷时，可关联一次产品修复，各项目分别记录部署和复测结果。
- **每页突出一个主要动作。** 首屏显示对象、进度、结果和需要处理的阻塞。展开后提供少量常用设置。完整编号、提交、执行日志和诊断信息放在技术详情中。只有系统无法继续时才打扰用户。
- **使用用户熟悉的词。** 常用英文名称和术语可以直接使用。按钮写清动作和对象，例如「部署到测试环境」。

## 一套流程走到现场

新需求和现场问题共用一套流程。系统根据任务内容和项目策略选择适用步骤。新功能可直接进入分析设计，配置问题可在调整后直接复测。评审或测试发现缺陷时，带着具体反例退回修正。同一问题反复出现时暂停重试，说明卡在哪里。

```mermaid
flowchart TD
    A[提出需求或报告问题] --> B{需要现场调查吗}
    B -->|需要| C[采集信息并复现]
    B -->|无需| D[分析需求与设计方案]
    C --> D
    D -->|需要改代码| E[开发与提交]
    E --> F[独立评审与真实测试]
    F -->|发现问题| E
    F -->|通过| G[构建版本并生成更新包]
    G --> H[按项目策略部署]
    D -->|只需调整配置| I[应用配置]
    H --> J[核实生效版本并复测]
    I --> J
    J -->|仍可复现| D
    J -->|达到目标| K[记录结果并关闭任务]
```

研发采用需求分析、设计、开发、独立评审、测试五个角色。每次只给角色当前目标、适用规则、允许改动的范围和必要材料。交接缺项由工具指出具体位置和补交内容。评审与测试核对同一修正提交，按变更影响复用有效结果。人工推进流程不能改变失败的 CI 结论。

## 整体架构

**一个工作台，四个业务微服务，一套执行引擎。** 一个产品默认对应一个 LoopForge 研发项目。多个现场可以共享一次修复和构建，各自核对实际安装的版本与复测结果。

```mermaid
flowchart TD
    UI[TiyLoop 工作台] --> E[Caddy 统一入口]
    E --> C[Catalog 产品与项目]
    E --> T[Task 任务]
    E --> S[Site 现场]
    E --> V[Release 版本]
    S -->|调查与复测| T
    S -->|取得版本| V
    T -->|读取配置| C
    C -->|关联资源| L[内部 LoopForge]
    T -->|派发与回查| L
    L <-->|机器通信入口| R[研发、构建、现场 Runner]
    T -->|核实测试| B[Buildbot]
    V -->|指定提交构建| B
    V --> O[OCI 制品库与离线包]
```

| 服务 | 管理的业务结果 | 首次交付 |
| --- | --- | --- |
| Catalog | 平台、产品、项目、配置继承和执行资源关联 | R02 |
| Task | 需求与问题、完成条件、流程模板、运行关联、进度和验收 | R02 |
| Site | 现场机器、实际版本、调查、部署、回退和复测 | R04 |
| Release | 产品版本、构建关联、制品清单、离线包和增量更新 | R05 |

工作台采用 Vue 3、TypeScript、Vite 和 Element Plus。Go 服务使用 Gin、GORM 和 MySQL，通过 HTTP JSON 与 OpenAPI 协作，使用 SSE 接收进度。起步用 Docker Compose 在一台机器部署，各服务可独立部署到多台机器或 Docker 集群。一个开发 Agent 默认只修改一个服务。

用户在 TiyLoop 登录一次即可添加机器、提交需求、查看结果和排障。工作台只调用 TiyLoop 的业务接口。LoopForge 页面、原生管理 API、Buildbot 控制台和制品库管理入口均不对用户开放。

[服务与数据边界](docs/architecture/overview.md) · [技术选型](docs/architecture/technology.md) · [LoopForge 后台接入](docs/architecture/loopforge.md) · [工作台设计](docs/development/ui-design.md)

GitHub 只用于 TiyLoop 自身及其 Fork 的研发协作。本机构建、现场安装、运行、升级和回退均可独立完成。客户代码、现场数据和运行记录留在本地。外部模型的可用范围由项目配置决定。

## LoopForge Fork 的保留范围

**目标是维护一份能执行通用 Windows 工作流的精简 Fork。** 主仓固定 [腾讯 LoopForge v0.4.6](https://github.com/Tencent/LoopForge/releases/tag/v0.4.6) 作为 R01 验证起点，按需吸收上游更新。保留原生前端源码，部署时只开放 TiyLoop 工作台。

- **保留通用执行能力。** 包括 Windows 编译、路径与文件锁、进程树回收、机器绑定、本机 Codex 登录、原生交接工具、脚本和 Git 兼容，以及必要的服务端机器能力识别。
- **明确执行模式。** 受信任的 Windows 机器可选「本机直接运行」，如实显示隔离状态。可用 Git 工作树或独立检出分开任务，仍需隔离的任务交给具备对应能力的环境。
- **安装一次，自动运行。** [Windows Runner](docs/architecture/windows-runner.md) 使用一个安装包、一个机器身份。安装时经管理员授权，Runner Service 立即启动并开机自启。服务执行已授权的系统操作，无需逐步提权。用户登录后 Runner Desktop 自动启动，在用户会话中复用本机 Codex 登录和图形界面。
- **业务留在主仓。** 五角色定义、业务字段、设计判定、返工目标、项目策略、CI 适配和业务界面由 TiyLoop 维护。复用原生流程、接口和配置。只有能复现且必须由执行端解决的通用缺口才修改 Fork。
- **先验证复用，再开发。** 设计阶段联网核对成熟开源方案、版本和许可。接入后清除被替代的实现，保留有效的行为测试。安全能力优先使用基础设施，确需自研的严重例外逐项独立评审并由管理员批准。

## 现场 Runner

研发、构建和现场是同一类执行程序的三种用途。项目绑定现场机器后，LoopForge 可以直接调度它完成调查和复测。分析所需的 AI 可在研发侧运行，现场机器无需单独配置模型账号。

| 阶段 | 系统自动完成的工作 |
| --- | --- |
| 调查 | 核对实际版本、环境和配置，按问题采集日志、截图和复现参数 |
| 复现 | 按原操作步骤重现问题。例如，现场 Runner 使用相同的配置和参数启动托管软件，记录启动结果和错误信息 |
| 更新 | 按项目策略取得适用的增量包，安装并启动应用，核对实际加载版本。需要时按回退策略恢复 |
| 复测 | 在相同条件下再次执行，比较前后结果，回填原任务。若问题仍在，带着新证据继续调查 |

具备所需自动化接口时，后台采集和更新可无人值守。需要操作图形界面而桌面不可用时，工作台显示「等待桌面」，保留进度。机器离线、执行结果未知或缺少材料时，说明具体阻塞和下一步。恢复连接后先核对原任务，避免重复部署。只有现场复测达到目标，现场问题才能关闭。

## R01–R07 开发计划

以下是开发目标和验收标准。每一阶段交付一项可实际使用的能力，后续改动须保持已经跑通的流程可用。

| 阶段 | 交付目标 | 验收看什么 |
| --- | --- | --- |
| [**R01**](docs/acceptance/r01.md) | 用 LoopForge 打通 Windows 服务和桌面执行 | 安装授权后自动上线，重启、注销后仍可执行后台任务。验证脚本、系统操作、图形采集、取消和退出。真实 Codex 修改文件、测试、提交并回看结果 |
| [**R02**](docs/acceptance/r02.md) | 交付三级工作台、Catalog 和 Task | 只登录 TiyLoop 即可添加机器、提交真实需求、查看进度、阻塞和结果。无需复制凭据或执行命令，用户无法直达 LoopForge 页面与管理接口 |
| **R03** | 用五角色流程开发 TiyLoop | 以「指出重复完成条件的位置」为首单。实际完成设计、开发、独立评审、退回修正、复评、同一修正提交的 Buildbot 测试和独立终验 |
| **R04** | 为托管产品接入第一台现场 Runner | 选取一个真实的现场问题，远程采集信息、复现并修复。通过现有渠道部署修复版本，在同一台机器上按原步骤复测，保存修复前后的对照结果 |
| **R05** | 管理产品版本与增量更新 | 验证不同产品和维护线独立编号、首发保留末尾零、补丁按数值递增、正式版本不可改写。由已验收提交构建离线包，只传输更新所需的差异 |
| **R06** | 将单项目经验推广到多个现场 | 从工作台自动完成采集、修复、投放、版本核对和复测。逐项目查看结果，验证失败后的恢复和回退 |
| **R07** | 管理多机并行与运营情况 | 默认允许五路并行，可在界面调整上限。仅保留工作区不占执行名额。按三级范围查看排队时间、资源使用和交付结果 |

**界面验收的第一条标准**是普通项目管理员能独立完成日常任务，无需理解 Git、Runner、模型配置或 CI 的工作细节。

## 参与开发

先读[架构与执行边界](docs/architecture/overview.md)。开发任务遵循[协作规则](AGENTS.md)，界面设计与评审使用[工作台设计规则](docs/development/ui-design.md)。

<details>
<summary>MIT 许可及中文参考译文</summary>

版权所有 © 2026 TiyXR 和 TiyLoop 贡献者

特此免费授予任何获得本软件及相关文档文件（以下简称“软件”）副本的人不受限制地处置本软件的权利，包括但不限于使用、复制、修改、合并、出版、分发、再许可和销售本软件副本的权利，并允许获得本软件的人享有同样的权利，条件如下。

本软件的所有副本或实质性部分均须包含上述版权声明和本许可声明。

本软件按“原样”提供，不附带任何明示或默示的担保，包括但不限于对适销性、特定用途适用性和不侵权的担保。在任何情况下，对于因本软件、使用本软件或对本软件的其他处置而产生的或与之有关的任何索赔、损害或其他责任，无论其依据为合同、侵权或其他行为，作者或版权持有人均不承担责任。

许可条款以下列英文原文为准。

MIT License

Copyright (c) 2026 TiyXR and TiyLoop contributors

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.

</details>
