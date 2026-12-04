package run

import (
	"arch-clear/internal/guard"
	"arch-clear/internal/plan"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

// Runner interface for executing commands.
// In production, this uses exec.Command.
// In tests, this can be faked to record argv instead of executing.
type Runner interface {
	Command(args ...string) (string, error)
	LookPath(cmd string) (string, error)
}

// cmdRunner is the production implementation of Runner.
type cmdRunner struct{}

func (r *cmdRunner) Command(args ...string) (string, error) {
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return "", cmd.Run()
}

func (r *cmdRunner) LookPath(cmd string) (string, error) {
	return exec.LookPath(cmd)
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
	// Fuzz the path guard before execution
	guard.fuzzTests()

	// Sort groups in priority order: Safe, Review, Risk
	groups := plan.SortedGroups(plan.GroupByTier(p.Items))

	// Process Safe tier items (delete directly)
	for _, item := range groups[TierSafe] {
		if err := pe.executeItem(item, "delete"); err != nil {
			return err
		}
	}

	// Process Review tier items (move to trash or delete)
	for _, item := range groups[TierReview] {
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
	for _, item := range groups[TierRisk] {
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

	// Check if path is held open by a running process
	if pe.isProcessHeldOpen(item.Path) {
		return fmt.Errorf("refusing to delete: %s is in use", item.Path)
	}

	// Execute the deletion
	var err error
	if action == "trash" {
		err = deleteToTrash(item.Path)
	} else {
		err = os.RemoveAll(item.Path)
	}
	if err != nil {
		return fmt.Errorf("failed to %s %s: %w", action, item.Path, err)
	}

	// Log the operation
	logOperation(item.Path, item.Tier.String(), item.Size, action)

	return nil
}

// isProcessHeldOpen checks if a path is held open by a running process.
func (pe *PlanExecutor) isProcessHeldOpen(path string) bool {
	// Scan /proc/*/exe and /proc/*/cmdline for processes holding the path
	// This is a simplified check
	entries, _ := os.ReadDir("/proc")
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		pidStr := entry.Name()
		exePath := fmt.Sprintf("/proc/%s/exe", pidStr)
		link, err := os.Readlink(exePath)
		if err != nil {
			continue
		}
		if link == path || strings.Contains(link, path) {
			return true
		}
	}
	return false
}

// finalizePlan writes the operation log and updates the UI state.
func (pe *PlanExecutor) finalizePlan(p *plan.Plan) {
	logDir := filepath.Join(os.Getenv("HOME"), ".local", "state", "arch-clear")
	logFile := filepath.Join(logDir, "operations.log")

	os.MkdirAll(logDir, 0700)

	entry := map[string]string{
		"time":  time.Now().Format(time.RFC3339),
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
func logOperation(path, tier string, bytes int64, result string) {
	logDir := filepath.Join(os.Getenv("HOME"), ".local", "state", "arch-clear")
	logFile := filepath.Join(logDir, "operations.log")

	os.MkdirAll(logDir, 0700)

	entry := map[string]string{
		"time":      time.Now().Format(time.RFC3339),
		"action":    path,
		"tier":      tier,
		"bytes":     fmt.Sprintf("%d", bytes),
		"result":    result,
	}

	data, _ := json.Marshal(entry)
	f, _ := os.OpenFile(logFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	f.Write(data)
	f.WriteString("\n")
	f.Close()
}

// deleteToTrash moves a file or directory to the freedesktop trash.
// Implements the freedesktop.org trash spec in a simplified form.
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
	infoContent := fmt.Sprintf(`{"Path": "%s", "Truncated": false, "DeleteOnDeletion": false}`, path)
	err = os.WriteFile(infoPath, []byte(infoContent), 0644)
	if err != nil {
		os.Rename(dest, path)
		return err
	}

	_, err = os.Stat(dest)
	var resultBytes int64
	if err == nil {
		resultBytes = info.Size()
	}
	return resultBytes
}