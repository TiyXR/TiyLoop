package task

import (
	"context"
	"errors"
	"net/http"
)

var (
	ErrCapacityInvalidInput = errors.New("invalid capacity operation, binding or receipt")
	ErrCapacityUnconfirmed  = errors.New("capacity reservation could not be confirmed")
)

// CapacityClient uses the existing Catalog task-internal HTTPS listener.
type CapacityClient struct{ client *Client }

func NewCapacityClient(origin string, transport *http.Transport) (*CapacityClient, error) {
	client, err := newTaskMTLSClient(origin, transport)
	if err != nil {
		return nil, err
	}
	return &CapacityClient{client}, nil
}

// CapacityOperation is the saved Task request. Catalog binds it to the
// delegated session and remembers the runner and template on its side.
type CapacityOperation struct {
	ProductID, OperationID, ActorID, RunnerID, TemplateID string
}

type CapacityBinding struct {
	BindingRevision string `json:"bindingRevision"`
	BudgetBytes     uint64 `json:"budgetBytes"`
}

type CapacityReservation struct {
	ProductID   string `json:"productId"`
	OperationID string `json:"operationId"`
	RunnerID    string `json:"runnerId"`
	CapacityBinding
	State   string `json:"state"`
	Outcome string `json:"outcome,omitempty"`
}

// CapacityReceipt records Task's conclusion on the original execution.
// Catalog separately verifies its operation-specific settlement measurement.
type CapacityReceipt struct {
	OperationID string
	Outcome     string
	Stopped     bool
}

type CapacityProblem struct {
	Status int    `json:"-"`
	Code   string `json:"code"`
}

func (p *CapacityProblem) Error() string { return p.Code }

func (o CapacityOperation) valid(who Identity) bool {
	return who.Catalog != nil && releaseID(o.ActorID) && who.Actor == o.ActorID &&
		keyPattern.MatchString(o.ProductID) && keyPattern.MatchString(o.OperationID) &&
		segment(o.RunnerID) && keyPattern.MatchString(o.TemplateID)
}

func (o CapacityOperation) path() string {
	return "/internal/catalog/v1/products/" + o.ProductID + "/capacity-reservations/" + o.OperationID
}

func (b CapacityBinding) valid() bool { return segment(b.BindingRevision) && b.BudgetBytes > 0 }

func capacityOutcome(value string) bool { return value == "not_started" || value == "stopped" }

// Reserve sends only the persisted runner and template choice. An uncertain
// response must be recovered with Lookup on the same operation.
func (c *CapacityClient) Reserve(ctx context.Context, who Identity, op CapacityOperation) (CapacityReservation, error) {
	body := struct {
		RunnerID   string `json:"runnerId"`
		TemplateID string `json:"templateId"`
	}{op.RunnerID, op.TemplateID}
	return c.exchange(ctx, who, op, CapacityBinding{}, http.MethodPut, body)
}

// Lookup uses the exact original user and operation. Supply the full frozen
// binding if it was saved, or the zero value to recover a missing receipt.
func (c *CapacityClient) Lookup(ctx context.Context, who Identity, op CapacityOperation, frozen CapacityBinding) (CapacityReservation, error) {
	if frozen != (CapacityBinding{}) && !frozen.valid() {
		return CapacityReservation{}, ErrCapacityInvalidInput
	}
	return c.exchange(ctx, who, op, frozen, http.MethodGet, nil)
}

func (c *CapacityClient) Finish(ctx context.Context, who Identity, op CapacityOperation, frozen CapacityBinding, receipt CapacityReceipt) (CapacityReservation, error) {
	if !frozen.valid() || receipt.OperationID != op.OperationID || !receipt.Stopped || !capacityOutcome(receipt.Outcome) {
		return CapacityReservation{}, ErrCapacityInvalidInput
	}
	row, err := c.Lookup(ctx, who, op, frozen)
	if err != nil {
		return CapacityReservation{}, err
	}
	if row.State == "held" {
		body := struct {
			Outcome string `json:"outcome"`
		}{receipt.Outcome}
		row, err = c.exchange(ctx, who, op, frozen, http.MethodPost, body)
		if err != nil {
			return CapacityReservation{}, err
		}
	}
	if row.State != "finished" || row.Outcome != receipt.Outcome {
		return CapacityReservation{}, ErrCapacityUnconfirmed
	}
	return row, nil
}

func (c *CapacityClient) exchange(ctx context.Context, who Identity, op CapacityOperation, frozen CapacityBinding, method string, body any) (CapacityReservation, error) {
	if !op.valid(who) {
		return CapacityReservation{}, ErrCapacityInvalidInput
	}
	path := op.path()
	if method == http.MethodPost {
		path += "/finish"
	}
	resp, err := c.client.send(ctx, func(req *http.Request) error {
		req.GetBody = nil
		return who.Catalog(req)
	}, method, path, body)
	if err != nil {
		return CapacityReservation{}, ErrCapacityUnconfirmed
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK && !(method == http.MethodPut && resp.StatusCode == http.StatusCreated) {
		return CapacityReservation{}, readCapacityProblem(resp)
	}
	var row CapacityReservation
	if readBackendJSON(resp.Body, &row) != nil || row.ProductID != op.ProductID || row.OperationID != op.OperationID ||
		row.RunnerID != op.RunnerID || !row.CapacityBinding.valid() ||
		(frozen != (CapacityBinding{}) && row.CapacityBinding != frozen) {
		return CapacityReservation{}, ErrCapacityUnconfirmed
	}
	if (row.State == "held" && row.Outcome == "") ||
		(resp.StatusCode == http.StatusOK && row.State == "finished" && capacityOutcome(row.Outcome)) {
		return row, nil
	}
	return CapacityReservation{}, ErrCapacityUnconfirmed
}

func readCapacityProblem(resp *http.Response) error {
	p := &CapacityProblem{Status: resp.StatusCode}
	if readBackendJSON(resp.Body, p) != nil {
		return ErrCapacityUnconfirmed
	}
	switch p.Status {
	case http.StatusBadRequest:
		if p.Code == "invalid_capacity_request" {
			return p
		}
	case http.StatusUnauthorized:
		if p.Code == "authentication_required" {
			return p
		}
	case http.StatusForbidden:
		if p.Code == "development_forbidden" {
			return p
		}
	case http.StatusNotFound:
		if p.Code == "capacity_reservation_not_found" || p.Code == "product_not_found" {
			return p
		}
	case http.StatusConflict:
		switch p.Code {
		case "capacity_not_ready", "capacity_volume_busy", "capacity_operation_conflict", "capacity_finish_unverified":
			return p
		}
	}
	return ErrCapacityUnconfirmed
}
