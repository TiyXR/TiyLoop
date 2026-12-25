# TiyLoop

**English** · [简体中文](README.zh-CN.md)

TiyLoop is a self-hosted AI software delivery platform for small and midsize teams. Follow a customer report or a planned feature through development, independent review, real builds and release approval to the version actually running at each site.

**P01, [P02](docs/en/development/loopforge/p02/acceptance.md) and [P03](docs/en/development/loopforge/p03/acceptance.md) passed. [P04](docs/en/development/loopforge/p04/README.md) is pending.** Five roles ran from the Kylin workbench on a personal Windows Runner using the local ChatGPT sign-in. The parent pins `integrations/loopforge` to the [team fork](https://github.com/TiyXR/LoopForge/tree/codex/tiyloop). Use the [delivery tools](tools/delivery/README.md) to fetch a candidate and export an offline package. [P01 acceptance](docs/en/development/loopforge/p01/acceptance.md) covers installation and independent operation. P01 used the upstream interface.

**GitHub is for TiyLoop development only.** Deliver a versioned offline package. Local teams install, operate, update and roll back the platform and manage products without GitHub or GHCR. Model connectivity is a separate choice.

**First real change.** After P01–P05 pass, use P10 for a small TiyLoop change. Verify P06–P09 separately for wider use. See [design decisions, code quality and security exceptions](docs/en/agents/service-scope.md).

| Start here | Decision |
| --- | --- |
| [Product and workflows](docs/en/overview/product.md) | Which decisions belong to maintainers and customers? |
| [Architecture](docs/en/development/loopforge/README.md) | Which responsibilities belong to TiyLoop, LoopForge, Git and CI? |
| [Fork and interface](docs/en/development/loopforge/fork.md) | How will the parent pin a revision and take upstream fixes? |
| [Deployment](docs/en/development/loopforge/deployment.md) | Where will the platform, Codex and native Windows builds run? |
| [P01 implementation plan](docs/en/development/loopforge/p01/README.md) · [17 checks](docs/en/development/loopforge/p01/acceptance.md) | How do we turn our fork into a working local deployment and prove independence from GitHub? |
| [P02 technical plan](docs/en/development/loopforge/p02/README.md) · [18 checks](docs/en/development/loopforge/p02/acceptance.md) | How will a native Windows Runner reuse a local Codex sign-in? |
| [P03 plan](docs/en/development/loopforge/p03/README.md) · [24 checks](docs/en/development/loopforge/p03/acceptance.md) | How will five agents collaborate and keep development blocked when a design is invalid? |
| [P04 plan](docs/en/development/loopforge/p04/README.md) · [24 checks](docs/en/development/loopforge/p04/acceptance.md) | How will agents stay focused, detect drift and verify corrections? |
| [P01–P10](docs/en/development/loopforge/acceptance.md) | What must pass before using this platform to develop TiyLoop? |

[All design documents](docs/en/README.md) · [Contributor rules](AGENTS.md)

<details>
<summary>MIT license</summary>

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
