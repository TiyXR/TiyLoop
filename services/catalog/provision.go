package catalog

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"
)

var (
	ErrApprovalRequired    = errors.New("catalog: trusted provisioning evidence required")
	ErrInvalidRegistration = errors.New("catalog: invalid registration")
)

// ApproveProductImport verifies the host's authorization for these exact existing
// references. Native project read access alone is insufficient to import a product.
type ApproveProductImport func(context.Context, int64, ProductRegistration) error

// VerifyDevelopmentEnrollment verifies the authorized local-development enrollment
// for this user and Runner. Ownership and client-provided labels do not prove purpose.
type VerifyDevelopmentEnrollment func(context.Context, int64, string) error

// ImportProduct records an existing association approved by a trusted host.
func (c *StoredCatalog) ImportProduct(ctx context.Context, caller Caller, input ProductRegistration, approve ApproveProductImport) error {
	if !caller.valid(true) {
		return ErrAuthenticationRequired
	}
	if !c.ready() || approve == nil {
		return ErrApprovalRequired
	}
	if !input.valid() {
		return ErrInvalidRegistration
	}
	ctx, cancel := context.WithTimeout(ctx, c.upstream.timeout)
	defer cancel()
	if err := approve(ctx, caller.UserID, input); err != nil {
		return err
	}
	if _, err := c.upstream.project(ctx, caller, input.ProjectID); err != nil {
		return err
	}
	if _, err := c.upstream.boundRepository(ctx, caller, input.ProjectID, input.RepositoryID); err != nil {
		return err
	}
	return c.store.importProduct(ctx, input)
}

func (p ProductRegistration) valid() bool {
	return productSegment(p.ID) && catalogSegment(p.ProjectID) && catalogSegment(p.RepositoryID) &&
		utf8.ValidString(p.Name) && strings.TrimSpace(p.Name) != "" && utf8.RuneCountInString(p.Name) <= 128
}

// SavePersonalBinding records a verified existing development Runner. makeDefault
// replaces the user's preference if set, otherwise the preference is retained.
func (c *StoredCatalog) SavePersonalBinding(ctx context.Context, caller Caller, runnerID string, makeDefault bool, verify VerifyDevelopmentEnrollment) error {
	if !caller.valid(true) {
		return ErrAuthenticationRequired
	}
	if !c.ready() || verify == nil {
		return ErrApprovalRequired
	}
	if !catalogSegment(runnerID) {
		return ErrInvalidRegistration
	}
	ctx, cancel := context.WithTimeout(ctx, c.upstream.timeout)
	defer cancel()
	if err := verify(ctx, caller.UserID, runnerID); err != nil {
		return err
	}
	if _, err := c.upstream.ownedRunner(ctx, caller, runnerID); err != nil {
		return err
	}
	return c.store.saveBinding(ctx, caller.UserID, runnerID, makeDefault)
}

func (l *LoopForge) ownedRunner(ctx context.Context, caller Caller, runnerID string) (nativeRunner, error) {
	runners, err := l.runnerList(ctx, caller, "/api/runners?mine=1", true)
	if err != nil {
		return nativeRunner{}, err
	}
	for _, runner := range runners {
		if runner.ID == runnerID && runner.OwnerID == caller.UserID {
			return runner, nil
		}
	}
	return nativeRunner{}, ErrApprovalRequired
}

func productSegment(id string) bool {
	if !catalogSegment(id) {
		return false
	}
	return strings.IndexFunc(id, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_' || r == '-')
	}) < 0
}

func catalogSegment(id string) bool {
	return strings.TrimSpace(id) == id && len(id) <= 128 && validNativeID(id) && !strings.ContainsAny(id, "%?#\r\n\x00")
}
