package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"
)

const sha = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
const first = "/internal/release/v1/products/p/lines/1.2.3/writes/"
const otherProduct = "/internal/release/v1/products/P/lines/1.2.3/writes/"
const otherLine = "/internal/release/v1/products/p/lines/1.2.4/writes/"

func fixtures() []line {
	return []line{
		{"p", "1.2.3", "repo", "1.2.3.0", sha, "main"},
		{"P", "1.2.3", "repo", "1.2.3.0", sha, "main"},
		{"p", "1.2.4", "repo", "1.2.3.0", sha, "main"},
	}
}

// Exercise the same decision function offline. Only the opt-in test below
// the MySQL boundary can demonstrate InnoDB isolation.
type memory struct {
	mu        sync.Mutex
	lines     []line
	rows      map[string]write
	loseReply bool
}

func (m *memory) read(_ context.Context, k key) (write, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	w := m.rows[k.operation]
	if w.ProductID != k.product || w.MaintenanceLine != k.line {
		return write{}, problem{Code: "operation_not_found"}
	}
	return w, nil
}

func (m *memory) apply(_ context.Context, c change) (write, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, l := range m.lines {
		if l.ProductID != c.product || l.MaintenanceLine != c.line {
			continue
		}
		var holder write
		for _, w := range m.rows {
			if w.ProductID == c.product && w.MaintenanceLine == c.line && w.Active != nil {
				holder = w
			}
		}
		old := m.rows[c.operation]
		w, err := c.decide(l, old, holder)
		if err != nil {
			return write{}, false, err
		}
		m.rows[c.operation] = w
		if m.loseReply {
			return write{}, false, errors.New("commit response lost")
		}
		return w, old.OperationID == "", nil
	}
	return write{}, false, problem{Code: "line_not_found"}
}

func call(api http.Handler, method, path string, body any) *httptest.ResponseRecorder {
	buf, err := json.Marshal(body)
	if err != nil {
		panic(err)
	}
	req := httptest.NewRequest(method, path, strings.NewReader(string(buf)))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	api.ServeHTTP(rec, req)
	return rec
}

type reply struct {
	write
	Status string `json:"status"`
	Code   string `json:"code"`
}

func expect(t *testing.T, r *httptest.ResponseRecorder, status int, code string) reply {
	t.Helper()
	var v reply
	if r.Code != status || json.Unmarshal(r.Body.Bytes(), &v) != nil || v.Code != code || r.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("got %d %s, expected %d %s", r.Code, r.Body, status, code)
	}
	return v
}

func TestLineWrites(t *testing.T) {
	m := &memory{lines: fixtures(), rows: map[string]write{}}
	exercise(t, handler(m), handler(m))
}

func exercise(t *testing.T, a, b http.Handler) {
	t.Helper()
	people := [2]claim{{"task-a", "alice", "repo", "develop", sha}, {"task-b", "bob", "repo", "develop", sha}}
	apis := [2]http.Handler{a, b}
	var responses [2]*httptest.ResponseRecorder
	start := make(chan struct{})
	var ready, done sync.WaitGroup
	ready.Add(2)
	for i := range people {
		done.Go(func() {
			ready.Done()
			<-start
			responses[i] = call(apis[i], "PUT", first+people[i].TaskID, people[i])
		})
	}
	ready.Wait()
	close(start)
	done.Wait()
	i := 0
	if responses[1].Code == 201 {
		i = 1
	}
	owner, next := people[i], people[1-i]
	held := expect(t, responses[i], 201, "")
	busy := expect(t, responses[1-i], 409, "line_busy")
	if held.Status != "held" || held.TaskID != owner.TaskID || held.ActorID != owner.ActorID || held.StartCommit != sha || held.StartVersion != "1.2.3.0" || held.BaseBranch != "main" ||
		busy.ActorID != owner.ActorID || busy.Action != "develop" || busy.TaskID != "" || busy.StartCommit != "" {
		t.Fatal("wrong holder or baseline")
	}
	path := first + owner.TaskID
	check := func(api http.Handler, method, path string, body any, status int, code string) reply {
		t.Helper()
		return expect(t, call(api, method, path, body), status, code)
	}
	if !reflect.DeepEqual(held, check(b, "GET", path, nil, 200, "")) || !reflect.DeepEqual(held, check(b, "PUT", path, owner, 200, "")) {
		t.Fatal("replay changed original operation")
	}
	check(b, "GET", first+next.TaskID, nil, 404, "operation_not_found")
	check(a, "PUT", path, next, 409, "operation_conflict")
	end := receipt{owner.TaskID, owner.TaskID, "succeeded", true, "issue", "native", "run"}
	for op, prefix := range map[string]string{"product-write": otherProduct, "line-write": otherLine} {
		check(b, "GET", prefix+owner.TaskID, nil, 404, "operation_not_found")
		check(b, "POST", prefix+owner.TaskID+"/finish", end, 404, "operation_not_found")
		check(b, "PUT", prefix+owner.TaskID, owner, 409, "operation_conflict")
		check(b, "PUT", prefix+op, next, 201, "")
	}
	for _, bad := range []receipt{
		{owner.TaskID, owner.TaskID, "unknown", true, "issue", "native", "run"},
		{owner.TaskID, owner.TaskID, "cancelled", false, "issue", "native", "run"},
		{owner.TaskID, owner.TaskID, "failed", true, "issue", "native", ""},
		{owner.TaskID, owner.TaskID, "not_dispatched", true, "issue", "native", "run"},
	} {
		check(b, "POST", path+"/finish", bad, 409, "stop_unconfirmed")
	}
	wrong := end
	wrong.TaskID = next.TaskID
	check(b, "POST", path+"/finish", wrong, 409, "finish_conflict")
	check(a, "PUT", first+next.TaskID, next, 409, "line_busy")
	ended := check(a, "POST", path+"/finish", end, 200, "")
	if ended.Status != "finished" || ended.Finish == nil || *ended.Finish != end {
		t.Fatal("missing receipt")
	}
	successor := first + next.TaskID
	check(b, "PUT", successor, next, 201, "")
	check(b, "POST", successor+"/finish", end, 409, "finish_conflict")
	if !reflect.DeepEqual(ended, check(b, "POST", path+"/finish", end, 200, "")) ||
		!reflect.DeepEqual(ended, check(a, "PUT", path, owner, 200, "")) ||
		!reflect.DeepEqual(ended, check(b, "GET", path, nil, 200, "")) {
		t.Fatal("finished operation changed")
	}
	changed := end
	changed.RunID = "other-run"
	check(b, "POST", path+"/finish", changed, 409, "finish_conflict")
	if check(a, "PUT", first+"third", owner, 409, "line_busy").ActorID != next.ActorID {
		t.Fatal("late receipt unlocked successor")
	}
	check(b, "POST", successor+"/finish", receipt{OperationID: next.TaskID, TaskID: next.TaskID, Outcome: "not_dispatched", WritesStopped: true}, 200, "")
	check(a, "PUT", first+"third", owner, 201, "")
	// A new attempt on the same Task must not accept its earlier receipt.
	check(b, "POST", first+"third/finish", end, 409, "finish_conflict")
	check(b, "PUT", first+"fourth", next, 409, "line_busy")
}

func TestMissingBaselineAndUnknownCommit(t *testing.T) {
	m := &memory{lines: fixtures(), rows: map[string]write{}}
	api := handler(m)
	c := claim{"task", "alice", "repo", "develop", sha}
	path := first + "op"
	expect(t, call(api, "PUT", strings.Replace(path, "1.2.3", "01.2.3", 1), c), 400, "invalid_request")
	expect(t, call(api, "PUT", strings.Replace(path, "1.2.3", "1.2.5", 1), c), 404, "line_not_found")
	bad := c
	bad.RepositoryID = "other"
	expect(t, call(api, "PUT", path, bad), 409, "baseline_mismatch")
	bad = c
	bad.ExpectedStartCommit = strings.Repeat("b", 40)
	expect(t, call(api, "PUT", path, bad), 409, "baseline_mismatch")
	m.lines[0].StartVersion = "1.2.3"
	expect(t, call(api, "PUT", path, c), 409, "baseline_mismatch")
	m.lines = fixtures()
	if len(m.rows) != 0 {
		t.Fatal("created write on invalid baseline")
	}
	m.loseReply = true
	expect(t, call(api, "PUT", path, c), 503, "release_unavailable")
	m.lines[0].StartCommit = bad.ExpectedStartCommit
	if got := expect(t, call(api, "GET", path, nil), 200, ""); got.Status != "held" || got.StartCommit != sha {
		t.Fatal("lost original baseline")
	}
	expect(t, call(api, "PUT", first+"different", c), 409, "line_busy")
	end := receipt{"op", "task", "cancelled", true, "issue", "native", "run"}
	expect(t, call(api, "POST", path+"/finish", end), 503, "release_unavailable")
	if got := expect(t, call(api, "GET", path, nil), 200, ""); got.Status != "finished" || got.Finish == nil || *got.Finish != end {
		t.Fatal("lost finish")
	}
}
