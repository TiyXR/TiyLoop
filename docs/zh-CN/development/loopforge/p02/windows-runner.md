# Windows 原生 Runner 移植与部署

[P02 计划](README.md) · [登录复用](codex-login.md) · [验收](acceptance.md) · [部署基线](../deployment.md) · [English](../../../../en/development/loopforge/p02/windows-runner.md)

**交付目标**为可在当前 Windows 用户会话中运行的 `agentflow-runner.exe` 和与它兼容的 Linux 平台。Windows x64 首版只声明已验证的 Codex 能力。保留 Linux 现有路径，命令行参数、网络协议、任务标识和事件尽量沿用上游。

## T01 结论与用户决定

腾讯 v0.4.6 基线的 Linux Runner 编译通过，Windows 构建在文件锁、链接和元数据处失败。选用 [Jian-debug 的 Windows 适配](https://github.com/Jian-debug/LoopForge/commit/b18ce22e06fb9378ab7750258f3da02d23e97f58)。该分支[整合了三个社区提案](https://github.com/Jian-debug/LoopForge/commit/ccdcfcc1081c57666f465ba3115ebf7bfa7010fb)并[跟进腾讯 v0.4.6](https://github.com/Jian-debug/LoopForge/commit/d0fb99949e408bc2c497d6c94864ac0aaf0176e1)。保留原 Fork、[许可](https://github.com/Jian-debug/LoopForge/blob/b18ce22e06fb9378ab7750258f3da02d23e97f58/LICENSE)及来源记录。

- 可行性试验使用 Go 1.26.12 临时映射同一组 50 个路径，Windows 和 Linux 的 amd64 Runner 均编译通过。只移植需要的进程、文件、锁、Gate 和登录持久化适配及其测试。保留现有任务事件协议，排除 Codeup、通用直接执行、额外脚本入口、安装器和社区工作流。
- 官方 MXC 的内置只读模式在探测中仍能读取工作区外的两个合成标记。使用[命名权限配置](https://learn.chatgpt.com/docs/permissions)限定最小系统路径和任务目录只读后，材料可读，外部标记和写入均被拒绝。实际 Runner 必须复验，禁止自动降级。
- T01 估算累计 85 小时，含一次修复复测与重审。超过原 10 人日上限后已暂停。用户批准按上述方案继续，上限调至 **11 人日（88 小时）**，T04 结束重估。18 项验收与真实调用授权范围保持原约定。

## T02–T03 联调记录

- T02 从同一 Fork 提交构建 Windows x64、Linux amd64 的 Runner 和 Gate 以及 Linux 平台。Windows 普通用户无法创建符号链接，当前无外部资产的 Codex 路径使用生成的配置目录。因权限不足跳过的符号链接子测仍需在后续核对。
- T03 复用工作台的个人机器入口、心跳、租约和运行记录。Windows 实机在麒麟平台完成绑定、停止、超时离线及同 ID 重连。只发现 Codex 时显示不可执行，不上报通用原生沙箱。直接调用终端或 Codex、提高并发和手动强制启用均被拒绝。正向派发只在合成环境验证至领取，禁止据此宣告真实运行成功。
- 此次联调在原 P01 镜像内只读挂载增量平台程序。重建容器后，现场 VFS 层的执行标签需要重新核验。对于同类麒麟环境，先确认无在途任务和数据库兼容性，用 [Compose 的 `--no-start`](https://docs.docker.com/reference/cli/docker/compose/up/) 创建容器。按现场审批流程逐个复核镜像内必要程序、健康探针及依赖的来源和摘要，再启动平台。勿停用健康检查或修改整机策略。若旧探针仍在等待，确认其退出后再恢复同一容器，避免反复重建。
- 以上均为阶段验证。T06 冻结双仓后，在同一交付候选上重验。现场记录留在本机。

## T04 无模型验证与投入复核

Windows 原生 Codex 0.179.0 使用官方 MXC 命名权限。在空登录条件下，含中文和空格的材料可读，外部标记、临时 HOME 和写入均被拒绝。材料摘要未变。无效权限配置会停止执行。未在缺少 MXC 组件的机器上验证。临时 App Server 线程只加载内置 Gate，拒绝无效和重复提交。受控取消通过本机测试平台回收进程树和临时 HOME。Windows 预检退出 0 仍以登录未核验终止任务。真实模型调用、最终制品上的跨机验证均待后续完成。

| 复核项 | 等效人时 |
| --- | ---: |
| T01–T04 设计、构建、平台联调与运行验证 | 9 + 5 + 11 + 14 = 39 |
| T05 本机登录、可信模型目录、正式执行接线、Gate 与同会话证据 | 14 |
| T06–T10 冻结、真实调用、异常及 Linux 回归、独立评审、汇总 | 9 + 4 + 13 + 5 + 2 = 33 |
| 预留一次后续修复复测和重审 | 8 |
| **累计预测** | **94** |

T04 后的预测超过原 88 小时上限，已在 T05 前暂停。用户批准继续，累计上限调至 **12 人日（96 小时）**。保留 18 项验收。这项历史上限已于 T07 第三轮后取消。以上按等效工程投入计算，审批和作业排队不计入。

T05 应在临时 HOME 清理前核对同会话的官方记录。[Codex 完成事件](https://github.com/openai/codex/blob/rust-v0.179.0/codex-rs/exec/src/exec_events.rs#L41-L53)含用量，[LoopForge 适配器](https://github.com/Tencent/LoopForge/blob/v0.4.6/internal/runtime/protocol.go#L249-L256)可能用请求模型填补空字段。必须识别[模型改道事件](https://github.com/openai/codex/blob/rust-v0.179.0/codex-rs/exec/src/event_processor_with_jsonl_output.rs#L675-L689)。遵循[第 11 项分层核验](codex-login.md)。缺少 CLI 当轮证据标为 BLOCKED，发现回退判 FAIL 并停派。

## T06 固定候选与现场复核

- 主仓 `eab2e62617f679fc7255d296cf4ac7900f875200` 固定 Fork `868662c042bbb64c631c5e87079080320a610ee2`。离线候选 `0.1.0.1` 的[平台镜像构建](https://github.com/TiyXR/LoopForge/actions/runs/51774736457/attempts/1)通过。Windows Runner 与 Gate 来自同一 Fork 提交的本机构建。核验提交及摘要后，仅更新麒麟平台容器，移除早期临时程序挂载。MySQL 镜像、容器和两条 P01 记录均保留。再次用 Compose 重建时显式指定本次 `LOOPFORGE_IMAGE`，核对隔离执行镜像与执行许可。
- 体验项目最初没有成员。按上游规则，将唯一的机主账号加入为普通项目成员，再将个人机共享给该项目。项目所有者与默认 LOOP 不变。Windows 任务仍限定机主本人。
- 3 秒加速心跳下出现一次探测成功后目录为空。旧心跳晚到可能引起该现象，尚未证实。使用默认 30 秒心跳，探测后再等一次心跳，核对机主界面和目录。若目录丢失或身份不符，停止本次派发，由机主重新核验。T08 使用相同机器和 3 秒心跳复测，探测后立即读取及约 32 秒后再查，9 个模型和 6 档均保留。本次未复现，仍不能排除偶发时序问题。
- T06 后累计估算 64 小时，含 T05 和 T06 已用的 2 小时修复及复测预留。T07–T10 预计 24 小时，剩余预留 6 小时，总估算 94 小时。上限与验收项不变。

## T07–T10 候选与投入

- 主仓 `92ad8f2` 固定 Fork `d7aa4a5f`，对应 [Linux 构建](https://github.com/TiyXR/LoopForge/actions/runs/51782510907) 和离线包 `0.1.0.3`。双目标 5 个程序在固定前后摘要一致。Windows 49 项顶层用例各 3 次通过。
- 官方 CLI 0.179.0 在空登录、中文路径、固定回环响应下，配合同版 Gate 验证了从实际 JSONL 到解析器的完整路径。仅在 Windows 实际任务中[直接提供 Gate](https://github.com/openai/codex/blob/rust-v0.179.0/codex-rs/core/tests/suite/code_mode.rs#L1189-L1229)。按 ID 核对包装、读取和 Gate，仍要求通过完整材料及最终答案比对。仅兼容实测的 PowerShell 7 提示，以现有 [x/text](https://github.com/golang/text/blob/v0.44.0/encoding/simplifiedchinese/gbk.go) 校对本轮 HOME。其他本地化或工具形态可能被拒绝。
- 前三轮结束后累计预计 75–76 人时。T08–T10 按原计划需 20 人时，另一次同规模修复复测预计 4 人时，合计 99–100 人时。按当时的 96 人时上限在第四轮修复前暂停。用户随后明确取消 P02 工时硬上限，保留全部 18 项验收与工时报告，恢复开发。
- 第四轮主仓 `1fbf77d`、Fork `24769fd6`、[Linux 构建](https://github.com/TiyXR/LoopForge/actions/runs/51785962209)和离线包 `0.1.0.4` 同源。Windows 49 项各 3 次通过。机主再探测后同机清理完成，临时 HOME、监听和执行进程消失，原登录一致。等待脚本收到领取、完成、清理通知后复核同一任务。此记录不替代 P04。
- 第四轮增加约 4–6 等效人时，包括官方接口调查、诊断改动、评审、回归、事件等待、角色版本修正和部署实测。累计约 79–82，后续 T08–T10 仍估 20，另计归属取证缺口。

### 最终候选与回归

- 第五轮主仓 `bdd1609` 和 Fork `b9d34b99` 固定了 [Linux 构建](https://github.com/TiyXR/LoopForge/actions/runs/51796054327)和离线包 `0.1.0.5`。Go 1.26.12 两次构建的五件制品摘要一致。Windows x64 的 Runner 和 Gate 单独核验与交付。Linux 包不含 Windows 程序。
- Windows 52 项连续三轮通过。麒麟 10 个用例通过，其中 2 项首次因测试目录缺 Gate 失败，指定同一构建的 Gate 后原样复测通过。两轮无模型脚本、人工审批、产物下载及平台离线重启后留存均通过。验证结束时保留绑定，Windows Runner 和临时隧道已停，麒麟平台及数据库保持运行。
- 工作台专项 34/34。全量网页测试 742 项中 740 通过、1 失败、1 跳过。`flow-designer.test.mjs` 的抽屉关闭与画布定位时序问题已用上游基线的视口函数复现。条件路由集成测试未启用专用服务。这两项不在 P02 范围内，全量测试仍未通过。
- 第四轮后上游调查和一次性 Rust 验证约 4–6 等效人时，累计 83–88。第五轮分层核验和现场复测约 7–10，累计 90–98。T08 约 11–13，累计 101–111。T09 独立复核约 3–4，T10 汇总约 2，合计约 **106–117 等效人时**。本阶段剩余为零。相对 T04 的 94 人时预测，增加主要来自真实调用取证、方案调整及同版复测。估算含修复迭代，不作为计费时间。

## T01 先回答能否移植

调研基线为腾讯 [v0.4.6](https://github.com/Tencent/LoopForge/releases/tag/v0.4.6) 对应的团队 Fork `db16a44aef68706d9d7555306a5f1e723ecbcdca`。从 `cmd/agentflow-runner` 静态追踪项目内部依赖约 293 个非测试 Go 文件，约 6.6 万行。21 个文件命中平台相关符号或缺少 Windows 实现，扩大到 Shell、路径和权限后约 64 个文件需要检查。此为排查范围，实际差异以编译和运行结果为准。

1. 锁定双仓提交，复查[上游构建目标](https://github.com/Tencent/LoopForge/blob/v0.4.6/scripts/build-binaries.sh#L60-L63)和 [Go 依赖](https://github.com/Tencent/LoopForge/blob/v0.4.6/go.mod)。按[设计规则](../../../agents/service-scope.md)联网核对上游是否已有移植、相关库版本、维护、许可及限制。记录采用或放弃的依据、最小修改位置、替换清单和复测项。
2. 在现有检出内用匹配 `go.mod` 的工具链分别构建 `./cmd/agentflow-runner` 的 `windows/amd64` 和 `linux/amd64`。保留目标、依赖、原始错误及复现命令。根据编译器输出区分编译阻塞、运行语义差异和可延后能力。缺工具链记 `BLOCKED`。
3. 在真实 Windows 上检查二进制启动条件、用户身份、CLI 发现、沙箱可用性、取消与本地连接。首轮未生成可执行文件时，记录阻断和独立探测结果，T02 补验。不得将跨编译成功当成 Windows 实测。
4. 估算可行性、实现、集成、验收和修复的累计人日，列假设与风险。T04 结束重估。各阶段及每次修复复测后报告本次、累计和剩余等效人时，注明偏差原因。工时增加不触发暂停。未获决定不改变路线或删减验收。

| 累计范围 | 讨论估算 | 处理 |
| --- | --- | --- |
| 可行性验证 | 1–2 人日 | 包含在最小版内 |
| 单用户 Codex 最小版 | 6–10 人日 | 早期估算，按最新阶段报告更新 |
| 日常 Git 开发工作区 | 15–25 人日 | 后续另评 |
| 多 CLI、终端等完整支持 | 35–60 人日 | 未批准开发 |

估算按一名熟悉 Go 和 Windows 的工程师配合 AI 计算，区间不相加。多人并行时累计各自投入。

## 最小修改范围

按依赖顺序先处理编译边界，再验证行为。仅用 `runtime.GOOS` 分支仍会让编译器检查同文件的 Unix 字段。优先将平台实现放入 `_windows.go` 和对应的受约束文件，共用逻辑只保留一份。

- 检查 [进程组和取消](https://github.com/Tencent/LoopForge/blob/v0.4.6/internal/runner/exec.go#L623-L658)。当前 Windows 分支只结束直接子进程。验收必须覆盖孙进程和正常退出。
- 检查[文件变化判定](https://github.com/Tencent/LoopForge/blob/v0.4.6/internal/runtime/workspace_artifacts.go#L103-L112)、锁及路径语义。基线只有 Linux 与 macOS 的 `artifactChangeTime` 实现。验证执行期间文件变更仍能被识别。
- 将[依赖 Unix 的终端](https://github.com/Tencent/LoopForge/blob/v0.4.6/internal/runtime/workspace_terminal.go#L1-L19)等首版不支持的功能留在现有平台。Windows 要明确报告不可用，禁止空实现返回成功。

| 位置 | 复用与差异 | 通过边界 |
| --- | --- | --- |
| 构建与分发 | 复用现有构建脚本和本地交付清单。[下载接口](https://github.com/Tencent/LoopForge/blob/v0.4.6/internal/httpapi/runner_binary.go#L93-L115)当前仅识别 Linux、macOS。首版可直接随包交付 EXE | 校验平台、CPU、提交和摘要。若提供平台下载，只分发审核过的 Windows 制品 |
| 机器与调度 | 复用[机器协议](https://github.com/Tencent/LoopForge/blob/v0.4.6/internal/httpapi/runners.go#L66-L80)。同步检查[驱动解析](https://github.com/Tencent/LoopForge/blob/v0.4.6/internal/domain/assets.go#L295-L309)、[能力判断](https://github.com/Tencent/LoopForge/blob/v0.4.6/internal/domain/runner.go#L125-L134)及[工作流启动](https://github.com/Tencent/LoopForge/blob/v0.4.6/internal/engine/run_start.go#L216-L222) | 仅向通过探测的 Windows 个人机器派发受支持的 Codex 节点。旧版本或能力未知时拒绝。禁止将 Windows 伪报为 Linux 或通用原生沙箱 |
| 进程与文件 | 平台差异放在 Go 平台文件中。优先复用已有 [x/sys/windows](https://pkg.go.dev/golang.org/x/sys/windows) 与 [Job Objects](https://learn.microsoft.com/en-us/windows/win32/procthread/job-objects)。文件锁评估 [gofrs/flock](https://pkg.go.dev/github.com/gofrs/flock) | 验证参数、退出码、进程树回收、文件占用、原子替换与跨进程互斥。核实 [Runner 登录锁](https://github.com/Tencent/LoopForge/blob/v0.4.6/internal/runtime/runner_login_manager.go#L260-L272) 的冲突与取消语义 |
| 命令与隔离 | 使用 [Codex 官方 Windows 沙箱](https://developers.openai.com/codex/windows/)。把实际生效的只读配置列入预检。核对[原有沙箱参数处理](https://github.com/Tencent/LoopForge/blob/v0.4.6/internal/runtime/provider_codex.go#L45-L57) | 现有外层隔离驱动会放宽内部 Codex 沙箱。Windows 路径禁止照搬。Job Objects 只处理生命周期。通用脚本、终端和浏览器未获隔离能力时不可派发 |

LoopForge 的[主许可为 MIT](https://github.com/Tencent/LoopForge/blob/v0.4.6/LICENSE)，第三方项按各自许可。优先检查已依赖的 `x/sys v0.50.0`，备选 `gofrs/flock v0.13.2`，两者均为 BSD-3-Clause。T01 复核后再决定是否引入依赖。替换时清理失效的旧入口、配置与测试，保留其他平台仍使用的实现。严重安全缺口走[逐项例外审批](../../../agents/service-scope.md)，不得自行开发放行机制。

## 安装、运行与回退

1. **制品。** 在 [Fork 任务分支](../fork.md)完成必要变更并独立评审。冻结同一 Fork 提交的 Linux 平台、Linux 对照 Runner、Windows EXE，记录主仓 gitlink、镜像与文件摘要。沿用 [GHCR + regctl](../p01/delivery-options.md) 的研发制品和离线交付边界，Windows 制品需单独核验，禁止改写已验收 P01 包。现场使用本机已安装的官方 Codex。
2. **连接。** 复用 `$HOME/tiyloop/dev` 的平台与数据库。通过现有 SSH 本地转发将 Windows 回环 `127.0.0.1:18090` 连接到麒麟同端口。验证就绪后，个人用户在执行机器页获取绑定码，Runner 主动连接平台。绑定码只用于绑定机器，Codex 通过 Windows 自身网络访问模型。不得开放数据库或 Docker 套接字。临时隧道断开按机器离线处理。
3. **工作区。** 首轮在用户会话中手动启动，关闭自动升级。程序、Runner 状态、每轮任务目录、登录来源分开管理。复用项目内受忽略的增量目录，覆盖空格和中文路径。不得复制工程、挂载客户仓库或把整个 Codex 用户目录当任务目录。
4. **观察。** 机器页检查版本、在线状态、CLI 和认证方式。Runner 通过 `/runners/*` 注册、心跳、领取任务、开始、续租、回传事件及完成，读取控制请求。运行页按 Run ID 对照节点、Runner 任务和终态。失联先查原任务与进程，状态不明时禁止重复派发。
5. **回退。** 停止新派发，确认在途任务和进程结束，解除该机器绑定，停止本次 Runner，保留平台数据、个人登录与脱敏记录。平台变动按[部署方案](../deployment.md)核验数据库兼容性及上一已验包。复查 Linux 无模型流程。

交互终端可后续评估 [Go-Pty](https://github.com/aymanbagabas/go-pty) 与 [ConPTY](https://learn.microsoft.com/en-us/windows/console/pseudoconsoles)。浏览器、多 CLI、Windows Docker、自动升级、VS 与 Unreal Engine 构建均不纳入首版。
