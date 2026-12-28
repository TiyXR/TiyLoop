package catalog

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"
)

// DemoFixture holds one synthetic development project and its repository.
type DemoFixture struct {
	ProductID       string
	ProjectID       string
	ProjectName     string
	RepositoryID    string
	RepositoryName  string
	WritableUserIDs []int64
	Machines        []DemoMachine
}

// DemoMachine records simulated readiness for a synthetic local development machine.
type DemoMachine struct {
	ID              string
	Name            string
	OwnerID         int64
	ProjectGranted  bool
	Online          bool
	DesktopReady    bool
	AccountReady    bool
	WorkspaceReady  bool
	SingleDiskReady bool
}

// NewDemoHandler opts an isolated demonstration instance into synthetic facts.
// The caller and visible product are still resolved by the host.
func NewDemoHandler(resolve ResolveCaller, lookup LookupProduct, fixture DemoFixture) (http.Handler, error) {
	if strings.TrimSpace(fixture.ProductID) == "" || !validNativeID(fixture.ProjectID) || strings.TrimSpace(fixture.ProjectName) == "" ||
		!validNativeID(fixture.RepositoryID) || strings.TrimSpace(fixture.RepositoryName) == "" {
		return nil, errors.New("catalog: invalid demo development references")
	}

	facts := developmentFacts{
		project:    reference{ID: fixture.ProjectID, Name: fixture.ProjectName},
		repository: reference{ID: fixture.RepositoryID, Name: fixture.RepositoryName},
	}
	seen := make(map[string]bool, len(fixture.Machines))
	for _, item := range fixture.Machines {
		if !validNativeID(item.ID) || strings.TrimSpace(item.Name) == "" || item.OwnerID <= 0 || seen[item.ID] {
			return nil, errors.New("catalog: invalid demo machine")
		}
		seen[item.ID] = true
		facts.machines = append(facts.machines, item.projected())
	}
	writers := slices.Clone(fixture.WritableUserIDs)

	read := func(_ context.Context, caller Caller, scope ProductScope) (developmentFacts, error) {
		if scope.ProjectID != facts.project.ID {
			return developmentFacts{}, errInvalidBinding
		}
		if scope.RepositoryID == "" {
			return developmentFacts{}, errRepositoryUnconfigured
		}
		if scope.RepositoryID != facts.repository.ID {
			return developmentFacts{}, errInvalidBinding
		}
		result := facts
		result.writable = slices.Contains(writers, caller.UserID)
		return result, nil
	}
	if lookup != nil {
		visibleProduct := lookup
		productID := fixture.ProductID
		lookup = func(ctx context.Context, userID int64, id string) (ProductScope, error) {
			if id != productID {
				return ProductScope{}, ErrProductNotFound
			}
			return visibleProduct(ctx, userID, id)
		}
	}
	return newHandler(resolve, lookup, developmentSource{name: "demo", timeout: 5 * time.Second, read: read}), nil
}

func (m DemoMachine) projected() ownedMachine {
	state, reason := "blocked", ""
	switch {
	case !m.ProjectGranted:
		reason = "project_not_granted"
	case !m.Online:
		reason = "offline"
	case !m.DesktopReady:
		reason = "desktop_unavailable"
	case !m.AccountReady:
		reason = "account_unavailable"
	case !m.WorkspaceReady:
		reason = "workspace_unavailable"
	case !m.SingleDiskReady:
		reason = "insufficient_space"
	default:
		state = "selectable"
	}
	return ownedMachine{
		ownerID: m.OwnerID,
		machine: machine{reference: reference{ID: m.ID, Name: m.Name}, State: state, Reason: reason},
	}
}
