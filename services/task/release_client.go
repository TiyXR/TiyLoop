package task

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"strings"
)

const releaseDevelop = "develop"

var (
	ErrReleaseInvalidInput = errors.New("invalid Release operation, baseline or receipt")
	// ErrReleaseUnconfirmed requires readback by the original operation ID.
	// A write may have committed even if its response could not be verified.
	ErrReleaseUnconfirmed = errors.New("Release operation could not be confirmed")
	releaseLine           = regexp.MustCompile(`^(0|[1-9][0-9]*)(\.(0|[1-9][0-9]*)){2}$`)
	releaseVersion        = regexp.MustCompile(`^(0|[1-9][0-9]*)(\.(0|[1-9][0-9]*)){3}$`)
)

// ReleaseClient is scoped to the Task service certificate and a fixed origin.
type ReleaseClient struct{ client *Client }

func NewReleaseClient(origin string, transport *http.Transport) (*ReleaseClient, error) {
	client, err := newTaskMTLSClient(origin, transport)
	if err != nil {
		return nil, err
	}
	return &ReleaseClient{client}, nil
}

func newTaskMTLSClient(origin string, transport *http.Transport) (*Client, error) {
	if transport == nil || transport.TLSClientConfig == nil || transport.TLSClientConfig.InsecureSkipVerify ||
		transport.DialTLS != nil || transport.DialTLSContext != nil ||
		(len(transport.TLSClientConfig.Certificates) == 0 && transport.TLSClientConfig.GetClientCertificate == nil) {
		return nil, errors.New("internal service requires a verified Task mutual TLS transport")
	}
	direct := transport.Clone()
	direct.Proxy = nil
	// An injected alternate protocol could bypass the TLS settings.
	direct.TLSNextProto = nil
	client, err := NewClient(origin, &http.Client{Transport: direct})
	if err != nil || client.base.Scheme != "https" || client.base.ForceQuery || client.base.RawPath != "" {
		return nil, errors.New("internal service requires an HTTPS origin")
	}
	return client, nil
}

type ReleaseOperation struct {
	ProductID       string `json:"productId"`
	MaintenanceLine string `json:"maintenanceLine"`
	OperationID     string `json:"operationId"`
	TaskID          string `json:"taskId"`
	ActorID         string `json:"actorId"`
	RepositoryID    string `json:"repositoryId"`
}

type ReleaseBaseline struct {
	StartVersion string `json:"startVersion"`
	StartCommit  string `json:"startCommit"`
	BaseBranch   string `json:"baseBranch"`
}

type ReleaseWrite struct {
	ReleaseOperation
	ReleaseBaseline
	Action string          `json:"action"`
	Status string          `json:"status"`
	Finish *ReleaseReceipt `json:"finish,omitempty"`
}

type ReleaseReceipt struct {
	OperationID   string `json:"operationId"`
	TaskID        string `json:"taskId"`
	Outcome       string `json:"outcome"`
	WritesStopped bool   `json:"writesStopped"`
	IssueID       string `json:"issueId,omitempty"`
	NativeTaskID  string `json:"nativeTaskId,omitempty"`
	RunID         string `json:"runId,omitempty"`
}

// ReleaseProblem is a recognized, definitive rejection from Release.
type ReleaseProblem struct {
	Status  int    `json:"-"`
	Code    string `json:"code"`
	ActorID string `json:"actorId,omitempty"`
	Action  string `json:"action,omitempty"`
}

func (p *ReleaseProblem) Error() string { return p.Code }

func releaseID(s string) bool { return segment(s) && strings.TrimSpace(s) == s }

func (o ReleaseOperation) valid() bool {
	return releaseID(o.ProductID) && releaseID(o.OperationID) && releaseID(o.TaskID) &&
		releaseID(o.ActorID) && releaseID(o.RepositoryID) &&
		len(o.MaintenanceLine) <= 40 && releaseLine.MatchString(o.MaintenanceLine)
}

func (o ReleaseOperation) path() string {
	return "/internal/release/v1/products/" + o.ProductID + "/lines/" + o.MaintenanceLine + "/writes/" + o.OperationID
}

func releaseSHA(sha string) bool {
	return commitPattern.MatchString(sha) && strings.Trim(sha, "0") != ""
}

func (b ReleaseBaseline) valid() bool {
	return len(b.StartVersion) <= 64 && releaseVersion.MatchString(b.StartVersion) &&
		releaseSHA(b.StartCommit) && len(b.BaseBranch) <= 255 && strings.TrimSpace(b.BaseBranch) != ""
}

func (b ReleaseBaseline) matches(expected ReleaseBaseline) bool {
	return b.valid() &&
		(expected.StartVersion == "" || b.StartVersion == expected.StartVersion) &&
		(expected.StartCommit == "" || b.StartCommit == expected.StartCommit) &&
		(expected.BaseBranch == "" || b.BaseBranch == expected.BaseBranch)
}

func (r ReleaseReceipt) confirms(o ReleaseOperation) bool {
	if r.OperationID != o.OperationID || r.TaskID != o.TaskID || !r.WritesStopped {
		return false
	}
	switch r.Outcome {
	case "succeeded", "failed", "cancelled":
		return releaseID(r.IssueID) && releaseID(r.NativeTaskID) && releaseID(r.RunID)
	case "not_dispatched":
		return (r.IssueID == "" || releaseID(r.IssueID)) && r.NativeTaskID == "" && r.RunID == ""
	default:
		return false
	}
}

// Claim submits a previously persisted operation. Success can return its
// finished history. The caller still owns dispatch eligibility and deduplication.
func (c *ReleaseClient) Claim(ctx context.Context, op ReleaseOperation, expectedStartCommit string) (ReleaseWrite, error) {
	if expectedStartCommit != "" && !releaseSHA(expectedStartCommit) {
		return ReleaseWrite{}, ErrReleaseInvalidInput
	}
	body := struct {
		TaskID              string `json:"taskId"`
		ActorID             string `json:"actorId"`
		RepositoryID        string `json:"repositoryId"`
		Action              string `json:"action"`
		ExpectedStartCommit string `json:"expectedStartCommit,omitempty"`
	}{op.TaskID, op.ActorID, op.RepositoryID, releaseDevelop, expectedStartCommit}
	return c.exchange(ctx, http.MethodPut, op, ReleaseBaseline{StartCommit: expectedStartCommit}, body)
}

// Lookup uses the original operation only. During recovery of a lost initial
// claim, supply the originally expected SHA if present. After a known claim,
// supply the full saved baseline.
func (c *ReleaseClient) Lookup(ctx context.Context, op ReleaseOperation, expected ReleaseBaseline) (ReleaseWrite, error) {
	return c.exchange(ctx, http.MethodGet, op, expected, nil)
}

// Finish takes the saved baseline and evidence already checked by Task. The
// receipt repeats the operation and task IDs to reject rebound evidence.
func (c *ReleaseClient) Finish(ctx context.Context, op ReleaseOperation, frozen ReleaseBaseline, receipt ReleaseReceipt) (ReleaseWrite, error) {
	if !frozen.valid() || !receipt.confirms(op) {
		return ReleaseWrite{}, ErrReleaseInvalidInput
	}
	row, err := c.Lookup(ctx, op, frozen)
	if err != nil {
		return ReleaseWrite{}, err
	}
	if row.Status == "held" {
		row, err = c.exchange(ctx, http.MethodPost, op, frozen, receipt)
		if err != nil {
			return ReleaseWrite{}, err
		}
	}
	if row.Status != "finished" || row.Finish == nil || *row.Finish != receipt {
		return ReleaseWrite{}, ErrReleaseUnconfirmed
	}
	return row, nil
}

func (c *ReleaseClient) exchange(ctx context.Context, method string, op ReleaseOperation, baseline ReleaseBaseline, body any) (ReleaseWrite, error) {
	if !op.valid() {
		return ReleaseWrite{}, ErrReleaseInvalidInput
	}
	path := op.path()
	if method == http.MethodPost {
		path += "/finish"
	}
	resp, err := c.client.send(ctx, func(req *http.Request) error {
		// TLS provides the service identity. Writes have no replayable body,
		// idempotency header, user delegation, or browser cookie jar.
		req.GetBody = nil
		return nil
	}, method, path, body)
	if err != nil {
		return ReleaseWrite{}, ErrReleaseUnconfirmed
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK && !(method == http.MethodPut && resp.StatusCode == http.StatusCreated) {
		return ReleaseWrite{}, readReleaseProblem(resp)
	}
	var row ReleaseWrite
	if readBackendJSON(resp.Body, &row) != nil || row.ReleaseOperation != op ||
		row.Action != releaseDevelop || !row.ReleaseBaseline.matches(baseline) {
		return ReleaseWrite{}, ErrReleaseUnconfirmed
	}
	switch row.Status {
	case "held":
		if row.Finish == nil {
			return row, nil
		}
	case "finished":
		if resp.StatusCode == http.StatusOK && row.Finish != nil && row.Finish.confirms(op) {
			return row, nil
		}
	}
	return ReleaseWrite{}, ErrReleaseUnconfirmed
}

func readReleaseProblem(resp *http.Response) error {
	p := &ReleaseProblem{Status: resp.StatusCode}
	if readBackendJSON(resp.Body, p) == nil {
		switch p.Status {
		case http.StatusBadRequest:
			if p.Code == "invalid_request" {
				return p
			}
		case http.StatusNotFound:
			if p.Code == "line_not_found" || p.Code == "operation_not_found" {
				return p
			}
		case http.StatusConflict:
			switch p.Code {
			case "line_busy":
				if releaseID(p.ActorID) && p.Action == releaseDevelop {
					return p
				}
			case "baseline_mismatch", "operation_conflict", "finish_conflict", "stop_unconfirmed":
				return p
			}
		}
	}
	return ErrReleaseUnconfirmed
}
