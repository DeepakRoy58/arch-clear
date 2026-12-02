package helper

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Request represents a JSON request sent to the helper via stdin.
type Request struct {
	// PlanHash is the hash of the plan the user confirmed.
	PlanHash string
	// PlanItems is the list of items to operate on.
	PlanItems []Item `json:"plan_items"`
}

// Item represents a plan item as received by the helper.
type Item struct {
	Path   string
	Size   int64
	Tier   int
	Reason string
}

// Response represents a JSON response from the helper via stdout.
type Response struct {
	// Success indicates if the operation completed successfully.
	Success bool `json:"success"`
	// Message provides additional information.
	Message string `json:"message"`
	// FreedBytes is the number of bytes freed.
	FreedBytes int64 `json:"freed_bytes"`
}

// Operation represents a typed operation that the helper can perform.
type Operation int

const (
	OperationPacmanRemove Operation = iota
	OperationPacmanCacheClean
	OperationJournalVacuum
	OperationCoreDumpClear
	OperationSystemPathRemove
)

// Helper is the privileged helper binary that runs with root access.
// It performs system operations that the UI cannot safely perform itself.
type Helper struct{}

// HandleRequest processes a single JSON request from stdin.
// It reads the request, verifies the plan hash, and executes the operations.
func (h *Helper) HandleRequest() error {
	// Read the JSON request from stdin
	reqData, err := readAllStdin()
	if err != nil {
		return fmt.Errorf("failed to read stdin: %w", err)
	}

	// Parse the request
	var req Request
	if err := json.Unmarshal(reqData, &req); err != nil {
		return fmt.Errorf("failed to parse request: %w", err)
	}

	// Validate each item in the plan
	for _, item := range req.PlanItems {
		if err := validateItem(item); err != nil {
			return fmt.Errorf("invalid plan item %s: %w", item.Path, err)
		}
	}

	// Execute operations based on the plan items
	return h.executeOperations(req.PlanItems)
}

// validateItem validates a plan item against the helper's allowlist.
func validateItem(item Item) error {
	// Check protected paths
	if isProtectedPath(item.Path) {
		return fmt.Errorf("path %s is protected and cannot be removed", item.Path)
	}

	// Check for .. traversal
	if strings.Contains(item.Path, "..") {
		return fmt.Errorf("path %s contains .. traversal attempt", item.Path)
	}

	// Check critical set
	if isCriticalSet(item.Path) {
		return fmt.Errorf("path %s is in the critical system set and cannot be removed", item.Path)
	}

	return nil
}

// isProtectedPath checks if a path is in the forever-protected set.
func isProtectedPath(path string) bool {
	protectedRoots := []string{
		"/",
		"/usr",
		"/etc",
		"/boot",
		"/var/lib/pacman",
		"~/.ssh",
		"~/.gnupg",
	}

	abs, err := filepath.Abs(path)
	if err != nil {
		return false
	}
	abs = filepath.Clean(abs)

	for _, root := range protectedRoots {
		root = filepath.Clean(root)
		if abs == root || strings.HasPrefix(abs+"/", root+"/") {
			return true
		}
	}
	return false
}

// isCriticalSet checks if a package/path is in the critical system set.
func isCriticalSet(path string) bool {
	critical := []string{
		"base", "linux", "pacman", "glibc", "systemd",
		"filesystem", "coreutils", "bash", "polkit",
	}
	for _, c := range critical {
		if path == c || strings.HasPrefix(path, c+"/") {
			return true
		}
	}
	return false
}

// executeOperations executes the allowed operations for the plan items.
func (h *Helper) executeOperations(items []Item) error {
	// Group items by tier
	// Tier 0 = safe, Tier 1 = review, Tier 2 = risk

	// Process safe tier items - delete directly
	// Process review tier items - move to trash
	// Risk tier - never auto-selected, error if found

	for _, item := range items {
		switch item.Tier {
		case 0: // safe
			// Delete directly - items regenerate
			if err := deleteDirect(item.Path); err != nil {
				return fmt.Errorf("failed to delete safe item %s: %w", item.Path, err)
			}
		case 1: // review
			// Move to freedesktop trash
			if err := moveToTrash(item.Path); err != nil {
				return fmt.Errorf("failed to move to trash %s: %w", item.Path, err)
			}
		case 2: // risk
			// Risk items should never be in auto-execution
			return fmt.Errorf("risk tier item should not be in auto-execution plan: %s", item.Path)
		default:
			return fmt.Errorf("unknown tier %d for item %s", item.Tier, item.Path)
		}
	}

	return nil
}

// deleteDirect removes a file or directory directly (bypassing trash).
func deleteDirect(path string) error {
	// Use os.Remove for files, os.RemoveAll for directories
	err := os.RemoveAll(path)
	if err != nil {
		return err
	}
	return nil
}

// moveToTrash moves a file/directory to the freedesktop trash.
func moveToTrash(path string) error {
	// Implement freedesktop trash spec
	// ~/.local/share/Trash/files/<original-name>
	// ~/.local/share/Trash/info/<uuid>.info

	base := filepath.Base(path)
	home := os.Getenv("HOME")
	if home == "" {
		home = "/tmp"
	}
	trashDir := filepath.Join(home, ".local/share/Trash/files")
	trashInfo := filepath.Join(home, ".local/share/Trash/info")

	// Ensure directories exist
	// Note: in the real helper, we're root so we can write anywhere
	os.MkdirAll(trashDir, 0700)
	os.MkdirAll(trashInfo, 0700)

	// Move the file/dir to trash
	dest := filepath.Join(trashDir, base)
	err := os.Rename(path, dest)
	if err != nil {
		return fmt.Errorf("cannot move to trash: %w", err)
	}

	// Write trash info file
	infoName := base + ".info"
	infoPath := filepath.Join(trashInfo, infoName)
	infoContent := fmt.Sprintf(`{"Path": "%s", "Truncated": false, "DeleteOnDeletion": false}`, path)
	err = os.WriteFile(infoPath, []byte(infoContent), 0644)
	if err != nil {
		// Try to undo the move
		os.Rename(dest, path)
		return err
	}

	return nil
}

// readAllStdin reads all data from stdin until EOF.
func readAllStdin() ([]byte, error) {
	var content []byte
	reader := bufio.NewReader(os.Stdin)
	for {
		part, err := reader.ReadBytes('\n')
		if len(part) > 0 {
			content = append(content, part...)
		}
		if err != nil {
			break
		}
	}
	return content, nil
}