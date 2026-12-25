# Product and workflows

[Contents](../README.md) · [简体中文](../../zh-CN/overview/product.md)

**TiyLoop helps small and midsize software teams trace a customer report to the version actually running.** One workspace handles support and planned development. Team staff usually operate customer sites using existing remote access, diagnostics and deployment channels. Customer machines need no model account.

## Two entry points, one delivery process

| Stage | Decision | Record |
| --- | --- | --- |
| Customer feedback | Which product, customer, device, installation or project failed? How widespread is it? | Group related tickets and retain first failure, expected behavior, actual versions and reproduction steps |
| Planned development | What should change, what is excluded and what proves success? | Revision, product, maintenance line, service and expected result |
| Investigation | What is verified, what remains uncertain and is code required? | Findings, options, risks, tests and maintainer decision. Operator guidance may go straight to retest |
| Development | What is the goal, active role, blocker and next decision? | [LoopForge workflow](../development/loopforge/README.md), commit, independent review, actual CI results and gaps |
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

## Sequence

Complete [P01–P10](../development/loopforge/acceptance.md), then deliver a first product change with manual takeover available. Add site diagnostics and automated updates and confirm reuse with a second product. Keep platform maintenance branches, recovery access and release decisions independent.

[Next · Development architecture](../development/loopforge/README.md)
