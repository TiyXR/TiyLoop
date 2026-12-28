package catalog

import (
	"context"
	"net/http"
)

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
	c.register(router, route, resolve, c.taskDevelopmentContext)
	if resolve != nil && c.capacityProductID != "" {
		c.registerCapacity(router, resolve)
	}
	return router
}

func (c *StoredCatalog) taskDevelopmentContext(ctx context.Context, caller Caller, productID string) (any, error) {
	live, err := c.liveDevelopmentContext(ctx, caller, productID)
	if err != nil {
		return nil, err
	}
	type taskMachine struct {
		machine
		Capacity *currentMachineCapacity `json:"capacity,omitempty"`
	}
	machines := make([]taskMachine, 0, len(live.Machines))
	for _, machine := range live.Machines {
		machines = append(machines, taskMachine{machine: machine, Capacity: machine.capacity})
	}
	return struct {
		developmentContext
		Machines []taskMachine `json:"machines"`
	}{developmentContext: live, Machines: machines}, nil
}
