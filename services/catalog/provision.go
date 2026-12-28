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
	if !productSegment(input.ID) || !catalogSegment(input.ProjectID) || !catalogSegment(input.RepositoryID) ||
		!utf8.ValidString(input.Name) || strings.TrimSpace(input.Name) == "" || utf8.RuneCountInString(input.Name) > 128 {
		return ErrInvalidRegistration
	}
	ctx, cancel := context.WithTimeout(ctx, c.upstream.timeout)
	defer cancel()
	if err := approve(ctx, caller.UserID, input); err != nil {
		return err
	}
	project, err := c.upstream.project(ctx, caller, input.ProjectID)
	if err != nil {
		return err
	}
	repository, err := c.upstream.repository(ctx, caller, input.RepositoryID)
	if err != nil {
		return err
	}
	if repository.ProjectID != project.ID {
		return errInvalidBinding
	}
	return c.store.importProduct(ctx, input)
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
	runners, err := c.upstream.runnerList(ctx, caller, "/api/runners?mine=1", true)
	if err != nil {
		return err
	}
	for _, runner := range runners {
		if runner.ID == runnerID && runner.OwnerID == caller.UserID {
			return c.store.saveBinding(ctx, caller.UserID, runnerID, makeDefault)
		}
	}
	return ErrApprovalRequired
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
