package run

import (
	"errors"
	"fmt"
	"os"

	"arch-clear/internal/plan"
)

var ErrProductionExecutorDisabled = errors.New("production executor is disabled pending safety review")

// IsDemoMode reports whether destructive operations are disabled for this process.
func IsDemoMode() bool {
	return os.Getenv("ARCH_CLEAR_DEMO") == "1"
}

// DemoPlanExecutor executes a Plan in demo mode and removes nothing.
type DemoPlanExecutor struct{}

// NewDemoPlanExecutor creates a new DemoPlanExecutor.
func NewDemoPlanExecutor() *DemoPlanExecutor {
	return &DemoPlanExecutor{}
}

// ExecutePlan validates the plan and reports each item as skipped without exposing paths.
func (d *DemoPlanExecutor) ExecutePlan(p *plan.Plan) error {
	if err := p.Validate(); err != nil {
		return fmt.Errorf("invalid demo plan: %w", err)
	}
	for range p.Items {
		if _, err := fmt.Fprintln(os.Stdout, "skipped: demo mode, nothing is removed"); err != nil {
			return fmt.Errorf("report skipped item: %w", err)
		}
	}
	return nil
}

// PlanExecutor deliberately does not perform production filesystem operations.
type PlanExecutor struct{}

// NewPlanExecutor creates a disabled production executor.
func NewPlanExecutor() *PlanExecutor {
	return &PlanExecutor{}
}

// ExecutePlan refuses to run until the production safety workflow is implemented.
func (pe *PlanExecutor) ExecutePlan(p *plan.Plan) error {
	if err := p.Validate(); err != nil {
		return fmt.Errorf("invalid plan: %w", err)
	}
	return ErrProductionExecutorDisabled
}

// HelperEnabled reports whether the external helper may be started.
func HelperEnabled() bool {
	return os.Getenv("ARCH_CLEAR_DEMO") != "1"
}
