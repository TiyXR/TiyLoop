package catalog

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"net/url"

	"github.com/gin-gonic/gin"
)

const enrollmentRoute = "/api/catalog/v1/products/:productId/enrollment"

// EnrollmentApproval is the host's verified authorization for one exact user,
// existing product association and local-development Runner. Origin is the
// public TiyLoop origin used by the browser.
type EnrollmentApproval struct {
	UserID   int64
	Product  ProductRegistration
	RunnerID string
	Origin   string
}

type enrollmentWriter interface {
	enroll(context.Context, int64, ProductRegistration, string) error
}

type enrollmentView struct {
	Product            reference `json:"product"`
	DevelopmentProject reference `json:"developmentProject"`
	Repository         reference `json:"repository"`
	Machine            reference `json:"machine"`
}

type enrollmentConfirmation struct {
	Confirmed    bool   `json:"confirmed"`
	ProjectID    string `json:"projectId"`
	RepositoryID string `json:"repositoryId"`
	RunnerID     string `json:"runnerId"`
}

type enrollmentResult struct {
	ProductID        string `json:"productId"`
	DefaultMachineID string `json:"defaultMachineId"`
}

// EnrollmentHandler mounts only the approved enrollment action. Use it in a
// separately authorized same-origin write host, with a Catalog write account.
func (c *StoredCatalog) EnrollmentHandler(approval EnrollmentApproval) (http.Handler, error) {
	if !c.ready() || approval.UserID <= 0 {
		return nil, ErrApprovalRequired
	}
	writer, ok := c.store.(enrollmentWriter)
	if !ok {
		return nil, ErrApprovalRequired
	}
	origin, err := url.Parse(approval.Origin)
	if err != nil || (origin.Scheme != "https" && origin.Scheme != "http") ||
		origin.Hostname() == "" || approval.Origin != origin.Scheme+"://"+origin.Host ||
		!approval.Product.valid() || !catalogSegment(approval.RunnerID) {
		return nil, ErrInvalidRegistration
	}

	crossOrigin := http.NewCrossOriginProtection()
	router := newQueryRouter()
	router.Match([]string{http.MethodGet, http.MethodPost}, enrollmentRoute, func(g *gin.Context) {
		g.Header("Cache-Control", "no-store")
		if g.Param("productId") != approval.Product.ID {
			failRead(g, ErrProductNotFound)
			return
		}
		post := g.Request.Method == http.MethodPost
		if post {
			origins := g.Request.Header.Values("Origin")
			if len(origins) != 1 || origins[0] != approval.Origin || g.Request.Host != origin.Host ||
				crossOrigin.Check(g.Request) != nil {
				fail(g, http.StatusForbidden, "origin_forbidden")
				return
			}
		}

		ctx, cancel := context.WithTimeout(g.Request.Context(), c.upstream.timeout)
		defer cancel()
		caller, err := c.upstream.resolveBrowserCaller(g.Request.WithContext(ctx))
		if err != nil {
			failRead(g, err)
			return
		}
		if caller.UserID != approval.UserID {
			failEnrollment(g, ErrApprovalRequired)
			return
		}

		if post && !checkEnrollmentConfirmation(g, approval) {
			return
		}
		view, err := c.inspectEnrollment(ctx, caller, approval)
		if err != nil {
			failEnrollment(g, err)
			return
		}
		if !post {
			g.JSON(http.StatusOK, view)
			return
		}
		if err := writer.enroll(ctx, caller.UserID, approval.Product, approval.RunnerID); err != nil {
			failEnrollment(g, err)
			return
		}
		g.JSON(http.StatusOK, enrollmentResult{ProductID: approval.Product.ID, DefaultMachineID: approval.RunnerID})
	})
	return router, nil
}

func checkEnrollmentConfirmation(g *gin.Context, approval EnrollmentApproval) bool {
	contentType, _, err := mime.ParseMediaType(g.GetHeader("Content-Type"))
	if err != nil || contentType != "application/json" {
		fail(g, http.StatusBadRequest, "invalid_enrollment_confirmation")
		return false
	}

	var confirmation enrollmentConfirmation
	decoder := json.NewDecoder(http.MaxBytesReader(g.Writer, g.Request.Body, 2048))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&confirmation) != nil || decoder.Decode(new(json.RawMessage)) != io.EOF || !confirmation.Confirmed {
		fail(g, http.StatusBadRequest, "invalid_enrollment_confirmation")
		return false
	}
	if confirmation.ProjectID != approval.Product.ProjectID || confirmation.RepositoryID != approval.Product.RepositoryID ||
		confirmation.RunnerID != approval.RunnerID {
		failEnrollment(g, ErrProductImportConflict)
		return false
	}
	return true
}

func (c *StoredCatalog) inspectEnrollment(ctx context.Context, caller Caller, approval EnrollmentApproval) (enrollmentView, error) {
	input := approval.Product
	project, err := c.upstream.project(ctx, caller, input.ProjectID)
	if err != nil {
		return enrollmentView{}, err
	}
	if !project.hasWritableMember(caller.UserID) {
		return enrollmentView{}, ErrApprovalRequired
	}
	repository, err := c.upstream.boundRepository(ctx, caller, project.ID, input.RepositoryID)
	if errors.Is(err, ErrProductNotFound) {
		return enrollmentView{}, errInvalidBinding
	}
	if err != nil {
		return enrollmentView{}, err
	}
	runner, err := c.upstream.ownedRunner(ctx, caller, approval.RunnerID)
	if err != nil {
		return enrollmentView{}, err
	}
	current, err := c.store.product(ctx, input.ID)
	switch {
	case err == nil && !current.matches(input):
		return enrollmentView{}, ErrProductImportConflict
	case err != nil && !errors.Is(err, ErrProductNotFound):
		return enrollmentView{}, err
	}

	return enrollmentView{
		Product:            reference{ID: input.ID, Name: input.Name},
		DevelopmentProject: project.reference,
		Repository:         repository.reference,
		Machine:            runner.reference,
	}, nil
}

func failEnrollment(g *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrApprovalRequired):
		fail(g, http.StatusForbidden, "enrollment_forbidden")
	case errors.Is(err, ErrProductImportConflict):
		fail(g, http.StatusConflict, "enrollment_conflict")
	default:
		failRead(g, err)
	}
}
