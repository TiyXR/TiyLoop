# GHCR + regctl 增量下载与离线制包

[P01 任务](README.md) · [交付与部署](../deployment.md) · [English](../../../../en/development/loopforge/p01/delivery-options.md)

**P01 采用 GHCR 和 `regctl v0.12.0`。** 见 [Windows 制包说明](../../../../../tools/delivery/README.md)。下载和导出使用相同的主仓完整提交号与候选清单摘要，重制旧版也按原记录指定这两项。逐个候选记录实际复用量。若实测表明大层经常变化、按层复用收益低，再用相同输入比较 `desync`。不并建两套在线存储，不自行实现下载协议、差分算法或校验机制。

## 一份在线内容，多份版本清单

1. **构建端**只发布 TiyLoop 可公开的内容。每个版本和目标架构有一份小清单，引用固定的 Fork 镜像、MySQL、安装脚本、迁移、许可及配置样例。使用架构对应的内容摘要和大小，保留两仓提交与构建记录。完整包只在本地生成。不要同时在 Actions、Release 和镜像库长期保存同一批大文件。
2. **联网制包机**由交付人员操作。在 Windows 上选择 `A.B.C.P` 和目标 Linux 架构，按清单检查共享缓存，仅下载缺失内容。首次、缓存失效或清理后需重新获取缺项。允许从任一旧版跳到目标版本，不要求逐版应用补丁。制包机可先补齐缓存，再断网生成指定版本。
3. **交付介质**只带所选架构的完整安装材料和校验清单。优先直接输出到指定介质或交付目录，避免同时生成中间 TAR、外层 ZIP 和多份解压副本。整包能在具备必要宿主工具的空白环境安装，无需现场旧版或下载器缓存。
4. **本地现场**核对包摘要、镜像 ID、标签和架构后，按[部署方案](../deployment.md)加载。现场不访问 GitHub、GHCR 或下载服务。受管产品的代码、制品和客户资料仍只在本地管理。

“一份”按内容摘要计算。同一摘要供多个版本引用，变更内容和版本清单仍需占用空间。保留历史版本就必须保留它们独有的内容。实际存储商的物理副本数量不在此保证内。清理前先核对所有保留版本和回退目标的引用，禁止逐版本目录整批删除共享数据。

## 方案比较

| 方案 | 可复用的成熟能力 | 对 P01 的取舍 |
| --- | --- | --- |
| [regctl v0.12.0](https://github.com/regclient/regclient/releases/tag/v0.12.0) · Apache-2.0 | 有 [Windows x64 构建](https://github.com/regclient/regclient/blob/v0.12.0/Makefile#L18)。[复制镜像](https://regclient.org/cli/regctl/image/copy/)会跳过目标已有层，可落到本地 OCI 目录。[导出](https://regclient.org/cli/regctl/image/export/)能指定 Docker 加载名 | **首选**。镜像可直接按层复用。需有版本清单把所选的镜像与安装材料配对。需验证 Windows 到麒麟 Rootless Docker 的实际兼容性 |
| [Hauler v2.2.0](https://github.com/hauler-dev/hauler/releases/tag/v2.2.0) · Apache-2.0 | 支持 Windows、清单同步、镜像与普通文件的离线交付，具备[内容缓存](https://github.com/hauler-dev/hauler/blob/v2.2.0/pkg/content/oci.go#L620-L675) | 最接近一体化离线工具。该版仍将[按平台导出 Docker 镜像 TAR](https://github.com/hauler-dev/hauler/blob/v2.2.0/README.md#L87-L110)列为实验性。需防止把多版本缓存整体导出并核对临时磁盘开销 |
| [desync v1.3.1](https://github.com/folbricht/desync/blob/v1.3.1/README.md) · BSD-3-Clause | 把文件切成可复用数据块，每个版本仅保存索引和新增块。可用旧文件或本地缓存拼出目标文件 | 适合大文件内部变化。已压缩数据复用率可能很低。Windows 只支持部分命令。[OCI 后端](https://github.com/folbricht/desync/blob/v1.3.1/docs/stores-oci.md#L40-L60)每块一个标签，每次读块需两次请求，适合另评静态文件或对象存储 |
| [ORAS](https://oras.land/docs/commands/oras_cp/) 与 [Skopeo](https://github.com/podman-container-tools/skopeo/blob/main/docs/skopeo-copy.1.md) | 前者能复制 OCI 制品和本地布局，后者支持多种镜像传输与共享内容目录 | 可作替代工具。若一个客户端已能导出 Docker 兼容镜像并取出文件，首轮无需叠加多个工具 |
| [Zarf](https://www.docs.zarf.dev/tutorials/9-package-create-differential) 与 [Qt Installer Framework](https://doc.qt.io/qtinstallerframework/ifw-use-cases-cli.html) | Zarf 可按已有包制作差异包。Qt 的 `create-offline` 可从在线仓库选组件制包 | 前者偏向基于已知版本差异交付，后者适合桌面安装器。当前优先解决 Docker 镜像去重与无旧版现场安装 |

## 首选方案如何验证

研发侧用 [GHCR 的 OCI 仓库](https://docs.github.com/en/packages/working-with-a-github-packages-registry/working-with-the-container-registry)保存可复用内容。镜像保持分层，安装材料可按组件保存为 OCI 制品。先确认所选仓库支持所需制品形式和保留策略。避免把一个大压缩包作为唯一的层。

- 按版本和架构解析清单，固定对应平台的镜像摘要。先用 `regctl image copy` 同步到共用的 [`ocidir://` 缓存](https://regclient.org/usage/)，给需保留的版本保留明确引用。核对普通文件能否在已有缓存上通过 [`regctl artifact get`](https://regclient.org/cli/regctl/artifact/get/) 正确取出。
- 从本地缓存按名称导出平台和 MySQL 各自的 TAR，保证导入标签匹配 Compose。上游已有[从本地 OCI 目录导出的测试](https://github.com/regclient/regclient/blob/v0.12.0/cmd/regctl/image_test.go#L236-L263)。仍需在真实目标验证加载、启动和强制离线，不假定任何镜像客户端已通过 P01。
- 若只改一个文件导致整个镜像层变化，仍可能下载整个变化层。先检查构建分层是否稳定。以完整下载量和实际缺失量判断是否值得引入分块方案。断点续传、按层复用和按文件内部块复用要分别测量。

## 小规模对照试验

纳入 T01 选型依据与 T04 制包验证，沿用 [17 项验收](acceptance.md)的记录方式。下面是待测场景，不新增阶段编号。

| 操作 | 预期及记录 |
| --- | --- |
| 空缓存制作 A 版，再次制作 A 版 | 首次记录完整下载字节数。第二次允许读取清单等元数据，未变化的有效内容无需重传 |
| A → B 只改安装文件，B → C 只改应用层 | 核对目标摘要集合与实际下载，未变的 MySQL 和基础层无需重复下载。记录线上新增唯一字节数、缓存增量与峰值空间 |
| 从 A 直接制作 C，再选回 A | 不经过 B，缓存中的其他版本不得混入成品。保留的旧版本仍能重建。记录输出容量及临时文件峰值 |
| 中断、缺块或缓存损坏 | 不得把不完整包交付。已有工具复查、补齐或明确失败，记录重试字节数。缺失与损坏分开验证 |
| 断网制包并安装 | 缓存完整后断网导出。仅携带成品，核对目标架构、提交、镜像和文件，复核 P01-04、16、17 |

分别报告在线唯一内容、制包机下载流量、缓存与制包峰值、现场完整安装包和运行占用。增量下载本身不缩小空白现场所需的完整内容。
