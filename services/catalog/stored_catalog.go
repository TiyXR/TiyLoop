package catalog

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

const productsRoute = "/api/catalog/v1/products"

type catalogStore interface {
	products(context.Context) ([]productRecord, error)
	product(context.Context, string) (productRecord, error)
	bindings(context.Context, int64) ([]string, string, error)
	importProduct(context.Context, ProductRegistration) error
	saveBinding(context.Context, int64, string, bool) error
}

// StoredCatalog connects the existing native authorization to Catalog-owned facts.
type StoredCatalog struct {
	store             catalogStore
	upstream          *LoopForge
	readinessFile     string
	capacityProductID string
}

func NewStoredCatalog(store *Store, upstream *LoopForge) *StoredCatalog {
	c := &StoredCatalog{upstream: upstream}
	if store != nil && store.db != nil {
		c.store = store
	}
	return c
}

// WithReadinessFile enables the trusted host's current readiness record on a
// copy. An unset, unreadable or invalid record leaves readiness unverified.
func (c *StoredCatalog) WithReadinessFile(path string) *StoredCatalog {
	configured := *c
	configured.readinessFile = path
	return &configured
}

func (c *StoredCatalog) ready() bool {
	return c != nil && c.store != nil && c.upstream != nil && c.upstream.http != nil
}

// BrowserHandler mounts the product list and development context at the trusted same-origin entry point.
func (c *StoredCatalog) BrowserHandler() http.Handler {
	router := newQueryRouter()
	var resolve ResolveCaller
	if c.ready() {
		resolve = c.upstream.resolveBrowserCaller
	}
	c.register(router, productsRoute, resolve, c.visibleProducts)
	c.register(router, route, resolve, c.developmentContext)
	return router
}

// DevelopmentHandler requires the trusted Task identity and user delegation resolver.
func (c *StoredCatalog) DevelopmentHandler(resolve ResolveCaller) http.Handler {
	router := newQueryRouter()
	c.register(router, route, resolve, c.developmentContext)
	return router
}

// ReadScopeHandler is mounted only on the trusted internal Task ingress.
func (c *StoredCatalog) ReadScopeHandler(resolve ResolveCaller) http.Handler {
	router := newQueryRouter()
	c.register(router, readScopeRoute, resolve, c.readScope)
	return router
}

func (c *StoredCatalog) register(router *gin.Engine, path string, resolve ResolveCaller, query scopedQuery) {
	var timeout time.Duration
	if c.ready() {
		timeout = c.upstream.timeout
	} else {
		query = nil
	}
	registerQuery(router, path, resolve, timeout, true, query)
}

func (c *StoredCatalog) visibleProducts(ctx context.Context, caller Caller, _ string) (any, error) {
	visible, err := c.upstream.visibleProjectIDs(ctx, caller)
	if err != nil {
		return nil, err
	}
	products, err := c.store.products(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]reference, 0)
	for _, row := range products {
		if visible[referenceID(row.ProjectID)] {
			result = append(result, reference{ID: row.ID, Name: row.Name})
		}
	}
	return struct {
		Products []reference `json:"products"`
		ActorID  string      `json:"actorId"`
	}{Products: result, ActorID: strconv.FormatInt(caller.UserID, 10)}, nil
}

func (l *LoopForge) visibleProjectIDs(ctx context.Context, caller Caller) (map[string]bool, error) {
	var rows []struct {
		reference
		ArchivedAt *string `json:"archivedAt"`
		Restricted bool    `json:"restricted"`
	}
	if err := l.readJSON(ctx, caller, "/api/projects", &rows, true); err != nil {
		// Failure of the collection cannot establish an empty or partial visible set.
		if errors.Is(err, ErrAuthenticationRequired) {
			return nil, err
		}
		return nil, errors.New("catalog: project list unavailable")
	}
	if rows == nil {
		return nil, errors.New("catalog: invalid project list")
	}
	visible := make(map[string]bool, len(rows))
	for _, row := range rows {
		_, duplicate := visible[row.ID]
		if !validNativeID(row.ID) || strings.TrimSpace(row.Name) == "" || row.Restricted || duplicate {
			return nil, errors.New("catalog: invalid project list record")
		}
		visible[row.ID] = row.ArchivedAt == nil
	}
	return visible, nil
}

func (c *StoredCatalog) readableProject(ctx context.Context, caller Caller, productID string) (productRecord, nativeProject, error) {
	row, err := c.store.product(ctx, productID)
	if err != nil {
		return row, nativeProject{}, err
	}
	id := referenceID(row.ProjectID)
	if !catalogSegment(id) {
		return row, nativeProject{}, ErrProductNotFound
	}
	project, err := c.upstream.project(ctx, caller, id)
	if errors.Is(err, errInvalidBinding) && project.ID == "" {
		// A missing project cannot establish visibility of a local registry row.
		err = ErrProductNotFound
	}
	return row, project, err
}

func (c *StoredCatalog) developmentContext(ctx context.Context, caller Caller, productID string) (any, error) {
	return c.liveDevelopmentContext(ctx, caller, productID)
}

func (c *StoredCatalog) liveDevelopmentContext(ctx context.Context, caller Caller, productID string) (developmentContext, error) {
	row, project, err := c.readableProject(ctx, caller, productID)
	if err != nil {
		return developmentContext{}, err
	}
	scope := ProductScope{ProjectID: project.ID, RepositoryID: referenceID(row.RepositoryID)}
	if project.hasWritableMember(caller.UserID) && scope.RepositoryID != "" {
		scope.LocalRunnerIDs, scope.DefaultMachineID, err = c.store.bindings(ctx, caller.UserID)
		if err != nil {
			return developmentContext{}, err
		}
	}
	facts, err := c.upstream.developmentFactsForProject(ctx, caller, scope, project, func() *readinessRecord {
		return loadReadinessFile(c.readinessFile).forProduct(caller.UserID, productID, project.ID)
	})
	if err != nil {
		return developmentContext{}, err
	}
	return projectDevelopmentContext("live", productID, caller.UserID, scope, facts), nil
}

func (c *StoredCatalog) readScope(ctx context.Context, caller Caller, productID string) (any, error) {
	_, project, err := c.readableProject(ctx, caller, productID)
	if err != nil {
		return nil, err
	}
	return productReadScope{ProductID: productID, DevelopmentProjectID: project.ID}, nil
}
