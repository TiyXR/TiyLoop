# Product and workflows

[Contents](../README.md) · [简体中文](../../zh-CN/overview/product.md)

**TiyLoop helps small and midsize software teams trace a customer report to the version actually running.** One workspace handles support and planned development. Team staff usually operate customer sites using existing remote access, diagnostics and deployment channels. Customer machines need no model account.

## GitHub scope and local independence

**Use GitHub only to develop TiyLoop itself.** This covers the parent repository, the team's LoopForge fork, development branches and reviews, automated tests, builds and development artifact storage. The goal is to deduplicate online content. Delivery staff select a version on a connected workstation, fetch missing content and create a [version-specific offline package](../development/loopforge/p01/delivery-options.md) to take to the site. GitHub holds no site credentials, signs in to no deployment host and initiates no customer rollout.

| Local responsibility | Independence requirement |
| --- | --- |
| Installation, operation and maintenance | Keep verifiable packages, settings, images and rollback materials locally. Install, start, upgrade and roll back without a GitHub account, subscription, API or GHCR connection |
| Products and customers | Manage identities, permissions, products, customers, devices, requirements, approvals, versions, deliveries and activation locally. Keep tasks, logs, databases and customer records on site |
| Managed product development | Managed products including JAWorld use local Git, CI/CD, runners and artifact stores. Integrate existing services first. Keep their code, assets, builds and runtime records off GitHub |
| Model services | Each customer can select local or external models. Confirm permitted data and connectivity separately for external calls. P01 uses no model. P02 requires access to the real Codex service |

Local installations may span several machines on a private network. Design agents must still research open source online during development. [P01-16 and P01-17](../development/loopforge/p01/acceptance.md) cover offline installation and routine operation respectively. Verify upgrades and rollback separately under the [deployment plan](../development/loopforge/deployment.md).

## Two entry points, one delivery process

| Stage | Decision | Record |
| --- | --- | --- |
| Customer feedback | Which product, customer, device, installation or project failed? How widespread is it? | Group related tickets and retain first failure, expected behavior, actual versions and reproduction steps |
| Planned development | What should change, what is excluded and what proves success? | Revision, product, maintenance line, service and expected result |
| Investigation | What is verified, what remains uncertain and is code required? | Record findings and retest steps. Operator guidance may go straight to retest. For features, the [design agent](../agents/service-scope.md) defines reuse, gaps, scope and verification |
| Development | What is the goal, active role, blocker and next decision? | [LoopForge workflow](../development/loopforge/README.md), design decision, commit, independent review, actual CI results and gaps |
| Release | Which candidate and recipients are approved? | Version, artifacts, dependencies, approver, targets and rollout batch |
| Installation | Did the customer consent, what loaded and did the problem recur? | Distinguish deferred, installed, inactive, verified, recurring and unknown. Close or reopen after retest |

If an editor updates while one project still loads an older plugin, display application, plugin, project and running versions together. Check the loaded path, update the affected component if needed and repeat the original steps. Installer success proves only that installation finished.

## Onboarding a product

1. Register maintainers, maintenance lines, repositories, services, interface versions, platforms, customer groups and devices. A product can have several repositories and installations. Use existing identity and permission capabilities to scope accounts and resources by organization, product and task.
2. Product adapters map start, progress, wait, failure and completion events. Define available diagnostics, log fields, version probes and activation checks. Operators may supply existing logs and retest records for older applications. Show unknown when evidence is missing.
3. Connect existing builds and tests, artifact roles, installation prerequisites and recovery steps. Exercise the path from a known issue to retest. Keep manual operation available during model outages.

## Versioning and delivery

- Use four numeric components `A.B.C.P`. The first three define a maintenance line. Start with `P=0` and increment patches on that line. After releasing `0.12.5.4`, changes to the installer, bundled files, source or dependencies require at least `0.12.5.5`. TiyLoop and connected products have independent versions.
- Every rollout, including pilots and offline delivery, references a frozen candidate. Record commits, tests, artifact digests, notes and eligibility. Promote the verified artifact unchanged. Never overwrite released versions or tags. Emergency fixes use higher patch numbers.
- Record change authorization, release approval and customer installation consent separately. Verify targets and artifacts before rollout. Start small, stop expansion for serious failures and use the recovery plan after interruptions. Retest the original issue.

## Getting started as a small team

- Administrators handle installation, runner sign-in and upgrades. Connect an existing repository, select an account, model and workflow template and check connectivity to start a trial. Reuse defaults and keep projects, settings and history across restarts and upgrades. Add customer records and site integration when delivery requires them.
- In the workspace, users describe a task in their own words, see its objective, progress, failure cause, next step and owner, then return, retry or confirm it as authorized. Routine work requires no server login, workflow file editing or manual API requests. Expand technical logs on demand.
- Evaluate usability through actual operation. Track steps, elapsed time, repeated entries and operator interventions from first setup to first task. Check the original project and run records after an upgrade.

## Sequence

Follow the [acceptance plan](../development/loopforge/acceptance.md). Pass P01–P05, then use P10 to deliver the first small TiyLoop change. Once P10 passes, continue similar tasks while completing P06–P09 in parallel. Require the relevant cases before tasks depend on native Windows builds, large repositories or other extended capabilities. After all ten pass, assess wider adoption and a first product delivery with manual takeover available. Add site diagnostics and automated updates and confirm reuse with a second product. Keep platform maintenance branches, recovery access and release decisions independent.

[Next · Development architecture](../development/loopforge/README.md)
