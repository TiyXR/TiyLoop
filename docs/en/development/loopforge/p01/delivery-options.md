# Incremental downloads and offline packaging with GHCR + regctl

[P01 tasks](README.md) · [Delivery and deployment](../deployment.md) · [简体中文](../../../../zh-CN/development/loopforge/p01/delivery-options.md)

**P01 uses GHCR and `regctl v0.12.0`.** Follow the [Windows packaging instructions](../../../../../tools/delivery/README.md). Use the same full parent commit and candidate manifest digest for both steps, including when rebuilding older versions. Record the measured reuse for each candidate. If frequent changes to large layers limit reuse, compare `desync` on the same inputs. Avoid parallel online stores and custom download protocols, delta algorithms or verification mechanisms.

## One online collection, multiple version manifests

1. **Build environment.** Publish only distributable TiyLoop content. Each version and target architecture has a small manifest referencing a pinned fork image, MySQL, installation scripts, migrations, licenses and sample settings. Use platform-specific digests and sizes and retain both commits and build provenance. Assemble complete packages locally. Avoid long-lived copies of the same large files in Actions, Releases and an image registry.
2. **Connected packaging workstation.** The operator selects `A.B.C.P` and a Linux architecture on Windows. Check a shared cache against the manifest and download missing content only. Cold, invalidated or evicted entries require retrieval. Allow any previous version to jump to the target without sequential patches. Once the cache is populated, the workstation should be able to assemble the selected version offline.
3. **Delivery media.** Carry only complete installation material for the selected architecture and its checksum list. Prefer direct output to the medium or handoff directory. Avoid simultaneous intermediate TARs, outer ZIPs and extra extracted copies. A clean site with prerequisite host tools requires neither a previous release nor the downloader cache.
4. **Local site.** Check package digest, image IDs, tags and architecture before following the [deployment plan](../deployment.md). The site never uses GitHub, GHCR or a download service. Managed product code, artifacts and customer data stay local.

Count one copy per content digest. Versions share identical content, while new material and manifests still consume space. Retaining old versions requires their unique content. Physical replication inside a storage provider is outside this guarantee. Before reclaiming space, check references from every retained version and rollback target. Never remove shared data by deleting entire version directories.

## Comparison

| Option | Available capability | Implications for P01 |
| --- | --- | --- |
| [regctl v0.12.0](https://github.com/regclient/regclient/releases/tag/v0.12.0) · Apache-2.0 | [Windows x64 build](https://github.com/regclient/regclient/blob/v0.12.0/Makefile#L18). [Image copy](https://regclient.org/cli/regctl/image/copy/) skips layers already present and supports local OCI directories. [Export](https://regclient.org/cli/regctl/image/export/) can specify the Docker load name | **Preferred.** Reuse image layers. A version manifest pairs the selected images with installation materials. Verify actual Windows to Kylin Rootless Docker compatibility |
| [Hauler v2.2.0](https://github.com/hauler-dev/hauler/releases/tag/v2.2.0) · Apache-2.0 | Windows, manifest sync, offline images and files with [cached content](https://github.com/hauler-dev/hauler/blob/v2.2.0/pkg/content/oci.go#L620-L675) | Closest integrated offline tool. This release marks [Docker TAR extraction and platform selection](https://github.com/hauler-dev/hauler/blob/v2.2.0/README.md#L87-L110) experimental. Check temporary space and avoid exporting a whole multi-version cache |
| [desync v1.3.1](https://github.com/folbricht/desync/blob/v1.3.1/README.md) · BSD-3-Clause | Split files into reusable chunks. Store indexes and new chunks per version. Reconstruct using older files or a local cache | Useful for changes inside large files. Compressed data may offer little reuse. Windows supports a command subset. The [OCI backend](https://github.com/folbricht/desync/blob/v1.3.1/docs/stores-oci.md#L40-L60) uses one tag per chunk and two requests per read. Consider static or object storage for this option |
| [ORAS](https://oras.land/docs/commands/oras_cp/) and [Skopeo](https://github.com/podman-container-tools/skopeo/blob/main/docs/skopeo-copy.1.md) | ORAS copies OCI artifacts and local layouts. Skopeo supports multiple image transports and shared blob directories | Alternatives. If one client handles Docker-compatible export and file extraction, avoid adding several tools to the first trial |
| [Zarf](https://www.docs.zarf.dev/tutorials/9-package-create-differential) and [Qt Installer Framework](https://doc.qt.io/qtinstallerframework/ifw-use-cases-cli.html) | Zarf can produce a differential package against a prior package. Qt `create-offline` selects components from an online repository | Good fits for known baselines and desktop installers respectively. The current priority is Docker layer reuse and installation without an existing version |

## Validating the selected approach

Use the development-side [GHCR registry](https://docs.github.com/en/packages/working-with-a-github-packages-registry/working-with-the-container-registry) for reusable content. Keep image layers separate. Store installation materials as component artifacts where supported. Check registry artifact support and retention policies first. Avoid putting a whole compressed package into a single layer.

- Resolve the version manifest and target platform digests. Use `regctl image copy` with a shared [`ocidir://` cache](https://regclient.org/usage/) and retain explicit references for versions to keep. Check whether [`regctl artifact get`](https://regclient.org/cli/regctl/artifact/get/) can retrieve ordinary files correctly from the populated cache.
- Export platform and MySQL TARs separately from local content with load names matching Compose. Upstream has a [local OCI export test](https://github.com/regclient/regclient/blob/v0.12.0/cmd/regctl/image_test.go#L236-L263). Verify actual loading, startup and offline operation on the target. No image client has passed P01 yet.
- Changing one file can require downloading an entire changed layer. Check build layer stability first. Compare full download size and missing bytes before considering chunking. Measure interrupted transfer resumption, layer reuse and reuse within files separately.

## Small comparative trial

Record the results with T01 selection evidence and T04 packaging verification using the [17 acceptance checks](acceptance.md). These scenarios await testing and introduce no new stage numbers.

| Operation | Expected results and observations |
| --- | --- |
| Build A from a cold cache and repeat A | Capture initial download bytes. Metadata requests are acceptable on repeat. Valid unchanged payloads should not transfer again |
| Change only installation files from A to B and only the app layer from B to C | Compare target digests and actual transfers. Reuse unchanged MySQL and base layers. Measure new unique online bytes, cache growth and peak disk |
| Jump from A to C, then select A again | Skip B. Exclude unrelated cached versions from the output. Retained older versions must remain reproducible. Measure output and temporary peak sizes |
| Interrupt transfer, omit content or corrupt a cached object | Block incomplete delivery. Use existing tools to recheck, recover or fail clearly. Record retry bytes. Test missing and corrupt content separately |
| Assemble and install offline | Disconnect after cache population and export. Carry only the result. Check architecture, commits, images and files against P01-04, 16 and 17 |

Report unique online content, workstation transfer bytes, cache and packaging peaks, full site package size and runtime usage separately. Incremental downloads alone do not shrink the complete content needed at a clean site.
