package task

import (
	"context"
	"errors"
	"net/http"
	"time"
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
	State              string                      `json:"state"`
	Outcome            string                      `json:"outcome,omitempty"`
	FinishConfirmation *CapacityFinishConfirmation `json:"finishConfirmation,omitempty"`
}

type CapacityFinishConfirmation struct {
	ID          string    `json:"id"`
	Outcome     string    `json:"outcome"`
	ConfirmedAt time.Time `json:"confirmedAt"`
}

// CapacityReceipt records Task's durable conclusion on the original execution.
type CapacityReceipt struct {
	OperationID string
	Outcome     string
	Stopped     bool
}

// CapacityMeasurement is supplied by the trusted measurement handoff after
// confirmation commits. Catalog verifies the actual protected volume facts.
type CapacityMeasurement struct {
	OperationID, ConfirmationID, BindingRevision string
	MeasuredAt                                   time.Time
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

func (f CapacityFinishConfirmation) valid() bool {
	_, offset := f.ConfirmedAt.Zone()
	return keyPattern.MatchString(f.ID) && capacityOutcome(f.Outcome) && !f.ConfirmedAt.IsZero() && offset == 0
}

func (f CapacityFinishConfirmation) matches(other *CapacityFinishConfirmation) bool {
	return other != nil && f.ID == other.ID && f.Outcome == other.Outcome && f.ConfirmedAt.Equal(other.ConfirmedAt)
}

type capacityFinishRequest struct {
	Phase          string `json:"phase"`
	Outcome        string `json:"outcome"`
	ConfirmationID string `json:"confirmationId,omitempty"`
}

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

// ConfirmFinish records termination without releasing capacity. On an
// unconfirmed result the caller must use Lookup on the original operation.
func (c *CapacityClient) ConfirmFinish(ctx context.Context, who Identity, op CapacityOperation, frozen CapacityBinding, receipt CapacityReceipt) (CapacityReservation, error) {
	if !frozen.valid() || receipt.OperationID != op.OperationID || !receipt.Stopped || !capacityOutcome(receipt.Outcome) {
		return CapacityReservation{}, ErrCapacityInvalidInput
	}
	row, err := c.Lookup(ctx, who, op, frozen)
	if err != nil {
		return CapacityReservation{}, err
	}
	if row.State == "held" {
		body := capacityFinishRequest{Phase: "confirm", Outcome: receipt.Outcome}
		row, err = c.exchange(ctx, who, op, frozen, http.MethodPost, body)
		if err != nil {
			return CapacityReservation{}, err
		}
	}
	if row.FinishConfirmation == nil || row.FinishConfirmation.Outcome != receipt.Outcome {
		return CapacityReservation{}, ErrCapacityUnconfirmed
	}
	return row, nil
}

// Settle is called only after the trusted host has measured the original volume
// for the committed confirmation. It never submits measurement values to Catalog.
func (c *CapacityClient) Settle(ctx context.Context, who Identity, op CapacityOperation, frozen CapacityBinding, confirmed CapacityFinishConfirmation, measurement CapacityMeasurement) (CapacityReservation, error) {
	if !frozen.valid() || !confirmed.valid() || measurement.OperationID != op.OperationID ||
		measurement.ConfirmationID != confirmed.ID || measurement.BindingRevision != frozen.BindingRevision ||
		!measurement.MeasuredAt.After(confirmed.ConfirmedAt) {
		return CapacityReservation{}, ErrCapacityInvalidInput
	}
	row, err := c.Lookup(ctx, who, op, frozen)
	if err != nil {
		return CapacityReservation{}, err
	}
	if !confirmed.matches(row.FinishConfirmation) {
		return CapacityReservation{}, ErrCapacityUnconfirmed
	}
	if row.State == "finishing" {
		body := capacityFinishRequest{Phase: "settle", Outcome: confirmed.Outcome, ConfirmationID: confirmed.ID}
		row, err = c.exchange(ctx, who, op, frozen, http.MethodPost, body)
		if err != nil {
			return CapacityReservation{}, err
		}
	}
	if row.State != "finished" || !confirmed.matches(row.FinishConfirmation) {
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
	finish, finishingRequest := body.(capacityFinishRequest)
	confirming := method == http.MethodPost && finishingRequest && finish.Phase == "confirm"
	if resp.StatusCode != http.StatusOK && !(method == http.MethodPut && resp.StatusCode == http.StatusCreated) &&
		!(confirming && resp.StatusCode == http.StatusAccepted) {
		return CapacityReservation{}, readCapacityProblem(resp)
	}
	var row CapacityReservation
	if readBackendJSON(resp.Body, &row) != nil || row.ProductID != op.ProductID || row.OperationID != op.OperationID ||
		row.RunnerID != op.RunnerID || !row.CapacityBinding.valid() ||
		(frozen != (CapacityBinding{}) && row.CapacityBinding != frozen) {
		return CapacityReservation{}, ErrCapacityUnconfirmed
	}
	confirmation := row.FinishConfirmation
	switch row.State {
	case "held":
		if method != http.MethodPost && row.Outcome == "" && confirmation == nil {
			return row, nil
		}
	case "finishing":
		if ((method != http.MethodPost && resp.StatusCode == http.StatusOK) || (confirming && resp.StatusCode == http.StatusAccepted)) &&
			row.Outcome == "" && confirmation != nil && confirmation.valid() {
			return row, nil
		}
	case "finished":
		if resp.StatusCode == http.StatusOK && confirmation != nil && confirmation.valid() && row.Outcome == confirmation.Outcome {
			return row, nil
		}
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
