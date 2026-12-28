package task

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const responseLimit = 4 << 20

// Delegation applies the verified user's credentials to a configured backend.
// Authenticate supplies these callbacks. They never derive from client headers.
type Delegation func(*http.Request) error

type Client struct {
	base *url.URL
	http *http.Client
}

func NewClient(base string, client *http.Client) (*Client, error) {
	u, err := url.Parse(base)
	if err != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") ||
		u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Path != "" && u.Path != "/") {
		return nil, errors.New("backend must be an HTTP origin")
	}
	var scoped http.Client
	if client != nil {
		scoped = *client
	}
	if scoped.Timeout <= 0 {
		scoped.Timeout = 8 * time.Second
	}
	scoped.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return &Client{base: u, http: &scoped}, nil
}

type backendStatus int

func (s backendStatus) Error() string { return fmt.Sprintf("backend HTTP status %d", s) }

func (c *Client) request(ctx context.Context, authorize Delegation, method, path string, body, output any, expected int) error {
	resp, err := c.send(ctx, authorize, method, path, body)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != expected {
		return backendStatus(resp.StatusCode)
	}
	return readBackendJSON(resp.Body, output)
}

func (c *Client) send(ctx context.Context, authorize Delegation, method, path string, body any) (*http.Response, error) {
	if c == nil || authorize == nil {
		return nil, errors.New("backend unavailable")
	}
	var input io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		input = bytes.NewReader(encoded)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.base.ResolveReference(&url.URL{Path: path}).String(), input)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if err := authorize(req); err != nil {
		return nil, err
	}
	return c.http.Do(req)
}

func readBackendJSON(body io.Reader, output any) error {
	payload, err := io.ReadAll(io.LimitReader(body, responseLimit+1))
	if err != nil {
		return err
	}
	if len(payload) > responseLimit {
		return errors.New("backend response too large")
	}
	return json.Unmarshal(payload, output)
}

// Backend identifiers are single, opaque path segments.
func segment(s string) bool {
	return s != "" && len(s) <= 128 && s != "." && s != ".." && !strings.ContainsAny(s, "/\\%?#\r\n\x00")
}

type catalogContext struct {
	Source             string
	ProductID          string
	DevelopmentProject struct{ ID string }
	Repository         struct{ ID string }
	CanDevelop         bool
	DefaultMachineID   *string
	Machines           []catalogMachine
}

type catalogMachine struct {
	ID, State, Reason string
	Capacity          json.RawMessage
}

func (c *Client) catalog(ctx context.Context, who Identity, product string) (catalogContext, error) {
	var scope catalogContext
	err := c.request(ctx, who.Catalog, http.MethodGet,
		"/api/catalog/v1/products/"+product+"/development-context", nil, &scope, http.StatusOK)
	if err == nil && (scope.ProductID != product || (scope.Source != "live" && scope.Source != "demo") ||
		!segment(scope.DevelopmentProject.ID) || !segment(scope.Repository.ID)) {
		err = errors.New("invalid development context")
	}
	return scope, err
}

func (c *Client) catalogReadProject(ctx context.Context, who Identity, product string) (string, error) {
	var scope struct {
		ProductID            string
		DevelopmentProjectID string
	}
	err := c.request(ctx, who.Catalog, http.MethodGet,
		"/internal/catalog/v1/products/"+product+"/read-scope", nil, &scope, http.StatusOK)
	if err == nil && (scope.ProductID != product || !segment(scope.DevelopmentProjectID)) {
		err = errors.New("invalid product read scope")
	}
	return scope.DevelopmentProjectID, err
}

type nativeIssue struct {
	ID                string `json:"id"`
	ProjectID         string `json:"projectId"`
	RepositoryID      string `json:"repositoryId"`
	WorkflowID        string `json:"workflowId"`
	ExecutionRunnerID string `json:"executionRunnerId"`
	Title             string `json:"title,omitempty"`
	Description       string `json:"description,omitempty"`
	Kind              string `json:"kind,omitempty"`
	Source            string `json:"source,omitempty"`
	AutoDispatch      bool   `json:"autoDispatch"`
}

type nativeTask struct {
	ID, IssueID, WorkflowID, RunID, DispatchMode, TriggerOrigin string
}

func (t nativeTask) initialDispatch() bool {
	return t.DispatchMode == "primary" && t.TriggerOrigin == "manual"
}

func (d data) acceptsTask(t nativeTask) bool {
	return segment(t.ID) && segment(t.RunID) && t.IssueID == d.IssueID && t.WorkflowID == d.Plan.WorkflowID
}

type nativeRun struct {
	ID, WorkflowID, Status string
	Revision               int
	Repository             struct{ RepositoryID string }
	WorkflowSnapshot       struct{ Version int }
	ExecutionContext       struct {
		ProjectID, IssueID, TaskID, IssueRunnerID, ExecutionRunnerID string
		ResponsibleUserID                                            int64
	}
	Nodes map[string]struct {
		Status  string
		Attempt int
	}
	Artifacts []struct {
		ID, RunID, NodeID, Name string
		Attempt                 int
		Stale                   bool
	}
}

func issuePath(id string) string { return "/api/issues/" + id }

func (d data) acceptsIssue(i nativeIssue) bool {
	return i.ID == d.IssueID && i.ProjectID == d.Scope.ProjectID && i.RepositoryID == d.Scope.RepositoryID &&
		i.WorkflowID == d.Plan.WorkflowID && i.ExecutionRunnerID == d.Scope.MachineID && i.Source == "local" && !i.AutoDispatch
}

func (d data) acceptsRun(r nativeRun) bool {
	execution := r.ExecutionContext
	return segment(r.ID) && (d.RunID == "" || d.RunID == r.ID) &&
		segment(execution.TaskID) && (d.NativeTaskID == "" || d.NativeTaskID == execution.TaskID) &&
		r.WorkflowID == d.Plan.WorkflowID && r.Repository.RepositoryID == d.Scope.RepositoryID &&
		execution.ProjectID == d.Scope.ProjectID && execution.IssueID == d.IssueID &&
		execution.IssueRunnerID == d.Scope.MachineID && execution.ResponsibleUserID == d.Plan.NativeUserID &&
		(execution.ExecutionRunnerID == "" || execution.ExecutionRunnerID == d.Scope.MachineID)
}
