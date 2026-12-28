package task

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const observationInterval = 30 * time.Second

func (s service) save(ctx context.Context, row *record) bool {
	if ctx.Err() != nil {
		return false
	}
	ok, err := s.store.replace(ctx, *row)
	if err != nil || !ok {
		return false
	}
	row.Revision++
	return true
}

func machine(scope catalogContext, explicit string) string {
	if explicit == "" && scope.DefaultMachineID != nil {
		explicit = *scope.DefaultMachineID
	}
	for _, entry := range scope.Machines {
		if entry.ID == explicit && segment(entry.ID) && entry.State == "selectable" {
			return entry.ID
		}
	}
	return ""
}

func (p ReadOnlyPlan) valid(line string) bool {
	return versionPattern.MatchString(p.StartVersion) && strings.HasPrefix(p.StartVersion, line+".") &&
		commitPattern.MatchString(p.StartCommit) && segment(p.WorkflowID) && p.WorkflowVersion > 0 &&
		p.NativeUserID > 0 && segment(p.ResultNode) && p.ArtifactName != ""
}

func (s service) start(ctx context.Context, who Identity, scope catalogContext, row record) {
	d := &row.Data
	if !d.canBeginWrite("creating_issue") {
		return
	}
	chosen := machine(scope, d.Request.ExecutionBindingID)
	block := func(code string) {
		if d.closeBeforeDispatch(code) {
			s.save(ctx, &row)
		}
	}
	if chosen == "" {
		block("execution_machine_unavailable")
		return
	}
	if scope.Source != "live" || s.LoopForge == nil || who.LoopForge == nil {
		block("upstream_unavailable")
		return
	}
	d.Scope = Selection{
		ProductID: row.ProductID, ProjectID: scope.DevelopmentProject.ID, RepositoryID: scope.Repository.ID,
		MachineID: chosen, MaintenanceLine: d.Request.MaintenanceLine,
	}
	if s.VerifyReadOnly == nil {
		block("release_lock_required")
		return
	}
	plan, approved := s.VerifyReadOnly(ctx, who, d.Scope)
	if !approved {
		block("release_lock_required")
		return
	}
	if !plan.valid(d.Scope.MaintenanceLine) {
		block("read_only_context_unverified")
		return
	}
	d.Plan, d.IssueID = plan, "tiyloop-"+strings.ToLower(row.ID)
	if !s.beginWrite(ctx, &row, "creating_issue") {
		return
	}
	path := issuePath(d.IssueID)
	draft := nativeIssue{
		ID: d.IssueID, ProjectID: d.Scope.ProjectID, RepositoryID: d.Scope.RepositoryID,
		WorkflowID: plan.WorkflowID, ExecutionRunnerID: chosen, Kind: "requirement",
		Title:       strings.TrimSpace(strings.SplitN(d.Request.Description, "\n", 2)[0]),
		Description: issueDescription(d.Request),
	}
	var issue nativeIssue
	if err := s.LoopForge.request(ctx, who.LoopForge, http.MethodPost, "/api/issues", draft, &issue, http.StatusOK); err != nil || !d.acceptsIssue(issue) {
		d.NextCheck = s.now()
		s.save(ctx, &row)
		return
	}
	d.Phase = "issue_saved"
	if !s.save(ctx, &row) {
		return
	}

	dispatch := struct {
		WorkflowID string `json:"workflowId"`
		Rerun      bool   `json:"rerun"`
	}{WorkflowID: plan.WorkflowID}
	var preflight struct{ WorkflowID, Blocker string }
	if err := s.LoopForge.request(ctx, who.LoopForge, http.MethodPost, path+"/dispatch-preflight", dispatch, &preflight, http.StatusOK); err != nil ||
		preflight.WorkflowID != plan.WorkflowID || preflight.Blocker != "" {
		block("dispatch_preflight_blocked")
		return
	}
	if !s.beginWrite(ctx, &row, "dispatching") {
		return
	}
	var run nativeTask
	if err := s.LoopForge.request(ctx, who.LoopForge, http.MethodPost, path+"/dispatch", dispatch, &run, http.StatusCreated); err == nil &&
		d.acceptsTask(run) && run.initialDispatch() {
		d.NativeTaskID, d.RunID = run.ID, run.RunID
		d.Phase, d.Status, d.Blocker = "run_linked", "queued", ""
	}
	d.NextCheck = s.now()
	s.save(ctx, &row)
}

func issueDescription(input Input) string {
	if len(input.AcceptanceCriteria) == 0 {
		return input.Description
	}
	var text strings.Builder
	text.WriteString(input.Description + "\n\n完成条件\n")
	for i, criterion := range input.AcceptanceCriteria {
		text.WriteString(strconv.Itoa(i+1) + ". " + criterion + "\n")
	}
	return text.String()
}

func (s service) beginWrite(ctx context.Context, row *record, phase string) bool {
	if !row.Data.canBeginWrite(phase) {
		return false
	}
	next := *row
	next.Data.Phase, next.Data.Status, next.Data.Blocker = phase, "unknown", "execution_unconfirmed"
	next.Data.NextCheck = s.now().Add(observationInterval)
	if !s.save(ctx, &next) {
		return false
	}
	*row = next
	return true
}

func (d data) canBeginWrite(phase string) bool {
	if d.ExecutionEnd != "" || d.NativeTaskID != "" || d.RunID != "" {
		return false
	}
	switch phase {
	case "creating_issue":
		return d.Phase == "" && d.Status == "accepted"
	case "dispatching":
		return d.Phase == "issue_saved" && d.Status == "unknown" && segment(d.IssueID)
	default:
		return false
	}
}

// Only a row that has not granted dispatch can close as not dispatched.
// An unresolved Issue create must first be read back under its original ID.
func (d *data) closeBeforeDispatch(code string) bool {
	if !d.canBeginWrite("creating_issue") && !d.canBeginWrite("dispatching") {
		return false
	}
	d.ExecutionEnd, d.Status, d.Blocker = "not_dispatched", "blocked", code
	return true
}

func (d data) resultFinal() bool {
	return d.Status == "passed" || d.Status == "failed" || d.Status == "stopped"
}

// Refresh only reads the original execution. A recovered Issue alone cannot trigger dispatch.
func (s service) refresh(ctx context.Context, who Identity, row record, readableProject string) record {
	d := &row.Data
	now := s.now()
	alreadyFinal := d.resultFinal()
	if who.Actor != row.Actor || d.Status == "blocked" ||
		(alreadyFinal && (d.ExecutionEnd != "" || s.VerifyStopped == nil || d.Phase != "run_linked")) {
		return row
	}
	switch d.Phase {
	case "creating_issue", "issue_saved", "dispatching", "run_linked":
	default:
		return row
	}
	// The current project only confirms the saved target; it never supplies a
	// new one. Other product readers only receive the saved business result.
	if d.Scope.ProjectID == "" || d.Scope.ProjectID != readableProject || who.LoopForge == nil || s.LoopForge == nil {
		if !alreadyFinal {
			d.Blocker = "execution_unconfirmed"
		}
		return row
	}
	if d.NextCheck.After(now) {
		return row
	}
	claimed := row
	claimed.Data.NextCheck = now.Add(observationInterval)
	if !s.save(ctx, &claimed) {
		return row
	}
	row = claimed
	d = &row.Data
	if d.Phase == "creating_issue" || d.Phase == "issue_saved" {
		var issue struct{ Issue nativeIssue }
		if err := s.LoopForge.request(ctx, who.LoopForge, http.MethodGet, issuePath(d.IssueID), nil, &issue, http.StatusOK); err == nil && d.acceptsIssue(issue.Issue) {
			// The read resolves Issue creation. The revision claim above
			// fences any prior sender before closing this undispatched row.
			d.Phase = "issue_saved"
			if d.closeBeforeDispatch("issue_confirmed_dispatch_not_started") {
				d.CheckedAt = &now
			}
		} else if !alreadyFinal {
			d.Blocker = "execution_unconfirmed"
		}
	} else if run, ok := s.readRun(ctx, who, *d); ok {
		if run.Revision >= d.RunRevision {
			d.RunID, d.NativeTaskID, d.Phase = run.ID, run.ExecutionContext.TaskID, "run_linked"
			d.CheckedAt = &now
			if !alreadyFinal {
				s.recordRun(ctx, who, d, run)
			}
			s.observeExecutionEnd(ctx, who, &row, run)
		}
	} else if !alreadyFinal {
		d.Blocker = "execution_unconfirmed"
	}
	if s.save(ctx, &row) {
		return row
	}
	saved, err := s.store.find(ctx, row.ID)
	if err == nil {
		return saved
	}
	return claimed
}

// The callback only verifies stop evidence. This observation and the original
// native IDs are committed together by refresh's final revision update.
func (s service) observeExecutionEnd(ctx context.Context, who Identity, row *record, run nativeRun) {
	d := &row.Data
	if !d.resultFinal() || d.ExecutionEnd != "" || s.VerifyStopped == nil ||
		run.ExecutionContext.ExecutionRunnerID != d.Scope.MachineID || run.Revision < 1 {
		return
	}
	switch run.Status {
	case "succeeded", "failed", "cancelled":
		d.RunRevision = run.Revision
		stop := StopObservation{
			TaskID: row.ID, IssueID: d.IssueID, NativeTaskID: d.NativeTaskID, RunID: d.RunID,
			Selection: d.Scope, Revision: run.Revision, Outcome: run.Status,
		}
		if s.VerifyStopped(ctx, who, stop) {
			d.ExecutionEnd = run.Status
		}
	}
}

func (s service) readRun(ctx context.Context, who Identity, d data) (nativeRun, bool) {
	var run nativeRun
	if d.RunID == "" {
		var candidates []nativeRun
		if err := s.LoopForge.request(ctx, who.LoopForge, http.MethodGet, issuePath(d.IssueID)+"/runs", nil, &candidates, http.StatusOK); err != nil {
			return run, false
		}
		var match nativeTask
		for _, candidate := range candidates {
			if !d.acceptsRun(candidate) {
				continue
			}
			taskID := candidate.ExecutionContext.TaskID
			var task nativeTask
			if err := s.LoopForge.request(ctx, who.LoopForge, http.MethodGet, "/api/tasks/"+taskID, nil, &task, http.StatusOK); err != nil ||
				!d.acceptsTask(task) || task.ID != taskID || task.RunID != candidate.ID {
				return run, false
			}
			if !task.initialDispatch() {
				continue
			}
			if match.ID != "" && (match.ID != task.ID || match.RunID != task.RunID) {
				return run, false
			}
			match = task
		}
		d.RunID, d.NativeTaskID = match.RunID, match.ID
	}
	if !segment(d.RunID) {
		return run, false
	}
	err := s.LoopForge.request(ctx, who.LoopForge, http.MethodGet, "/api/runs/"+d.RunID, nil, &run, http.StatusOK)
	return run, err == nil && d.acceptsRun(run) && run.WorkflowSnapshot.Version == d.Plan.WorkflowVersion
}

func (s service) recordRun(ctx context.Context, who Identity, d *data, run nativeRun) {
	d.RunRevision = run.Revision
	d.Blocker = ""
	switch run.Status {
	case "queued", "running", "waiting":
		d.Status = run.Status
	case "cancelled":
		d.Status = "stopped"
	case "failed":
		d.Status, d.Blocker = "failed", "execution_failed"
	case "succeeded":
		s.recordResult(ctx, who, d, run)
	default:
		d.Status, d.Blocker = "unknown", "execution_unconfirmed"
	}
}

func (s service) recordResult(ctx context.Context, who Identity, d *data, run nativeRun) {
	d.Status, d.Blocker = "unknown", "result_unverified"
	if run.ExecutionContext.ExecutionRunnerID != d.Scope.MachineID {
		return
	}
	node, present := run.Nodes[d.Plan.ResultNode]
	if !present || node.Status != "succeeded" || node.Attempt < 1 {
		return
	}
	var artifactID string
	for _, a := range run.Artifacts {
		if a.NodeID != d.Plan.ResultNode || a.Attempt != node.Attempt || a.Name != d.Plan.ArtifactName ||
			a.RunID != run.ID || a.Stale || !segment(a.ID) {
			continue
		}
		if artifactID != "" {
			return
		}
		artifactID = a.ID
	}
	if artifactID == "" {
		return
	}
	var evidence struct {
		StartCommit string
		Summary     string
		ExitCode    *int
	}
	path := "/api/runs/" + run.ID + "/artifacts/" + artifactID
	if err := s.LoopForge.request(ctx, who.LoopForge, http.MethodGet, path, nil, &evidence, http.StatusOK); err != nil ||
		evidence.ExitCode == nil || evidence.StartCommit != d.Plan.StartCommit {
		return
	}
	summary := strings.TrimSpace(evidence.Summary)
	if summary == "" || len(summary) > 1000 {
		return
	}
	d.Result = &Result{Summary: summary}
	d.ResultArtifactID, d.ResultAttempt = artifactID, node.Attempt
	if *evidence.ExitCode == 0 {
		d.Status, d.Blocker = "passed", ""
	} else {
		d.Status, d.Blocker = "failed", "execution_failed"
	}
}
