package task

import (
	"context"
	"net/http"
	"sync/atomic"
	"testing"
)

// Pause one original caller at the write-right update, before it can send.
type pausedWriteStore struct {
	*testStore
	phase       string
	afterCommit bool
	ready       chan struct{}
	release     chan struct{}
	paused      atomic.Bool
}

func (s *pausedWriteStore) replace(ctx context.Context, candidate record) (bool, error) {
	if candidate.Data.Phase != s.phase || candidate.Data.ExecutionEnd != "" || candidate.Data.Status != "unknown" ||
		!s.paused.CompareAndSwap(false, true) {
		return s.testStore.replace(ctx, candidate)
	}
	if s.afterCommit {
		won, err := s.testStore.replace(ctx, candidate)
		close(s.ready)
		<-s.release
		return won, err
	}
	close(s.ready)
	<-s.release
	return s.testStore.replace(ctx, candidate)
}

func pauseTaskWrite(t *testing.T, f *fixture, phase string, afterCommit bool) func() *http.Response {
	t.Helper()
	store := &pausedWriteStore{
		testStore: f.store, phase: phase, afterCommit: afterCommit, ready: make(chan struct{}), release: make(chan struct{}),
	}
	api := newHandler(store, f.settings, f.now)
	done := make(chan *http.Response, 1)
	go func() {
		rec := perform(api, "alice", "POST", submission, "race", sample)
		done <- rec.Result()
	}()
	select {
	case <-store.ready:
	case unexpected := <-done:
		close(store.release)
		t.Fatalf("submission returned %d before write claim", unexpected.StatusCode)
	case <-t.Context().Done():
		close(store.release)
		t.Fatal("write claim was not reached")
	}
	released := false
	t.Cleanup(func() {
		if !released {
			close(store.release)
			<-done
		}
	})
	return func() *http.Response {
		released = true
		close(store.release)
		return <-done
	}
}

func TestTaskInterlockTerminalWinsBeforeIssue(t *testing.T) {
	f := newFixture(t)
	resume := pauseTaskWrite(t, f, "creating_issue", false)
	ctx := t.Context()
	row := originalTask(t, f)
	stale := row
	closer := service{Settings: f.settings, store: f.store, now: f.now}
	closer.VerifyReadOnly = nil
	who := Identity{Actor: "alice", LoopForge: func(*http.Request) error { return nil }}
	scope := catalogContext{Source: "live", DefaultMachineID: new("dev"), Machines: []catalogMachine{{ID: "dev", State: "selectable"}}}
	// The actual start path terminates this unstarted operation using the
	// same revision the older caller tried to use for Issue creation.
	closer.start(ctx, who, scope, row)
	if response := resume(); response.StatusCode != http.StatusCreated {
		t.Fatalf("original submission HTTP %d", response.StatusCode)
	}
	closed := originalTask(t, f)
	if closed.Data.ExecutionEnd != "not_dispatched" || closed.Data.Blocker != "release_lock_required" ||
		f.creates.Load() != 0 || f.dispatches.Load() != 0 {
		t.Fatalf("terminal winner did not fence old sender: %+v", closed.Data)
	}
	if closer.beginWrite(ctx, &stale, "creating_issue") || closer.beginWrite(ctx, &closed, "creating_issue") {
		t.Fatal("Issue creation was reopened by old or current state")
	}
	checkClosedReadback(t, f, closed.ID, "release_lock_required")
}

func TestTaskInterlockTerminalWinsBeforeDispatch(t *testing.T) {
	f := newFixture(t)
	resume := pauseTaskWrite(t, f, "dispatching", false)
	row := originalTask(t, f)
	if row.Data.Phase != "issue_saved" || f.creates.Load() != 1 {
		t.Fatalf("expected the original Issue to be persisted: %+v", row.Data)
	}
	f.clock.Add(31)
	checkClosedReadback(t, f, row.ID, "issue_confirmed_dispatch_not_started")
	if response := resume(); response.StatusCode != http.StatusCreated {
		t.Fatalf("original submission HTTP %d", response.StatusCode)
	}
	if closed := originalTask(t, f); closed.Data.ExecutionEnd != "not_dispatched" ||
		f.dispatches.Load() != 0 || f.creates.Load() != 1 {
		t.Fatalf("stale preflight acquired dispatch after closure: %+v", closed.Data)
	}
}

func TestTaskInterlockSendingOrUnknownCannotCloseEarly(t *testing.T) {
	for _, phase := range []string{"creating_issue", "dispatching"} {
		t.Run(phase, func(t *testing.T) {
			f := newFixture(t)
			if phase == "creating_issue" {
				f.lost = "issue"
				f.nativeReadCode = 404
			} else {
				f.lost = "dispatch"
				f.runCount = 0
			}
			resume := pauseTaskWrite(t, f, phase, true)
			row := originalTask(t, f)
			if row.Data.Phase != phase || row.Data.closeBeforeDispatch("old") {
				t.Fatalf("in-flight write was closable: %+v", row.Data)
			}
			// The snapshot from before the claim would allow closing, but its
			// revision lost when the sender saved the right to send.
			stale := row
			stale.Revision--
			if phase == "creating_issue" {
				stale.Data.Phase, stale.Data.Status, stale.Data.IssueID = "", "accepted", ""
			} else {
				stale.Data.Phase = "issue_saved"
			}
			closer := service{store: f.store, now: f.now}
			if !stale.Data.closeBeforeDispatch("old") || closer.save(t.Context(), &stale) {
				t.Fatal("closure superseded an already committed write claim")
			}
			if response := resume(); response.StatusCode != http.StatusCreated {
				t.Fatalf("original submission HTTP %d", response.StatusCode)
			}
			f.clock.Add(31)
			reopened := newHandler(f.store, f.settings, f.now)
			got := readView(t, perform(reopened, "alice", "GET", taskURL(row.ID), "", ""), 200)
			saved := originalTask(t, f)
			if got.Status != "unknown" || saved.Data.ExecutionEnd != "" || saved.Data.Phase != phase ||
				f.creates.Load() != 1 || (phase == "dispatching" && f.dispatches.Load() != 1) ||
				(phase == "creating_issue" && f.dispatches.Load() != 0) {
				t.Fatalf("unknown write was closed or replayed: %+v", saved.Data)
			}
			readView(t, perform(reopened, "alice", "POST", submission, "race", continueBody), 200)
			if after := originalTask(t, f); after.Data.ExecutionEnd != "" || after.Data.Phase != phase ||
				f.creates.Load() != 1 || (phase == "dispatching" && f.dispatches.Load() != 1) {
				t.Fatalf("explicit continue changed an unknown write: %+v", after.Data)
			}
		})
	}
}

func TestTaskInterlockVerifiedStopIsDurable(t *testing.T) {
	f := newFixture(t)
	var stop StopObservation
	proof := false
	f.settings.VerifyStopped = func(_ context.Context, who Identity, observed StopObservation) bool {
		if who.Actor != "alice" {
			t.Fatalf("stop verified as %q", who.Actor)
		}
		stop = observed
		return proof
	}
	api := newHandler(f.store, f.settings, f.now)
	item := readView(t, perform(api, "alice", "POST", submission, "race", sample), 201)
	f.mu.Lock()
	f.runStatus = "cancelled"
	f.revision = 2
	f.mu.Unlock()
	got := readView(t, perform(api, "alice", "GET", item.URL, "", ""), 200)
	if row := originalTask(t, f); got.Status != "stopped" || row.Data.ExecutionEnd != "" {
		t.Fatalf("native status alone confirmed stop: %+v", row.Data)
	}
	stale := originalTask(t, f)
	proof = true
	f.clock.Add(31)
	reopened := newHandler(f.store, f.settings, f.now)
	got = readView(t, perform(reopened, "alice", "GET", item.URL, "", ""), 200)
	closed := originalTask(t, f)
	if closed.Data.ExecutionEnd != "cancelled" || got.Status != "stopped" || stop.TaskID != item.ID ||
		stop.IssueID != closed.Data.IssueID || stop.NativeTaskID != closed.Data.NativeTaskID ||
		stop.RunID != "run-1" || stop.Selection.MachineID != "dev" || stop.Revision != 2 || stop.Outcome != "cancelled" {
		t.Fatalf("wrong durable stop: %+v, observed %+v", closed.Data, stop)
	}
	svc := service{Settings: f.settings, store: f.store, now: f.now}
	// Even an older copy staged before the terminal observation cannot win.
	stale.Data.Phase, stale.Data.Status = "issue_saved", "unknown"
	stale.Data.NativeTaskID, stale.Data.RunID = "", ""
	if svc.beginWrite(t.Context(), &stale, "dispatching") || svc.beginWrite(t.Context(), &closed, "dispatching") {
		t.Fatal("confirmed stop left native dispatch open")
	}
	if got = readView(t, perform(reopened, "alice", "POST", submission, "race", continueBody), 200); got.ID != item.ID ||
		got.Status != "stopped" || f.creates.Load() != 1 || f.dispatches.Load() != 1 {
		t.Fatalf("reopened terminal item was sent again: %+v", got)
	}
}

func originalTask(t *testing.T, f *fixture) record {
	t.Helper()
	row, err := f.store.findSubmission(t.Context(), "alice", "product-a", "race")
	if err != nil {
		t.Fatal(err)
	}
	return row
}

func checkClosedReadback(t *testing.T, f *fixture, id, blocker string) {
	t.Helper()
	api := newHandler(f.store, f.settings, f.now)
	got := readView(t, perform(api, "alice", "GET", taskURL(id), "", ""), 200)
	if got.ID != id || got.Status != "blocked" || got.Blocker != blocker {
		t.Fatalf("unexpected original task readback: %+v", got)
	}
}
