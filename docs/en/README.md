# TiyLoop design documents

[Home](../../README.md) · [简体中文](../zh-CN/README.md)

## Product and architecture

- [Product, on-site diagnostics, versioning and delivery](overview/product.md)
- [LoopForge architecture and ownership](development/loopforge/README.md)
- [Fork development, submodule, UI and upstream changes](development/loopforge/fork.md)

## P01 · From public fork to local deployment

- [Five decisions, eight tasks and execution order](development/loopforge/p01/README.md)
- [P01-01 through P01-17 criteria and evidence](development/loopforge/p01/acceptance.md)
- [GHCR + regctl delivery and selection rationale](development/loopforge/p01/delivery-options.md)

## P02 · Native Windows Runner and Codex

- [Five decisions, technical plan and ten tasks](development/loopforge/p02/README.md)
- [Feasibility, effort estimates, port and deployment](development/loopforge/p02/windows-runner.md)
- [Local account login, model discovery and real invocation](development/loopforge/p02/codex-login.md)
- [P02-01 through P02-18 criteria and evidence](development/loopforge/p02/acceptance.md)

## P03 · Five agents and design before development

- [Five decisions, technical plan and twelve tasks](development/loopforge/p03/README.md)
- [Generalizing the Windows Runner, workspace and deployment](development/loopforge/p03/windows-runner.md)
- [Five roles, focus, handoffs and rework](development/loopforge/p03/roles.md)
- [Design artifacts, dispatch prerequisites, rules and per-issue approval](development/loopforge/p03/design-gate.md)
- [P03-01 through P03-24 criteria and evidence](development/loopforge/p03/acceptance.md)

## P04 · Agent focus and course correction

- [Five decisions, twelve tasks and effort](development/loopforge/p04/README.md)
- [Technical choices, existing capabilities and deployment](development/loopforge/p04/technical.md)
- [Four context layers, role briefs and advisory budgets](development/loopforge/p04/focus.md)
- [Drift checks, repeated failures and revised requirements](development/loopforge/p04/correction.md)
- [Workbench run details, actions and event waits](development/loopforge/p04/workbench.md)
- [Synthetic inputs and three comparison groups](development/loopforge/p04/experiments.md)
- [P04-01 through P04-24 criteria and evidence](development/loopforge/p04/acceptance.md)

## Validation and development

- [Kylin Linux, Rootless Docker, Codex and Windows CI deployment](development/loopforge/deployment.md)
- [P01–P05 prerequisites, P10 self-development and P06–P09 extended validation](development/loopforge/acceptance.md)
- [Design decisions, agent focus, code quality and security exceptions](agents/service-scope.md)
- [Workspaces, commits and merges](agents/git-workspaces.md)
