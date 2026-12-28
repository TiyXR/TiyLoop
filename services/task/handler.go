package task

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"reflect"
	"regexp"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type Identity struct {
	Actor              string
	Catalog, LoopForge Delegation
}

type Input struct {
	Description        string   `json:"description"`
	AcceptanceCriteria []string `json:"acceptanceCriteria"`
	MaintenanceLine    string   `json:"maintenanceLine"`
	ExecutionBindingID string   `json:"executionBindingId,omitempty"`
}

type Selection struct {
	ProductID, ProjectID, RepositoryID, MachineID, MaintenanceLine string
}

// ReadOnlyPlan is the approved fixture's fixed execution context. The provider
// must verify the actual candidate enforces read-only checkout and execution,
// intended user and machine, usable account/work directory and single-volume
// capacity. A request body or a demo Catalog response cannot supply this plan.
type ReadOnlyPlan struct {
	StartVersion, StartCommit, WorkflowID, ResultNode, ArtifactName string
	WorkflowVersion                                                 int
	NativeUserID                                                    int64
}

// StopObservation names the exact original run and terminal revision. An
// engine status alone does not prove the execution can no longer write.
type StopObservation struct {
	TaskID, IssueID, NativeTaskID, RunID string
	Selection                            Selection
	Revision                             int
	Outcome                              string
}

type Result struct {
	Summary string `json:"summary"`
}

type view struct {
	ID        string `json:"id"`
	URL       string `json:"url"`
	ProductID string `json:"productId"`
	Input
	Status        string     `json:"status"`
	StartVersion  string     `json:"startVersion,omitempty"`
	Blocker       string     `json:"blocker,omitempty"`
	Result        *Result    `json:"result,omitempty"`
	LastCheckedAt *time.Time `json:"lastCheckedAt,omitempty"`
}

type Settings struct {
	Catalog, LoopForge *Client
	Authenticate       func(*http.Request) (Identity, error)
	// VerifyReadOnly is absent until the integration has a verified fixture.
	// It must return false for all repository-writing workflows.
	VerifyReadOnly func(context.Context, Identity, Selection) (ReadOnlyPlan, bool)
	// VerifyStopped requires independent stop evidence for this exact execution.
	// The default host leaves it unset until that evidence is available.
	VerifyStopped func(context.Context, Identity, StopObservation) bool
}

type service struct {
	Settings
	store storage
	now   func() time.Time
}

func NewHandler(store *Store, settings Settings) http.Handler {
	return newHandler(store, settings, time.Now)
}

func newHandler(store storage, settings Settings, now func() time.Time) http.Handler {
	s := service{Settings: settings, store: store, now: now}
	router := gin.New()
	router.Use(func(c *gin.Context) { c.Header("Cache-Control", "no-store") })
	router.POST("/api/task/v1/products/:productId/requirements", s.submit)
	router.GET("/api/task/v1/tasks/:taskId", s.get)
	return router
}

var (
	linePattern    = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+$`)
	versionPattern = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+\.[0-9]+$`)
	keyPattern     = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,128}$`)
	commitPattern  = regexp.MustCompile(`^(?:[a-f0-9]{40}|[a-f0-9]{64})$`)
)

func taskURL(id string) string { return "/api/task/v1/tasks/" + id }

const pendingSubmissionWindow = 30 * time.Second

func (d data) awaitingUnsentRetry(now time.Time) bool {
	return d.canBeginWrite("creating_issue") && !d.NextCheck.After(now)
}

func (s service) reply(c *gin.Context, status int, row record) {
	d := row.Data
	if d.awaitingUnsentRetry(s.now()) {
		d.Status, d.Blocker = "blocked", "submission_not_dispatched"
	}
	c.JSON(status, view{
		ID: row.ID, URL: taskURL(row.ID), ProductID: row.ProductID, Input: d.Request,
		Status: d.Status, StartVersion: d.Plan.StartVersion, Blocker: d.Blocker,
		Result: d.Result, LastCheckedAt: d.CheckedAt,
	})
}

func fail(c *gin.Context, status int, code string) { c.JSON(status, gin.H{"code": code}) }

func (s service) actor(c *gin.Context) (Identity, bool) {
	if s.Authenticate != nil {
		who, err := s.Authenticate(c.Request)
		if err == nil && segment(who.Actor) {
			return who, true
		}
	}
	fail(c, http.StatusUnauthorized, "authentication_required")
	return Identity{}, false
}

func decodeInput(body json.RawMessage, input *Input) bool {
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(input); err != nil {
		return false
	}
	input.Description = strings.TrimSpace(input.Description)
	if input.Description == "" || len(input.Description) > 16000 ||
		!linePattern.MatchString(input.MaintenanceLine) || len(input.MaintenanceLine) > 40 ||
		(input.ExecutionBindingID != "" && !segment(input.ExecutionBindingID)) ||
		len(input.AcceptanceCriteria) > 50 {
		return false
	}
	if input.AcceptanceCriteria == nil {
		input.AcceptanceCriteria = []string{}
	}
	for i, criterion := range input.AcceptanceCriteria {
		input.AcceptanceCriteria[i] = strings.TrimSpace(criterion)
		if input.AcceptanceCriteria[i] == "" || len(input.AcceptanceCriteria[i]) > 1000 {
			return false
		}
	}
	return true
}

func decodeRecovery(fields map[string]json.RawMessage) (continueIfUnsent, valid bool) {
	var mode string
	if json.Unmarshal(fields["mode"], &mode) != nil || mode != "recover" {
		return false, false
	}
	for key, value := range fields {
		switch key {
		case "mode":
		case "continueIfUnsent":
			switch string(value) {
			case "true":
				continueIfUnsent = true
			case "false":
			default:
				return false, false
			}
		default:
			return false, false
		}
	}
	return continueIfUnsent, true
}

func (s service) authorize(c *gin.Context, who Identity, product string, write bool) (catalogContext, bool) {
	scope, err := s.Catalog.catalog(c.Request.Context(), who, product)
	if err != nil {
		failCatalog(c, err, write)
		return scope, false
	}
	if write && !scope.CanDevelop {
		fail(c, http.StatusForbidden, "development_forbidden")
		return scope, false
	}
	return scope, true
}

func failCatalog(c *gin.Context, err error, newSubmission bool) {
	var status backendStatus
	switch {
	case errors.As(err, &status) && status == http.StatusUnauthorized:
		fail(c, http.StatusUnauthorized, "authentication_required")
	case status == http.StatusNotFound || status == http.StatusForbidden:
		code := "task_not_found"
		if newSubmission {
			code = "product_not_found"
		}
		fail(c, http.StatusNotFound, code)
	case status == http.StatusConflict:
		fail(c, http.StatusConflict, "development_context_blocked")
	default:
		fail(c, http.StatusServiceUnavailable, "catalog_unavailable")
	}
}

func (s service) submit(c *gin.Context) {
	who, ok := s.actor(c)
	if !ok {
		return
	}
	product, key := c.Param("productId"), c.GetHeader("Idempotency-Key")
	var body json.RawMessage
	var fields map[string]json.RawMessage
	decoder := json.NewDecoder(http.MaxBytesReader(c.Writer, c.Request.Body, 32<<10))
	if !segment(product) || !keyPattern.MatchString(key) || decoder.Decode(&body) != nil ||
		decoder.Decode(new(any)) != io.EOF || json.Unmarshal(body, &fields) != nil || fields == nil {
		fail(c, http.StatusBadRequest, "invalid_submission")
		return
	}
	if _, recovering := fields["mode"]; recovering {
		continueIfUnsent, valid := decodeRecovery(fields)
		if !valid {
			fail(c, http.StatusBadRequest, "invalid_submission")
			return
		}
		s.recoverSubmission(c, who, product, key, continueIfUnsent)
		return
	}
	var input Input
	if !decodeInput(body, &input) {
		fail(c, http.StatusBadRequest, "invalid_submission")
		return
	}
	scope, ok := s.authorize(c, who, product, true)
	if !ok {
		return
	}
	id := rand.Text()
	ctx := c.Request.Context()
	row, err := s.store.create(ctx, record{
		ID: id, Actor: who.Actor, ProductID: product, Key: key, Revision: 1,
		Data: data{Request: input, Status: "accepted", NextCheck: s.now().Add(pendingSubmissionWindow)},
	})
	if err != nil {
		fail(c, http.StatusServiceUnavailable, "task_unavailable")
		return
	}
	if row.ID != id {
		if !reflect.DeepEqual(row.Data.Request, input) {
			fail(c, http.StatusConflict, "submission_key_conflict")
			return
		}
		s.reply(c, http.StatusOK, row)
		return
	}
	s.start(ctx, who, scope, row)
	s.replySaved(c, http.StatusCreated, row.ID)
}

func (s service) recoverSubmission(c *gin.Context, who Identity, product, key string, continueIfUnsent bool) {
	ctx := c.Request.Context()
	row, err := s.store.findSubmission(ctx, who.Actor, product, key)
	if errors.Is(err, errMissing) {
		fail(c, http.StatusNotFound, "task_not_found")
		return
	}
	if err != nil {
		fail(c, http.StatusServiceUnavailable, "task_unavailable")
		return
	}
	if !continueIfUnsent {
		s.readTask(c, who, row)
		return
	}
	scope, ok := s.authorize(c, who, row.ProductID, false)
	if !ok {
		return
	}
	if !row.Data.awaitingUnsentRetry(s.now()) {
		s.reply(c, http.StatusOK, s.refresh(ctx, who, row, scope.DevelopmentProject.ID))
		return
	}
	if !scope.CanDevelop {
		fail(c, http.StatusForbidden, "development_forbidden")
		return
	}
	// Claim the original row before resuming. The revision fences an older
	// submitter as well as another recovery of the same submission.
	row.Data.NextCheck = s.now().Add(pendingSubmissionWindow)
	if s.save(ctx, &row) {
		s.start(ctx, who, scope, row)
	}
	s.replySaved(c, http.StatusOK, row.ID)
}

func (s service) replySaved(c *gin.Context, status int, id string) {
	ctx := c.Request.Context()
	saved, err := s.store.find(ctx, id)
	if err != nil {
		fail(c, http.StatusServiceUnavailable, "task_unavailable")
		return
	}
	if status == http.StatusCreated {
		c.Header("Location", taskURL(id))
	}
	s.reply(c, status, saved)
}

func (s service) get(c *gin.Context) {
	who, ok := s.actor(c)
	if !ok {
		return
	}
	id := c.Param("taskId")
	if !segment(id) {
		fail(c, http.StatusNotFound, "task_not_found")
		return
	}
	ctx := c.Request.Context()
	row, err := s.store.find(ctx, id)
	if errors.Is(err, errMissing) {
		fail(c, http.StatusNotFound, "task_not_found")
		return
	}
	if err != nil {
		fail(c, http.StatusServiceUnavailable, "task_unavailable")
		return
	}
	s.readTask(c, who, row)
}

func (s service) readTask(c *gin.Context, who Identity, row record) {
	ctx := c.Request.Context()
	project, err := s.Catalog.catalogReadProject(ctx, who, row.ProductID)
	if err != nil {
		failCatalog(c, err, false)
		return
	}
	s.reply(c, http.StatusOK, s.refresh(ctx, who, row, project))
}
