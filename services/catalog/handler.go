package catalog

import (
	"cmp"
	"context"
	"errors"
	"net/http"
	"slices"
	"time"

	"github.com/gin-gonic/gin"
)

const route = "/api/catalog/v1/products/:productId/development-context"

var (
	// ErrAuthenticationRequired denotes an absent, expired or invalid user session or delegation.
	ErrAuthenticationRequired = errors.New("catalog: authentication required")
	// ErrProductNotFound covers both missing and invisible products.
	ErrProductNotFound = errors.New("catalog: product not found")

	errProjectUnconfigured    = errors.New("catalog: development project unconfigured")
	errRepositoryUnconfigured = errors.New("catalog: repository unconfigured")
	errInvalidBinding         = errors.New("catalog: invalid development binding")
)

type Caller struct {
	UserID int64
	// LoopForgeSession is the native signed session verified for this exact user.
	LoopForgeSession string
}

// ResolveCaller is supplied by the trusted application entry point. It verifies
// the current session, or the Task service identity and its user delegation.
type ResolveCaller func(*http.Request) (Caller, error)

type ProductScope struct {
	ProjectID        string
	RepositoryID     string
	LocalRunnerIDs   []string // Current user's bindings for local development only.
	DefaultMachineID string
}

// LookupProduct returns a scope only after verifying product visibility for userID.
type LookupProduct func(ctx context.Context, userID int64, productID string) (ProductScope, error)

type reference struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type machine struct {
	reference
	State  string `json:"state"`
	Reason string `json:"reason,omitempty"`
}

type developmentContext struct {
	Source             string    `json:"source"`
	ProductID          string    `json:"productId"`
	DevelopmentProject reference `json:"developmentProject"`
	Repository         reference `json:"repository"`
	CanDevelop         bool      `json:"canDevelop"`
	DefaultMachineID   *string   `json:"defaultMachineId"`
	Machines           []machine `json:"machines"`
}

type ownedMachine struct {
	machine
	ownerID int64
}

type developmentFacts struct {
	project    reference
	repository reference
	writable   bool
	machines   []ownedMachine
}

type developmentSource struct {
	name                 string
	timeout              time.Duration
	requireNativeSession bool
	read                 func(context.Context, Caller, ProductScope) (developmentFacts, error)
}

// NewHandler exposes the live Catalog query. An unwired dependency fails closed.
func NewHandler(resolve ResolveCaller, lookup LookupProduct, upstream *LoopForge) http.Handler {
	source := developmentSource{name: "live", requireNativeSession: true}
	if upstream != nil && upstream.http != nil {
		source.timeout = upstream.timeout
		source.read = upstream.developmentFacts
	}
	return newHandler(resolve, lookup, source)
}

func newHandler(resolve ResolveCaller, lookup LookupProduct, source developmentSource) http.Handler {
	var query productQuery
	if source.read != nil {
		query = func(ctx context.Context, caller Caller, productID string, scope ProductScope) (any, error) {
			facts, err := source.read(ctx, caller, scope)
			if err != nil {
				return nil, err
			}

			result := developmentContext{
				Source:             source.name,
				ProductID:          productID,
				DevelopmentProject: facts.project,
				Repository:         facts.repository,
				CanDevelop:         facts.writable,
				Machines:           []machine{},
			}
			if facts.writable {
				for _, candidate := range facts.machines {
					if candidate.ownerID != caller.UserID || !slices.Contains(scope.LocalRunnerIDs, candidate.ID) {
						continue
					}
					result.Machines = append(result.Machines, candidate.machine)
					if candidate.ID == scope.DefaultMachineID {
						result.DefaultMachineID = &scope.DefaultMachineID
					}
				}
				slices.SortFunc(result.Machines, func(a, b machine) int {
					return cmp.Compare(a.ID, b.ID)
				})
			}
			return result, nil
		}
	}
	return newProductQueryHandler(route, resolve, lookup, source.timeout, source.requireNativeSession, query)
}

type productQuery func(context.Context, Caller, string, ProductScope) (any, error)

func newProductQueryHandler(path string, resolve ResolveCaller, lookup LookupProduct, timeout time.Duration, requireNativeSession bool, query productQuery) http.Handler {
	router := gin.New()
	router.RedirectTrailingSlash = false
	router.GET(path, func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		if resolve == nil || lookup == nil || query == nil {
			fail(c, http.StatusServiceUnavailable, "catalog_unavailable")
			return
		}

		ctx, cancel := context.WithTimeout(c.Request.Context(), timeout)
		defer cancel()
		caller, err := resolve(c.Request.WithContext(ctx))
		if err != nil {
			failRead(c, err)
			return
		}
		if caller.UserID <= 0 || (requireNativeSession &&
			(caller.LoopForgeSession == "" || caller.sessionCookie().Valid() != nil)) {
			failRead(c, ErrAuthenticationRequired)
			return
		}

		productID := c.Param("productId")
		scope, err := lookup(ctx, caller.UserID, productID)
		if err != nil {
			failRead(c, err)
			return
		}

		if scope.ProjectID == "" {
			failRead(c, errProjectUnconfigured)
			return
		}
		result, err := query(ctx, caller, productID, scope)
		if err != nil {
			failRead(c, err)
			return
		}
		c.JSON(http.StatusOK, result)
	})
	return router
}

func failRead(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrAuthenticationRequired):
		fail(c, http.StatusUnauthorized, "authentication_required")
	case errors.Is(err, ErrProductNotFound):
		fail(c, http.StatusNotFound, "product_not_found")
	case errors.Is(err, errProjectUnconfigured):
		fail(c, http.StatusConflict, "development_project_unconfigured")
	case errors.Is(err, errRepositoryUnconfigured):
		fail(c, http.StatusConflict, "repository_unconfigured")
	case errors.Is(err, errInvalidBinding):
		fail(c, http.StatusConflict, "development_binding_invalid")
	default:
		fail(c, http.StatusServiceUnavailable, "catalog_unavailable")
	}
}

func fail(c *gin.Context, status int, code string) {
	c.JSON(status, gin.H{"code": code})
}
