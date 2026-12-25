# P04 keeping agents focused

[Plan](README.md) · [Technical design](technical.md) · [Corrections](correction.md) · [Workbench](workbench.md) · [Experiments](experiments.md) · [24 checks](acceptance.md) · [简体中文](../../../../zh-CN/development/loopforge/p04/focus.md)

**Keep the agent’s context relevant to the current business outcome.** Assign one outcome within one service by default. Start with the objective and criteria, then retrieve details for a specific question. Split cross-service work and share only required interface contracts and artifact references.

[On-demand retrieval](https://www.anthropic.com/research/effective-context-engineering-for-ai-agents) and [research on position in long contexts](https://aclanthology.org/2024.tacl-1.9/) inform the comparison. P04 checks actual inputs, observable behavior and independent outcomes. Answers, cache hits and token counts cannot establish internal model attention.

## The controller builds the current brief

Assemble the current user requirements, published revision, role, rules and design decision. Recheck before each start, retry or restart. Return missing inputs to the responsible node. Model outputs can only narrow the authorized scope. This developer example illustrates the information to present. T01–T04 will map it to existing contracts.

| Information | Example |
| --- | --- |
| Task and version | `TL-1042`, revision `R3`, development, `inventory-import`. Bind repository, baseline, task branch, attempt, role and rule versions and digests |
| Current goal | Preserve quoted Chinese batch names containing commas and report empty numeric fields |
| Exclusions and scope | No database changes, module rewrite or new format. Only `importer.py` and `test_importer.py` may change |
| Design and sources | Use Python `csv` with no new dependencies. Reference current requirements, design, interface and test entry |
| Criteria and supersession | A01 preserve names, A02 reject empty values, A03 preserve valid imports. `R3/A02` supersedes `R2/A02`. Exclude the obsolete instruction body |
| Stop condition | Hand off after authorized changes and role checks. Stop with a minimal counterexample if the criteria are infeasible or dependencies or scope must change |

## Four input layers

| Layer | Content | When to include |
| --- | --- | --- |
| 1 · Required | Active rules, role, objective and stop conditions | Verify on every attempt. Preserve all required clauses |
| 2 · Task | Brief, design decision, criteria and commit or configuration revision | Select current fields by role and avoid duplication |
| 3 · On demand | Source excerpts, interfaces, error context, individual cases and design rationale | Retrieve for a specific question with traceable reference and range |
| 4 · Retained on the platform | Full logs, superseded designs, past discussions and other services’ material | Exclude automatic expansion through predecessors and templates. Confirm relevance and existing permissions before extracting useful portions |

For a build failure, start with command, exit code, first actionable diagnostic, location, relevant lines and a log reference. Expand only as needed. A collapsed UI still requires verification of what the client received.

## Inputs and handoffs by role

| Role | Initial input | Exclude by default | Completion and handoff |
| --- | --- | --- | --- |
| Requirements | User outcome, business rules and current behavior | Entire repository and historical implementation debates | Define checkable criteria, exclusions and open questions. Pause for unresolved critical issues |
| Design | Current requirements, existing capabilities, interfaces and necessary code | Unrelated history, other task logs and evaluation answers | Research mature open source online. Hand off choice, gaps, removals, licenses and verification basis with references |
| Development | Approved design, allowed files, interfaces, criteria and specific counterexamples | Entire search history, old plans and unrelated defects | Report actual changes, completed and unexecuted checks. Scheduled independent review and tests belong to successors |
| Independent review | Current requirements, constraints, pinned candidate, actual diff and necessary test evidence | Developer conversations, self-ratings, previous review answers and seeded fault hints | Report location, impact, evidence and return target. Record unrelated findings separately without editing |
| Test | Criteria, pinned candidate, needed material and entry point | Developer predictions and hints from the review verdict | Run independently. Report expected and actual results, exits and evidence. Distinguish failure, skip and missing evidence |

Pass only conclusions needed next, actionable open issues and evidence references. Keep business facts such as “preserve negative inventory.” Withhold the seeded location in independent discovery experiments. Once review establishes a defect, give the repair role the precise location and counterexample.

## Advisory budgets

| Item | Starting point |
| --- | --- |
| Current brief | Up to 2,000 tokens |
| Handoff summary | Up to 1,000 tokens |
| Ordinary log excerpt | Up to 100 lines |
| Source read | Start with one function or relevant section |

When exceeding guidance, first narrow the question or split the material. Read more when necessary and record why. Label estimates and explain their basis without mandating a tokenizer dependency. Public search is available throughout with no frequency limit. Budgets must never suppress rules, research, review or tests, or terminate useful work.
