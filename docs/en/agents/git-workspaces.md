# Workspaces, branches, commits and merges

[Contents](../README.md) · [简体中文](../../zh-CN/agents/git-workspaces.md)

| Situation | Practice |
| --- | --- |
| Investigation or review | Read pinned commits and actual diffs. A read-only task needs no extra branch or worktree |
| Sequential change | Reuse an authorized workspace. Record existing edits. Use `codex/<task>` for short branches and one writer per workspace |
| Parallel work or self-upgrade | Prefer sequential reuse. For separate directories confirm authorization and estimate storage. Worktrees separate files. Infrastructure enforces access. Keep the live platform on a fixed artifact while testing a candidate separately |
| Development and maintenance | `main` holds the accepted baseline. `develop/A.B.C` takes features, currently `develop/0.1.0`. Tag the first release `vA.B.C.0` and maintain `bugfix/A.B.C` thereafter. Apply [separate branch conventions](../development/loopforge/fork.md) in the fork |

Commit locally at each verifiable milestone. Inspect the diff and stage only relevant files. **Confirm pushes with the user** and use the GitHub login and associated private email for the TiyLoop parent and fork. Managed products use local Git identities, review and CI without requiring GitHub accounts. Permission applies only to the specified repository, branches and scope. External PRs, merges and releases follow their respective authorizations.

Pin independent review and CI to the candidate. Record gaps, rework and retests. Recheck affected results if source or target moves. Serialize authorized merges and verify the final commit. Decide runtime cutover separately. Preserve history on rollback. Ordinary tasks do not authorize shared history rewrites.

Work in place. Avoid unapproved bulk copying, backups and new projects. Before adding worktrees, large checkouts, datasets or full snapshots, explain purpose, source, destination, space and retention. Write normal incremental builds, logs and small verification records as needed. Keep credentials and local runtime data out of commits, packages and model input.
