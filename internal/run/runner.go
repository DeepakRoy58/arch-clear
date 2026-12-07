package run

import (
	"errors"
	"fmt"
	"os"

	"arch-clear/internal/plan"
)

var ErrProductionExecutorDisabled = errors.New("production executor is disabled pending safety review")

// Progress reports one cleanup-plan step without exposing filesystem paths.
type Progress struct {
	Index   int
	Total   int
	Status  string
	Message string
}

// Executor runs a validated plan and reports progress for each step.
type Executor interface {
	ExecutePlanWithProgress(*plan.Plan, func(Progress)) error
}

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
	return d.ExecutePlanWithProgress(p, nil)
}

// ExecutePlanWithProgress validates the plan and reports every item as skipped.
func (d *DemoPlanExecutor) ExecutePlanWithProgress(p *plan.Plan, report func(Progress)) error {
	if err := p.Validate(); err != nil {
		return fmt.Errorf("invalid demo plan: %w", err)
	}
	for index := range p.Items {
		message := "demo mode, nothing is removed"
		if _, err := fmt.Fprintf(os.Stdout, "skipped: %s\n", message); err != nil {
			return fmt.Errorf("report skipped item: %w", err)
		}
		if report != nil {
			report(Progress{Index: index + 1, Total: len(p.Items), Status: "skipped", Message: message})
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
	return pe.ExecutePlanWithProgress(p, nil)
}

// ExecutePlanWithProgress refuses to run until the production safety workflow is implemented.
func (pe *PlanExecutor) ExecutePlanWithProgress(p *plan.Plan, _ func(Progress)) error {
	if err := p.Validate(); err != nil {
		return fmt.Errorf("invalid plan: %w", err)
	}
	return ErrProductionExecutorDisabled
}

// HelperEnabled reports whether the external helper may be started.
func HelperEnabled() bool {
	return os.Getenv("ARCH_CLEAR_DEMO") != "1"
}
