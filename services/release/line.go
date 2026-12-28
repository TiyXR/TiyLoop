package main

import (
	"regexp"
	"strings"
)

// Each line is provisioned independently of the write API.
type line struct {
	ProductID       string `gorm:"type:varbinary(128);primaryKey"`
	MaintenanceLine string `gorm:"type:varbinary(40);primaryKey"`
	RepositoryID    string `gorm:"type:varbinary(128);not null"`
	StartVersion    string `gorm:"type:varbinary(64);not null"`
	StartCommit     string `gorm:"type:varbinary(64);not null"`
	BaseBranch      string `gorm:"type:varbinary(255);not null"`
}

type key struct{ product, line, operation string }

type claim struct {
	TaskID              string `json:"taskId"`
	ActorID             string `json:"actorId"`
	RepositoryID        string `json:"repositoryId"`
	Action              string `json:"action"`
	ExpectedStartCommit string `json:"expectedStartCommit,omitempty"`
}

type receipt struct {
	OperationID   string `json:"operationId"`
	TaskID        string `json:"taskId"`
	Outcome       string `json:"outcome"`
	WritesStopped bool   `json:"writesStopped"`
	IssueID       string `json:"issueId,omitempty"`
	NativeTaskID  string `json:"nativeTaskId,omitempty"`
	RunID         string `json:"runId,omitempty"`
}

// Only the current holder has active=1. NULL permits any number of past
// operations in the same unique index. A finished ID is never reused.
type write struct {
	OperationID         string   `json:"operationId" gorm:"type:varbinary(128);primaryKey"`
	ProductID           string   `json:"productId" gorm:"type:varbinary(128);not null;uniqueIndex:line_holder"`
	MaintenanceLine     string   `json:"maintenanceLine" gorm:"type:varbinary(40);not null;uniqueIndex:line_holder"`
	Active              *bool    `json:"-" gorm:"uniqueIndex:line_holder"`
	TaskID              string   `json:"taskId" gorm:"type:varbinary(128);not null"`
	ActorID             string   `json:"actorId" gorm:"type:varbinary(128);not null"`
	Action              string   `json:"action" gorm:"type:varbinary(16);not null"`
	RepositoryID        string   `json:"repositoryId" gorm:"type:varbinary(128);not null"`
	ExpectedStartCommit string   `json:"-" gorm:"type:varbinary(64);not null"`
	StartVersion        string   `json:"startVersion" gorm:"type:varbinary(64);not null"`
	StartCommit         string   `json:"startCommit" gorm:"type:varbinary(64);not null"`
	BaseBranch          string   `json:"baseBranch" gorm:"type:varbinary(255);not null"`
	Finish              *receipt `json:"finish,omitempty" gorm:"type:json;serializer:json"`
}

const part = `(0|[1-9][0-9]*)`

var (
	lineNumber = regexp.MustCompile(`^` + part + `(\.` + part + `){2}$`)
	version    = regexp.MustCompile(`^` + part + `(\.` + part + `){3}$`)
	commit     = regexp.MustCompile(`^([a-f0-9]{40}|[a-f0-9]{64})$`)
)

func id(s string) bool {
	return s != "" && len(s) <= 128 && s != "." && s != ".." && strings.TrimSpace(s) == s && !strings.ContainsAny(s, "/\\%?#\r\n\x00")
}

func (k key) valid() bool {
	return id(k.product) && id(k.operation) && len(k.line) <= 40 && lineNumber.MatchString(k.line)
}

func (c claim) valid() bool {
	return id(c.ActorID) && id(c.TaskID) && id(c.RepositoryID) && c.Action == "develop" &&
		(c.ExpectedStartCommit == "" || commit.MatchString(c.ExpectedStartCommit))
}

func (r receipt) confirmed() bool {
	if !r.WritesStopped {
		return false
	}
	switch r.Outcome {
	case "succeeded", "failed", "cancelled":
		return id(r.IssueID) && id(r.NativeTaskID) && id(r.RunID)
	case "not_dispatched":
		return (r.IssueID == "" || id(r.IssueID)) && r.NativeTaskID == "" && r.RunID == ""
	}
	return false
}

type problem struct {
	Code    string `json:"code"`
	ActorID string `json:"actorId,omitempty"`
	Action  string `json:"action,omitempty"`
}

func (p problem) Error() string { return p.Code }

type change struct {
	key
	claim  claim
	finish *receipt
}

// Called under the line lock. The original operation takes precedence over
// today's holder so a lost response never reacquires or frees a later write.
func (c change) decide(l line, old, holder write) (write, error) {
	if c.finish != nil {
		if old.OperationID == "" || old.ProductID != c.product || old.MaintenanceLine != c.line {
			return write{}, problem{Code: "operation_not_found"}
		}
		if old.TaskID != c.finish.TaskID || c.operation != c.finish.OperationID ||
			(old.Finish != nil && *old.Finish != *c.finish) {
			return write{}, problem{Code: "finish_conflict"}
		}
		if old.Finish == nil {
			if holder.OperationID != old.OperationID {
				return write{}, problem{Code: "finish_conflict"}
			}
			old.Active, old.Finish = nil, c.finish
		}
		return old, nil
	}

	if old.OperationID != "" {
		if old.ProductID != c.product || old.MaintenanceLine != c.line ||
			(claim{old.TaskID, old.ActorID, old.RepositoryID, old.Action, old.ExpectedStartCommit}) != c.claim {
			return write{}, problem{Code: "operation_conflict"}
		}
		return old, nil
	}
	if holder.OperationID != "" {
		return write{}, problem{Code: "line_busy", ActorID: holder.ActorID, Action: holder.Action}
	}
	if c.claim.RepositoryID != l.RepositoryID || !version.MatchString(l.StartVersion) ||
		!commit.MatchString(l.StartCommit) || strings.Trim(l.StartCommit, "0") == "" || strings.TrimSpace(l.BaseBranch) == "" ||
		(c.claim.ExpectedStartCommit != "" && c.claim.ExpectedStartCommit != l.StartCommit) {
		return write{}, problem{Code: "baseline_mismatch"}
	}
	return write{
		OperationID: c.operation, ProductID: c.product, MaintenanceLine: c.line, Active: new(true),
		TaskID: c.claim.TaskID, ActorID: c.claim.ActorID, Action: c.claim.Action, RepositoryID: l.RepositoryID,
		ExpectedStartCommit: c.claim.ExpectedStartCommit, StartVersion: l.StartVersion, StartCommit: l.StartCommit, BaseBranch: l.BaseBranch,
	}, nil
}
