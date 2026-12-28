package catalog

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const readinessFileLimit = 16 << 10

// Both halves of the trusted record are scoped to the same approved binding.
type readinessScope struct {
	UserID          int64  `json:"userId"`
	ProductID       string `json:"productId"`
	ProjectID       string `json:"projectId"`
	RunnerID        string `json:"runnerId"`
	BindingRevision string `json:"bindingRevision"`
	Directory       string `json:"directory"`
	VolumeID        string `json:"volumeId"`
	AccountRef      string `json:"accountRef"`
}

type readinessRecord struct {
	Binding struct {
		readinessScope
		QuotaBytes  uint64 `json:"quotaBytes"`
		BudgetBytes uint64 `json:"budgetBytes"`
		TemplateID  string `json:"templateId,omitempty"`
	} `json:"binding"`
	Facts struct {
		readinessScope
		RootMatch                *bool     `json:"rootMatch"`
		DirectoryReady           *bool     `json:"directoryReady"`
		CallerFreeBytes          *uint64   `json:"callerFreeBytes"`
		UsedBytes                *uint64   `json:"usedBytes"`
		ReservedBytes            *uint64   `json:"reservedBytes"`
		MeasuredAt               time.Time `json:"measuredAt"`
		ExpiresAt                time.Time `json:"expiresAt"`
		SettledOperationID       string    `json:"settledOperationId,omitempty"`
		SettlementConfirmationID string    `json:"settlementConfirmationId,omitempty"`
	} `json:"facts"`
}

func loadReadinessFile(path string) *readinessRecord {
	if !filepath.IsAbs(path) {
		return nil
	}
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > readinessFileLimit {
		return nil
	}
	file, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer file.Close()

	data, err := io.ReadAll(io.LimitReader(file, readinessFileLimit+1))
	if err != nil || len(data) > readinessFileLimit {
		return nil
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var record readinessRecord
	if decoder.Decode(&record) != nil || decoder.Decode(new(json.RawMessage)) != io.EOF {
		return nil
	}
	return &record
}

func (r *readinessRecord) forProduct(userID int64, productID, projectID string) *readinessRecord {
	if r == nil || r.Binding.UserID != userID || r.Binding.ProductID != productID || r.Binding.ProjectID != projectID {
		return nil
	}
	return r
}

func (r *readinessRecord) matchesBinding(userID int64, runnerID string, now time.Time) bool {
	if r == nil {
		return false
	}
	scope := r.Binding.readinessScope
	return scope == r.Facts.readinessScope && scope.UserID == userID && scope.RunnerID == runnerID &&
		strings.TrimSpace(scope.BindingRevision) != "" && strings.TrimSpace(scope.Directory) != "" &&
		strings.TrimSpace(scope.VolumeID) != "" && strings.TrimSpace(scope.AccountRef) != "" &&
		!r.Facts.MeasuredAt.IsZero() && !r.Facts.MeasuredAt.After(now) && r.Facts.ExpiresAt.After(now)
}

type currentMachineCapacity struct {
	TemplateID      string `json:"templateId"`
	BindingRevision string `json:"bindingRevision"`
	BudgetBytes     uint64 `json:"budgetBytes"`
}

func (r *readinessRecord) currentCapacity() *currentMachineCapacity {
	if r == nil || !productSegment(r.Binding.TemplateID) || !catalogSegment(r.Binding.BindingRevision) || r.Binding.BudgetBytes == 0 {
		return nil
	}
	return &currentMachineCapacity{
		TemplateID: r.Binding.TemplateID, BindingRevision: r.Binding.BindingRevision, BudgetBytes: r.Binding.BudgetBytes,
	}
}

func (r *readinessRecord) workspaceCheck() readinessCheck {
	root, directory := r.Facts.RootMatch, r.Facts.DirectoryReady
	switch {
	case root == nil || directory == nil:
		return checkUnknown
	default:
		return knownCheck(*root && *directory)
	}
}

func (r *readinessRecord) spaceCheck() readinessCheck {
	quota, budget := r.Binding.QuotaBytes, r.Binding.BudgetBytes
	free, used, reserved := r.Facts.CallerFreeBytes, r.Facts.UsedBytes, r.Facts.ReservedBytes
	if quota == 0 || budget == 0 || free == nil || used == nil || reserved == nil {
		return checkUnknown
	}
	// Compare before subtracting. Physical free bytes already exclude used space.
	if *used > quota || *reserved > quota-*used || *reserved > *free {
		return checkUnavailable
	}
	return knownCheck(budget <= quota-*used-*reserved && budget <= *free-*reserved)
}
