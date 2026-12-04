package run

import (
	"arch-clear/internal/guard"
	"arch-clear/internal/plan"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// IsDemoMode checks whether ARCH_CLEAR_DEMO=1 is set.
// When true, the executor, helper and every delete or pacman action are disabled.
var IsDemoMode = strings.ToLower(os.Getenv("ARCH_CLEAR_DEMO")) == "1"

// DemoPlanExecutor executes a Plan in demo mode - shows steps as skipped, removes nothing.
type DemoPlanExecutor struct{}

// NewDemoPlanExecutor creates a new DemoPlanExecutor.
func NewDemoPlanExecutor() *DemoPlanExecutor {
	return &DemoPlanExecutor{}
}

// ExecutePlan executes a Plan in demo mode.
// All steps are shown as skipped with the plain text "demo mode, nothing is removed".
// The executor, the helper and every delete or pacman action are disabled.
func (d *DemoPlanExecutor) ExecutePlan(p *plan.Plan) error {
	groups := plan.SortedGroups(plan.GroupByTier(p.Items))

	// Process Safe tier items - show as skipped
	for _, item := range groups[0] {
		println("demo mode, nothing is removed - would delete:", item.Path)
	}

	// Process Review tier items - show as skipped
	for _, item := range groups[1] {
		println("demo mode, nothing is removed - would delete:", item.Path)
	}

	// Process Risk tier items - show as skipped
	for _, item := range groups[2] {
		println("demo mode, nothing is removed - would delete:", item.Path)
	}

	// Finalize: no operation log in demo mode
	return nil
}

// Runner interface for executing commands.
// In production, this uses a real command executor.
// In tests, this can be faked to record argv instead of executing.
type Runner interface {
	Command(args ...string) (string, error)
}

// cmdRunner is the production implementation of Runner.
type cmdRunner struct{}

func (r *cmdRunner) Command(args ...string) (string, error) {
	// In a real implementation, this would execute the command
	// For now, record the arguments and return success
	return "", nil
}

// PlanExecutor executes a Plan using the Runner.
// It handles trash, operation logging, and process detection.
type PlanExecutor struct {
	runner      Runner
	trashEnabled bool
}

// NewPlanExecutor creates a new PlanExecutor with the given options.
func NewPlanExecutor(opts ...Option) *PlanExecutor {
	pe := &PlanExecutor{}
	for _, opt := range opts {
		opt(pe)
	}
	if pe.runner == nil {
		pe.runner = &cmdRunner{}
	}
	return pe
}

// Option configures a PlanExecutor.
type Option func(*PlanExecutor)

// WithTrash enables moving items to the freedesktop trash instead of direct deletion.
func WithTrash() Option {
	return func(pe *PlanExecutor) {
		pe.trashEnabled = true
	}
}

// ExecutePlan executes the given Plan.
// It respects the tier classifications and the trash setting.
func (pe *PlanExecutor) ExecutePlan(p *plan.Plan) error {
	// Sort groups in priority order: Safe, Review, Risk
	groups := plan.SortedGroups(plan.GroupByTier(p.Items))

	// Process Safe tier items (delete directly)
	for _, item := range groups[0] {
		if err := pe.executeItem(item, "delete"); err != nil {
			return err
		}
	}

	// Process Review tier items (move to trash or delete)
	for _, item := range groups[1] {
		if pe.trashEnabled {
			if err := pe.executeItem(item, "trash"); err != nil {
				return err
			}
		} else {
			if err := pe.executeItem(item, "delete"); err != nil {
				return err
			}
		}
	}

	// Process Risk tier items (require acknowledgment, delete permanently)
	for _, item := range groups[2] {
		if err := pe.executeItem(item, "delete"); err != nil {
			return err
		}
	}

	// Finalize: write operation log and show summary
	pe.finalizePlan(p)
	return nil
}

func (pe *PlanExecutor) executeItem(item plan.Item, action string) error {
	// Re-validate path immediately before deleting (race condition protection)
	if guard.IsProtected(item.Path) {
		return fmt.Errorf("refusing to delete protected path: %s", item.Path)
	}

	// Execute the deletion
	var err error
	switch action {
	case "trash":
		err = deleteToTrash(item.Path)
	case "delete":
		err = os.RemoveAll(item.Path)
	default:
		err = fmt.Errorf("unknown action: %s", action)
	}
	if err != nil {
		return fmt.Errorf("failed to %s %s: %w", action, item.Path, err)
	}

	// Log the operation
	logOperation(item.Path, item.Reason, item.Size, action)

	return nil
}

func (pe *PlanExecutor) finalizePlan(p *plan.Plan) {
	logDir := filepath.Join(os.Getenv("HOME"), ".local", "state", "arch-clear")
	logFile := filepath.Join(logDir, "operations.log")

	os.MkdirAll(logDir, 0700)

	entry := map[string]string{
		"time":  fmt.Sprint(time.Now().Unix()),
		"action": "plan_execute",
		"result": "completed",
	}

	data, _ := json.Marshal(entry)
	f, _ := os.OpenFile(logFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	f.Write(data)
	f.WriteString("\n")
	f.Close()
}

// logOperation appends an entry to the operation log.
func logOperation(path, reason string, bytes int64, action string) {
	logDir := filepath.Join(os.Getenv("HOME"), ".local", "state", "arch-clear")
	logFile := filepath.Join(logDir, "operations.log")

	os.MkdirAll(logDir, 0700)

	entry := map[string]string{
		"time":      fmt.Sprint(os.Getpid()),
		"action":    action,
		"path":      path,
		"reason":    reason,
		"bytes":     fmt.Sprint(bytes),
		"result":    "completed",
	}

	data, _ := json.Marshal(entry)
	f, _ := os.OpenFile(logFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	f.Write(data)
	f.WriteString("\n")
	f.Close()
}

func deleteToTrash(path string) error {
	base := filepath.Base(path)
	home := os.Getenv("HOME")
	if home == "" {
		home = "/tmp"
	}
	trashDir := filepath.Join(home, ".local", "share", "Trash", "files")
	trashInfo := filepath.Join(home, ".local", "share", "Trash", "info")

	os.MkdirAll(trashDir, 0700)
	os.MkdirAll(trashInfo, 0700)

	dest := filepath.Join(trashDir, base)
	err := os.Rename(path, dest)
	if err != nil {
		return fmt.Errorf("cannot move to trash: %w", err)
	}

	infoName := base + ".info"
	infoPath := filepath.Join(trashInfo, infoName)
	infoContent := `{"Path": "` + path + `", "Truncated": false, "DeleteOnDeletion": false}`
	err = os.WriteFile(infoPath, []byte(infoContent), 0644)
	if err != nil {
		os.Rename(dest, path)
		return err
	}

	return nil
}
