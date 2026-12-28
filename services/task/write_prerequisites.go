package task

import (
	"context"
	"errors"
	"fmt"
)

var (
	ErrWriteContextUnconfirmed = errors.New("original write context could not be confirmed")
	ErrWriteReleaseNotHeld     = errors.New("original Release operation is not held")
	ErrWriteCapacityNotHeld    = errors.New("original capacity reservation is not held")
)

// WritePrerequisites contains the original selection and both frozen receipts.
// Build it from the saved Task and trusted plan before any native write.
type WritePrerequisites struct {
	Selection
	ReleaseOperation
	ReleaseBaseline
	CapacityOperation
	CapacityBinding
}

// CurrentCapacityPlan comes from the trusted host's current write plan. The
// Catalog development context exposes machine state but omits binding revision.
type CurrentCapacityPlan struct {
	RunnerID, TemplateID string
	CapacityBinding
}

// VerifyWritePrerequisites reads the same operation on both services and checks
// the current live Catalog selection. It does not acquire or release anything.
// The caller still needs Task's durable dispatch guard and native preflight.
func VerifyWritePrerequisites(ctx context.Context, who Identity, release *ReleaseClient, capacity *CapacityClient, p WritePrerequisites, plan CurrentCapacityPlan) error {
	target, write, space := p.Selection, p.ReleaseOperation, p.CapacityOperation
	if release == nil || capacity == nil || !write.valid() || !space.valid(who) ||
		!p.ReleaseBaseline.valid() || !p.CapacityBinding.valid() || !segment(target.ProjectID) ||
		write.ActorID != who.Actor || write.ProductID != target.ProductID || write.RepositoryID != target.RepositoryID ||
		write.MaintenanceLine != target.MaintenanceLine || space.ProductID != target.ProductID ||
		space.OperationID != write.OperationID || space.RunnerID != target.MachineID ||
		plan.RunnerID != space.RunnerID || plan.TemplateID != space.TemplateID || plan.CapacityBinding != p.CapacityBinding {
		return ErrWriteContextUnconfirmed
	}
	line, err := release.Lookup(ctx, write, p.ReleaseBaseline)
	if err != nil {
		return fmt.Errorf("verify original Release operation: %w", err)
	}
	if line.Status != "held" {
		return ErrWriteReleaseNotHeld
	}
	reservation, err := capacity.Lookup(ctx, who, space, p.CapacityBinding)
	if err != nil {
		return fmt.Errorf("verify original capacity reservation: %w", err)
	}
	if reservation.State != "held" {
		return ErrWriteCapacityNotHeld
	}
	current, err := capacity.client.catalog(ctx, who, target.ProductID)
	if err != nil || current.Source != "live" || !current.CanDevelop ||
		current.DevelopmentProject.ID != target.ProjectID || current.Repository.ID != target.RepositoryID ||
		machine(current, target.MachineID) != target.MachineID {
		return ErrWriteContextUnconfirmed
	}
	return nil
}
