# P01 offline package / P01 离线制包

[Delivery plan](../../docs/en/development/loopforge/p01/delivery-options.md) · [交付方案](../../docs/zh-CN/development/loopforge/p01/delivery-options.md) · [Offline installation / 离线安装](INSTALL.md)

From the TiyLoop repository root on Windows, use Python 3.11+, Git with `--no-lazy-fetch` and the verified [regctl v0.12.0](https://github.com/regclient/regclient/releases/tag/v0.12.0) executable. Configure read access to private `ghcr.io/tiyxr/loopforge-p01` through regctl and the local credential helper before fetching. Keep helper settings and `REGCTL_CONFIG` outside Git and the package.

在 Windows 的 TiyLoop 仓库根目录运行。使用 Python 3.11 及以上版本、支持 `--no-lazy-fetch` 的 Git 和已核验的 regctl v0.12.0。下载前通过 regctl 和本机凭据助手配置私有仓库 `ghcr.io/tiyxr/loopforge-p01` 的读取权限。助手配置和 `REGCTL_CONFIG` 指向的文件均不得进入 Git 或交付包。

Use the exact **candidate manifest** digest from the successful Fork workflow summary. The four-part version is assigned locally. This example pins a development candidate to the current TiyLoop commit for both commands.

从 Fork 成功作业的摘要复制**候选清单**的完整摘要。四段版本号在制包时指定。示例将开发候选的下载和导出固定到同一个 TiyLoop 提交。

```powershell
$candidate = Read-Host 'Candidate manifest digest (sha256:...)'
$python = Read-Host 'Path to Python 3.11+ executable'
$regctl = Read-Host 'Path to regctl.exe'
$parent = git --no-lazy-fetch rev-parse HEAD
if ($LASTEXITCODE) { throw 'Cannot resolve TiyLoop HEAD' }
$common = @('--version', '0.1.0.0', '--candidate', $candidate, '--parent', $parent,
            '--cache', 'artifacts/oci', '--regctl', $regctl)
& $python tools/delivery/p01.py fetch @common
if ($LASTEXITCODE) { throw 'Fetch failed' }

# Disconnect here. 此时可断网。
& $python tools/delivery/p01.py export @common --output 'artifacts/delivery/0.1.0.0'
if ($LASTEXITCODE) { throw 'Export failed' }
```

The default package contains six files. For a managed Kylin host, add `--kylin` to the `export` command only. It includes the unchanged Python block from `scripts/configure.sh` in `install.tar` as a seventh file, `configure.py`, for local review. It records `install_mode` as `kylin` in `version.json` and checksums the file. The selected parent must include the Kylin instructions.

默认包有六个文件。受控麒麟现场仅在 `export` 命令中加 `--kylin`。制包时从 `install.tar` 中的 `scripts/configure.sh` 原样提取 Python 段，作为第七个文件 `configure.py` 交现场审核。`version.json` 记录 `install_mode` 为 `kylin`，文件纳入校验。所选主仓库提交必须含麒麟安装说明。

To rebuild an earlier package, reuse its `version.json` values for `--version`, `--candidate` and `--parent`, match the installation mode and choose a new output directory. Each command defaults to its current `HEAD` if `--parent` is omitted. The full 40-character TiyLoop commit, matching LoopForge gitlink and committed `tools/delivery/INSTALL.md` must be available locally. No checkout is needed.

复建旧包时，将旧 `version.json` 中的 `version`、`candidate` 和 `parent` 分别传给 `--version`、`--candidate` 和 `--parent`，沿用原安装方式并选择新的输出目录。省略 `--parent` 时，每条命令默认读取当时的 `HEAD`。主仓库的 40 位完整提交、匹配构建的 LoopForge gitlink 和该提交中的 `tools/delivery/INSTALL.md` 都必须在本地可读。无需切换检出。

Use a dedicated OCI cache across versions. Run one writer at a time. `fetch` copies by digest and retries missing content with `--force-recursive`. `export` uses local references only. It publishes a new directory once all files are ready and prints the SHA-256 of `SHA256SUMS`. Record that digest separately and hand over only the completed directory. If a check fails, stop delivery. Retry `fetch` for missing content. A corrupt blob may require repair by the cache maintainer.

各版本共用专属 OCI 缓存，同一时间只允许一个写入者。`fetch` 按摘要复制，使用 `--force-recursive` 补齐缺失内容。`export` 仅访问本地引用，文件全部生成后才交付新目录，并打印 `SHA256SUMS` 的 SHA-256。单独记录该摘要，只移交完整的成品目录。检查失败时停止交付。缺失内容可重试 `fetch`，损坏的内容可能需要缓存维护人员修复。
