# Agent responsibilities, focus and implementation rules

[Contents](../README.md) · [简体中文](../../zh-CN/agents/service-scope.md)

**Prioritize AI focus, enforceable rules and code quality.** The controller owns objectives, revisions, dependencies and acceptance conditions. A development task covers at most one service by default, narrowed to a module, its tests and required interfaces. Split cross-service and cross-repository work into linked tasks. Analysis, implementation, independent review and verification each produce checkable outcomes.

## Focus the next decision

- Start with the goal, exclusions, rules, service, base, allowed edits and acceptance conditions. Add relevant code, contracts and failure excerpts on demand. Reading a contract and calling a production endpoint require separate consideration.
- Hand over findings, evidence locations and unresolved questions. Keep long logs, raw customer data, superseded designs and earlier conversations out of default inputs. Retrieve artifacts from [workflow nodes](../development/loopforge/README.md) when relevant.
- Apply corrections to the active revision. Identify superseded constraints and recheck affected results. Start a fresh session from the current brief if focus has drifted. Review actual diffs and verify real tool results. Distinguish failure, skipped work and missing verification.

## Implementation and replacement

1. Look first for an established open-source product covering the whole need, then consider frameworks and libraries. **Always search the web when evaluating options.** Search whenever needed without limits on timing or frequency. Verify upstream documentation, repositories, releases, licenses, fit and compatibility. Link the evidence. Exclude credentials, private code and customer details from queries.
2. Prefer configuration and public APIs. Limit custom work to missing business features, necessary integration and TiyLoop's own interface. Explain the gap behind each substantial custom choice.
3. **Never implement security mechanisms locally.** Delegate identity, access control, credentials, process isolation, network policy and elevation to existing infrastructure. Apply this to the fork, runners, deployment and tests. Reconsider missing requirements or change providers. Identify the enforcing component during review. For example, TiyLoop records approved versions and recipients while the identity provider and CI enforce permissions.
4. Remove superseded implementations, obsolete entry points, dependencies, settings and invalid tests. Transfer meaningful behavioral checks, update documentation and confirm a single active path. Document the purpose and removal condition of necessary compatibility code.

[Next · Workspaces and merges](git-workspaces.md)
