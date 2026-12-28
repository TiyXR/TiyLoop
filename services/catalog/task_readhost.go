package catalog

import "net/http"

// TaskReadHandler is for a listener that verifies the Task service against its
// dedicated client CA. It resolves the delegated native user on each request
// and mounts capacity operations only when explicitly enabled.
func (c *StoredCatalog) TaskReadHandler() http.Handler {
	router := newQueryRouter()
	var resolve ResolveCaller
	if c.ready() {
		resolve = c.upstream.resolveBrowserCaller
	}
	c.register(router, readScopeRoute, resolve, c.readScope)
	c.register(router, route, resolve, c.developmentContext)
	if resolve != nil && c.capacityProductID != "" {
		c.registerCapacity(router, resolve)
	}
	return router
}
