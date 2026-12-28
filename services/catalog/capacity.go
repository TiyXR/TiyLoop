package catalog

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

const capacityRoute = "/internal/catalog/v1/products/:productId/capacity-reservations/:operationId"

var errCapacityForbidden = errors.New("catalog: capacity development permission required")

type capacityStore interface {
	capacity(context.Context, string) (capacityReservation, error)
	reserveCapacity(context.Context, capacityReservation, string, func() (capacityUsage, error)) (capacityReservation, bool, error)
	finishCapacity(context.Context, capacityReservation, capacityFinishRequest, func(capacityReservation) (capacityUsage, error)) (capacityReservation, error)
}

// WithTaskCapacity opts the Task-only listener into reservations for one
// approved product. The listener must authenticate the Task service.
func (c *StoredCatalog) WithTaskCapacity(productID string) (*StoredCatalog, error) {
	if !productSegment(productID) || !filepath.IsAbs(c.readinessFile) {
		return nil, errors.New("catalog: capacity requires an approved product and absolute readiness file path")
	}
	if _, ok := c.store.(capacityStore); !ok {
		return nil, errors.New("catalog: capacity requires a reservation store")
	}
	configured := *c
	configured.capacityProductID = productID
	return &configured, nil
}

func (c *StoredCatalog) registerCapacity(router *gin.Engine, resolve ResolveCaller) {
	store := c.store.(capacityStore)
	actions := []struct{ method, path string }{
		{http.MethodPut, capacityRoute},
		{http.MethodGet, capacityRoute},
		{http.MethodPost, capacityRoute + "/finish"},
	}
	for _, action := range actions {
		router.Handle(action.method, action.path, verifiedRoute(resolve, c.upstream.timeout, true,
			func(g *gin.Context, ctx context.Context, caller Caller) {
				c.handleCapacity(g, ctx, caller, store)
			}))
	}
}

func (c *StoredCatalog) handleCapacity(g *gin.Context, ctx context.Context, caller Caller, store capacityStore) {
	productID, operationID := g.Param("productId"), g.Param("operationId")
	if productID != c.capacityProductID {
		failRead(g, ErrProductNotFound)
		return
	}
	if !productSegment(operationID) {
		fail(g, http.StatusBadRequest, "invalid_capacity_request")
		return
	}
	product, project, err := c.readableProject(ctx, caller, productID)
	if err != nil {
		failRead(g, err)
		return
	}
	if g.Request.Method == http.MethodPut {
		var input struct {
			RunnerID   string `json:"runnerId"`
			TemplateID string `json:"templateId"`
		}
		if !decodeCapacityRequest(g, &input) || !catalogSegment(input.RunnerID) || !productSegment(input.TemplateID) {
			fail(g, http.StatusBadRequest, "invalid_capacity_request")
			return
		}
		request := capacityReservation{
			OperationID: operationID, UserID: caller.UserID, ProductID: productID, ProjectID: project.ID,
			RunnerID: input.RunnerID, TemplateID: input.TemplateID,
		}
		result, created, err := c.reserveCapacity(ctx, caller, store, product, project, request)
		status := http.StatusOK
		if created {
			status = http.StatusCreated
		}
		respondCapacity(g, status, result, err)
		return
	}

	result, err := store.capacity(ctx, operationID)
	if err == nil && !result.accessible(caller.UserID, productID, project.ID) {
		err = errCapacityNotFound
	}
	if err != nil {
		respondCapacity(g, http.StatusOK, result, err)
		return
	}
	status := http.StatusOK
	if g.Request.Method == http.MethodPost {
		var input capacityFinishRequest
		if !decodeCapacityRequest(g, &input) || !input.valid() {
			fail(g, http.StatusBadRequest, "invalid_capacity_request")
			return
		}
		result, err = store.finishCapacity(ctx, result, input, c.capacitySettlement)
		if result.State == "finishing" && input.Phase == "confirm" {
			status = http.StatusAccepted
		}
	}
	respondCapacity(g, status, result, err)
}

func (c *StoredCatalog) reserveCapacity(ctx context.Context, caller Caller, store capacityStore, product productRecord, project nativeProject, input capacityReservation) (capacityReservation, bool, error) {
	result, err := store.capacity(ctx, input.OperationID)
	switch {
	case err == nil:
		return result, false, result.replay(input)
	case !errors.Is(err, errCapacityNotFound):
		return result, false, err
	case !project.hasWritableMember(caller.UserID):
		return result, false, errCapacityForbidden
	}
	bindings, _, err := c.store.bindings(ctx, caller.UserID)
	if err != nil {
		return result, false, err
	}
	if !slices.Contains(bindings, input.RunnerID) {
		return result, false, errCapacityNotReady
	}
	repositoryID := referenceID(product.RepositoryID)
	if !catalogSegment(repositoryID) {
		return result, false, errRepositoryUnconfigured
	}
	if _, err := c.upstream.boundRepository(ctx, caller, project.ID, repositoryID); err != nil {
		if errors.Is(err, ErrProductNotFound) {
			err = errInvalidBinding
		}
		return result, false, err
	}
	runners, err := c.upstream.runners(ctx, caller, project.ID)
	if err != nil {
		return result, false, err
	}
	idx := slices.IndexFunc(runners, func(r nativeRunner) bool {
		return r.ID == input.RunnerID && r.OwnerID == caller.UserID
	})
	if idx < 0 {
		return result, false, errCapacityNotReady
	}
	runner := runners[idx]
	current := func() *readinessRecord {
		return loadReadinessFile(c.readinessFile).forProduct(input.UserID, input.ProductID, input.ProjectID)
	}
	initial := current()
	if !readyCapacity(initial, runner, input.TemplateID) {
		return result, false, errCapacityNotReady
	}
	input.VolumeID, input.BindingRevision, input.BudgetBytes = initial.Binding.VolumeID, initial.Binding.BindingRevision, initial.Binding.BudgetBytes
	input.Directory, input.AccountRef = initial.Binding.Directory, initial.Binding.AccountRef

	return store.reserveCapacity(ctx, input, repositoryID, func() (capacityUsage, error) {
		record := current()
		if !readyCapacity(record, runner, input.TemplateID) || record.Binding != initial.Binding {
			return capacityUsage{}, errCapacityNotReady
		}
		return record.capacityUsage(), nil
	})
}

func readyCapacity(record *readinessRecord, runner nativeRunner, templateID string) bool {
	return record != nil && record.Binding.TemplateID == templateID &&
		catalogSegment(record.Binding.BindingRevision) && len(record.Binding.VolumeID) <= 128 &&
		strings.TrimSpace(record.Binding.VolumeID) == record.Binding.VolumeID &&
		record.Facts.ReservedBytes != nil && *record.Facts.ReservedBytes == 0 &&
		runner.machine(record).State == "selectable"
}

func (c *StoredCatalog) capacitySettlement(original capacityReservation) (capacityUsage, error) {
	record := loadReadinessFile(c.readinessFile).forProduct(original.UserID, original.ProductID, original.ProjectID)
	if !record.matchesBinding(original.UserID, original.RunnerID, time.Now()) ||
		record.Binding.VolumeID != original.VolumeID || record.Binding.BindingRevision != original.BindingRevision ||
		record.Binding.Directory != original.Directory || record.Binding.AccountRef != original.AccountRef ||
		record.Binding.TemplateID != original.TemplateID || record.Binding.BudgetBytes != original.BudgetBytes ||
		record.Facts.SettledOperationID != original.OperationID ||
		record.Facts.SettlementConfirmationID != original.FinishConfirmationID ||
		record.Facts.UsedBytes == nil || record.Facts.ReservedBytes == nil || *record.Facts.ReservedBytes != 0 {
		return capacityUsage{}, errCapacityFinish
	}
	return record.capacityUsage(), nil
}

func (r *readinessRecord) capacityUsage() capacityUsage {
	return capacityUsage{measuredAt: r.Facts.MeasuredAt.UnixMicro(), usedBytes: *r.Facts.UsedBytes}
}

type capacityFinishRequest struct {
	Phase          string `json:"phase"`
	Outcome        string `json:"outcome"`
	ConfirmationID string `json:"confirmationId"`
}

func (r capacityFinishRequest) valid() bool {
	if r.Outcome != "not_started" && r.Outcome != "stopped" {
		return false
	}
	switch r.Phase {
	case "confirm":
		return r.ConfirmationID == ""
	case "settle":
		return productSegment(r.ConfirmationID)
	default:
		return false
	}
}

type capacityFinishConfirmation struct {
	ID          string    `json:"id"`
	Outcome     string    `json:"outcome"`
	ConfirmedAt time.Time `json:"confirmedAt"`
}

func decodeCapacityRequest(g *gin.Context, into any) bool {
	mediaType, _, err := mime.ParseMediaType(g.GetHeader("Content-Type"))
	if err != nil || mediaType != "application/json" {
		return false
	}
	decoder := json.NewDecoder(http.MaxBytesReader(g.Writer, g.Request.Body, 2048))
	decoder.DisallowUnknownFields()
	return decoder.Decode(into) == nil && decoder.Decode(new(json.RawMessage)) == io.EOF
}

func respondCapacity(g *gin.Context, status int, row capacityReservation, err error) {
	switch {
	case err == nil:
		response := struct {
			capacityReservation
			Outcome            string                      `json:"outcome,omitempty"`
			FinishConfirmation *capacityFinishConfirmation `json:"finishConfirmation,omitempty"`
		}{capacityReservation: row}
		if row.State == "finished" {
			response.Outcome = row.Outcome
		}
		if row.FinishConfirmationID != "" {
			response.FinishConfirmation = &capacityFinishConfirmation{
				ID: row.FinishConfirmationID, Outcome: row.Outcome, ConfirmedAt: time.UnixMicro(row.FinishConfirmedAt).UTC(),
			}
		}
		g.JSON(status, response)
	case errors.Is(err, errCapacityNotFound):
		fail(g, http.StatusNotFound, "capacity_reservation_not_found")
	case errors.Is(err, errCapacityForbidden):
		fail(g, http.StatusForbidden, "development_forbidden")
	case errors.Is(err, errCapacityNotReady):
		fail(g, http.StatusConflict, "capacity_not_ready")
	case errors.Is(err, errCapacityVolumeBusy):
		fail(g, http.StatusConflict, "capacity_volume_busy")
	case errors.Is(err, errCapacityConflict):
		fail(g, http.StatusConflict, "capacity_operation_conflict")
	case errors.Is(err, errCapacityFinish):
		fail(g, http.StatusConflict, "capacity_finish_unverified")
	default:
		failRead(g, err)
	}
}
