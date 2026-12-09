package run

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"arch-clear/internal/guard"
	"arch-clear/internal/plan"
)

// ErrProductionExecutorDisabled is kept for callers that still probe the old state.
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

// IsDemoMode reports whether destructive operations are replaced with a dry run.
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

// PlanExecutor removes validated user paths below Root and defers system cache
// paths to the privileged helper. TrashReview moves tier 1 items to the trash.
type PlanExecutor struct {
	Root         string
	TrashReview  bool
}

// NewPlanExecutor creates a production executor rooted at the current home.
func NewPlanExecutor() *PlanExecutor {
	home, err := os.UserHomeDir()
	if err != nil {
		home = ""
	}
	return &PlanExecutor{Root: home}
}

// NewConfiguredPlanExecutor creates an executor that follows the review item action.
func NewConfiguredPlanExecutor(trashReview bool) *PlanExecutor {
	executor := NewPlanExecutor()
	executor.TrashReview = trashReview
	return executor
}

// ExecutePlan removes every item in the plan.
func (pe *PlanExecutor) ExecutePlan(p *plan.Plan) error {
	return pe.ExecutePlanWithProgress(p, nil)
}

// ExecutePlanWithProgress removes items in order and reports each outcome.
func (pe *PlanExecutor) ExecutePlanWithProgress(p *plan.Plan, report func(Progress)) error {
	if err := p.Validate(); err != nil {
		return fmt.Errorf("invalid plan: %w", err)
	}
	for index, item := range p.Items {
		status, message := pe.removeItem(item)
		if report != nil {
			report(Progress{Index: index + 1, Total: len(p.Items), Status: status, Message: message})
		}
	}
	return nil
}

func (pe *PlanExecutor) removeItem(item plan.Item) (string, string) {
	if strings.HasPrefix(item.Path, "/var/cache/pacman/pkg/") {
		return pe.removeWithHelper(item)
	}
	if pe.Root == "" {
		return "failed", "home directory is unavailable"
	}
	relative, err := guard.ValidatePath(item.Path, pe.Root)
	if err != nil {
		return "failed", "refused: " + strings.ToLower(err.Error())
	}
	full := filepath.Join(pe.Root, relative)
	if _, err := os.Lstat(full); errors.Is(err, os.ErrNotExist) {
		return "skipped", "already gone"
	}
	if pe.TrashReview && item.Tier == 1 {
		if err := MoveToTrash(full, pe.Root); err != nil {
			return "failed", "trash failed: " + strings.ToLower(err.Error())
		}
		if _, err := os.Lstat(full); err == nil {
			return "failed", "trash failed: path still exists"
		}
		return "trashed", "moved to trash"
	}
	if err := os.RemoveAll(full); err != nil {
		return "failed", "remove failed: " + strings.ToLower(err.Error())
	}
	if _, err := os.Lstat(full); err == nil {
		return "failed", "remove failed: path still exists"
	}
	return "removed", "removed"
}

func (pe *PlanExecutor) removeWithHelper(item plan.Item) (string, string) {
	executable, err := os.Executable()
	if err != nil {
		return "failed", "helper unavailable: " + strings.ToLower(err.Error())
	}
	payload, err := json.Marshal(struct {
		Items []plan.Item
	}{Items: []plan.Item{item}})
	if err != nil {
		return "failed", "helper payload failed"
	}
	command := exec.Command("pkexec", executable, "helper")
	command.Stdin = bytes.NewReader(payload)
	command.Env = append(os.Environ(), "LC_ALL=C")
	var stderr bytes.Buffer
	command.Stderr = &stderr
	if err := command.Run(); err != nil {
		message := strings.TrimSpace(stderr.String())
		if message == "" {
			message = err.Error()
		}
		return "failed", "helper failed: " + strings.ToLower(message)
	}
	return "removed", "removed"
}

// HelperPlan is the payload accepted by the privileged helper.
// Operation is empty or "remove" for a removal plan, or "mark" to change the
// install reason of Names.
type HelperPlan struct {
	Operation string
	Items     []plan.Item
	Names     []string
	AsDeps    bool
}

// helperRun runs one privileged command and is replaced in tests.
var helperRun = func(name string, args ...string) ([]byte, error) {
	command := exec.Command(name, args...)
	command.Env = append(os.Environ(), "LC_ALL=C")
	return command.CombinedOutput()
}

// RemoveAsHelper validates and removes system cache paths supplied on stdin,
// or marks the install reason of the requested packages.
func RemoveAsHelper(input []byte) error {
	var payload HelperPlan
	if err := json.Unmarshal(input, &payload); err != nil {
		return fmt.Errorf("decode helper plan: %w", err)
	}
	if payload.Operation == "mark" {
		return markAsHelper(payload)
	}
	if payload.Operation != "" && payload.Operation != "remove" {
		return fmt.Errorf("helper refuses operation %q", payload.Operation)
	}
	p := plan.PlanFromItems(payload.Items)
	if err := p.Validate(); err != nil {
		return fmt.Errorf("validate helper plan: %w", err)
	}
	for _, item := range payload.Items {
		if !strings.HasPrefix(item.Path, "/var/cache/pacman/pkg/") {
			return errors.New("helper refuses paths outside the package cache")
		}
		relative, err := guard.ValidatePath(item.Path, "/var/cache/pacman/pkg")
		if err != nil {
			return fmt.Errorf("helper refused path: %w", err)
		}
		if err := os.RemoveAll(filepath.Join("/var/cache/pacman/pkg", relative)); err != nil {
			return fmt.Errorf("helper remove: %w", err)
		}
	}
	return nil
}

func markAsHelper(payload HelperPlan) error {
	if len(payload.Names) == 0 {
		return errors.New("helper mark needs at least one package")
	}
	for _, name := range payload.Names {
		if name == "" || strings.HasPrefix(name, "-") || strings.ContainsAny(name, " \t\n/\\") {
			return fmt.Errorf("helper refuses package name %q", name)
		}
		if guard.IsCritical(name) {
			return fmt.Errorf("helper refuses critical package %s", name)
		}
	}
	reason := "--asexplicit"
	if payload.AsDeps {
		reason = "--asdeps"
	}
	args := append([]string{"-D", reason}, payload.Names...)
	output, err := helperRun("pacman", args...)
	if err != nil {
		return fmt.Errorf("helper mark: %w: %s", err, strings.TrimSpace(string(output)))
	}
	return nil
}

// HelperEnabled reports whether the external helper may be started.
func HelperEnabled() bool {
	return os.Getenv("ARCH_CLEAR_DEMO") != "1"
}
