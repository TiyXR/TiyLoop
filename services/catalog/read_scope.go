package catalog

import (
	"context"
	"net/http"
	"time"
)

const readScopeRoute = "/internal/catalog/v1/products/:productId/read-scope"

type productReadScope struct {
	ProductID            string `json:"productId"`
	DevelopmentProjectID string `json:"developmentProjectId"`
}

// NewReadScopeHandler is mounted only at the trusted internal Task ingress.
// resolve must verify both the Task service identity and the user delegation.
func NewReadScopeHandler(resolve ResolveCaller, lookup LookupProduct, upstream *LoopForge) http.Handler {
	var (
		timeout time.Duration
		query   productQuery
	)
	if upstream != nil && upstream.http != nil {
		timeout = upstream.timeout
		query = func(ctx context.Context, caller Caller, productID string, scope ProductScope) (any, error) {
			project, err := upstream.project(ctx, caller, scope.ProjectID)
			if err != nil {
				return nil, err
			}
			return productReadScope{ProductID: productID, DevelopmentProjectID: project.ID}, nil
		}
	}
	return newProductQueryHandler(readScopeRoute, resolve, lookup, timeout, true, query)
}
