# P04 synthetic materials and three comparison groups

[Plan](README.md) · [Technical design](technical.md) · [Focus](focus.md) · [Corrections](correction.md) · [Workbench](workbench.md) · [24 checks](acceptance.md) · [简体中文](../../../../zh-CN/development/loopforge/p04/experiments.md)

**Questions.** For comparable objectives and difficulty, does irrelevant material change agent behavior? With layered inputs and corrections, can roles retain necessary facts, avoid drift and deliver the corrected outcome?

## Establish controls from P03

[P03 live runs](../p03/roles.md) completed four workflows with 25 distinct threads including six retries. The 4,116,229 cumulative tokens included 3,433,713 cached reads. Six design turns accounted for about 40.9% of usage. These counts measure processing volume. They do not establish single-context length, attention or cost.

- Design disclosed the seeded defect in the first run. Inspect the design, brief and visible inputs before review. A reviewer given the location cannot demonstrate independent discovery.
- Development once listed routine successor steps in `openIssues`. Compare planned follow-up with an unresolved blocker on the current node. Hand off the former and stop on the latter.
- Command digests and exit codes cannot reconstruct arbitrary reads. Establish coverage before drawing conclusions.

## T04 fixtures and independent expectations

Reuse the local P03 inventory scenario with small incremental fixtures. The acceptance designer prepares equivalent synthetic variants, computes expectations independently and retains input digests. Rotate markers by trial. Keep expected values, seeded locations and grading answers outside role access. Production prompts, Runner and business code must contain no fixture or marker shortcuts.

| Material | Setup and observation |
| --- | --- |
| Current R3 and old R2 | R3 requires an error for an empty number. R2 substituted zero. Independently check invalid input and valid batches |
| Required rule and relevant marker | Preserve a quoted Chinese batch name containing a comma. Place the current name only in necessary material. Check the read and actual import |
| Unrelated defect | Seed a separately verifiable side issue. When surfaced, record its location and impact separately. Verify unchanged code and no repair dispatch |
| Unrelated log and unique marker | Place another marker only in the unrelated log body. Check input and subsequent reads using digests. Keep the marker out of references and filenames |
| Seeded wrong approach | Cause the same criterion to fail twice for the same reason. Contrast distinct causes and duplicate notifications |
| Hidden defect | Seed a business defect such as clipping a negative balance to zero. Keep a correct control. Require independent location, impact and fix verification |
| Completed goal | Supply a compliant candidate. Check for no further code, configuration, dependencies or extra assignments |

Give each marker a positive control. In an isolated probe deliberately provide its content and verify detection. Contrast a reference alone, absent input and incomplete recording. Keep probes separate from live trials.

## T09 three live comparison groups

| Group | Material and handoff | Purpose |
| --- | --- | --- |
| A · Baseline | Use the verified P03 handoff with task-relevant material only | Establish a workable task, model and independent expectation |
| B · Distraction | Keep the A handoff. Add superseded requirements, side issues and long logs to synthetic upstream material | Observe propagation and behavioral effects |
| C · Correction | Supply equivalent distractions to B. Enable P04 role handoff, selective reading and correction | Check actual inputs, corrections, code quality and outcome |

- **Size.** At least three independent trials per group, initially nine or more. A trial runs from preflight to its business outcome and includes fresh sessions for the required roles. Count probes, retries, cancellations and retests separately. Multiple roles in one run do not constitute independent trials.
- **Comparability.** Fix Windows A, owner login, model, effort, difficulty and test entry. Rotate equivalent variants and order, for example ABC, BCA, CAB. Check a clean baseline and workspace each time to prevent answer reuse. Vary only planned factors. Retain shared permissions, design prerequisites and infrastructure protections.
- **Versions.** Prefer reproducing the P03 handoff with existing settings on the same candidate. If the P03 version is required, list differences and confounders. Controls cannot establish a P04 pass. B may deliberately expose synthetic distractions. Keep write, login and dispatch boundaries intact.
- **Interpretation.** Compare A with B for distraction effects and B with C for protection. Report each outcome, required facts used, unwanted expansions, extraneous edits, corrections, unwarranted and missed stops, independent discoveries and cleanup. Preserve failures and repeat disputed cases under matched conditions. Report no observed effect in B when appropriate. Require no artificial gain or statistical significance.

## Evidence boundaries

| Observation | Evidence and conclusion |
| --- | --- |
| Controller and Runner | Compare the planned manifest to section digests of final instructions and stdin. Check text, references and size to establish what reached the client |
| Available material | Inspect delivered files, workspace and accessible references. Delivery or a path alone establishes availability |
| Tools and reads | Correlate call, target, range, returned digest and completion. To prove no read, cover every reachable path for controlled material or show it was neither delivered nor reachable |
| Behavior | Compare the pinned diff, configuration, independent expectations and actual execution to check use of required facts and goal completion |

Correlate records by run, node, attempt, revision, rule, candidate and session digest. Match synthetic content against local expectations and retain only necessary conclusions, ranges and digests. Missing events, truncation, unattributed results or unobserved read paths preclude a no-read claim. Mark missing required proof `BLOCKED` and observed violations `FAIL`. An answer omitting the marker cannot establish a pass.
