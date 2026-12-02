package orphans

import (
	"fmt"
	"os/exec"
	"strings"
	"strconv"

	"arch-clear/internal/plan"
)

// OrphanInfo holds information about an orphaned package.
type OrphanInfo struct {
	// Name is the package name.
	Name string
	// Size is the package size in bytes.
	Size int64
	// Reason explains why it's orphaned.
	Reason string
}

// ScanOrphans scans for orphaned packages using `pacman -Qdtq`.
// Orphaned packages are explicitly installed packages that are no longer
// required as dependencies by any other installed package.
func ScanOrphans() (*plan.Plan, error) {
	cmd := exec.Command("pacman", "-Qdtq")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to run pacman -Qdtq: %w", err)
	}

	orphanNames := strings.Split(strings.TrimSpace(string(output)), "\n")
	if len(orphanNames) == 1 && orphanNames[0] == "" {
		// No orphans found
		return &plan.Plan{}, nil
	}

	var items []plan.Item
	var totalSize int64

	for _, name := range orphanNames {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}

		// Get package size using pacman -Qi
		sizeCmd := exec.Command("pacman", "-Qi", name)
		sizeOutput, sizeErr := sizeCmd.Output()
		var size int64
		if sizeErr == nil {
			// Parse the size from the output
			sizeStr := extractSizeFromQi(string(sizeOutput))
			if sizeStr != "" {
				parsed, err := strconv.ParseInt(sizeStr, 10, 64)
				if err == nil {
					size = parsed
				}
			}
		}

		// Get the reason/description using pacman -Qi
		descCmd := exec.Command("pacman", "-Qi", name)
		descOutput, descErr := descCmd.Output()
		reason := "orphaned package"
		if descErr == nil {
			reason = extractReasonFromQi(string(descOutput))
		}

		items = append(items, plan.Item{
			Path:   name,
			Size:   size,
			Tier:   plan.TierReview, // orphans are review tier
			Reason: reason,
		})
		totalSize += size
	}

	plan := plan.PlanFromItems(items)
	plan.ReviewSize = totalSize

	return plan, nil
}

// extractSizeFromQi extracts the package size from pacman -Qi output.
func extractSizeFromQi(output string) string {
	// Look for "Size" line in pacman output
	lines := strings.Split(output, "\n")
	for _, line := range lines {
		if strings.HasPrefix(line, "Size") {
			// Format: "Size       : 12345678 bytes" or similar
			parts := strings.SplitN(line, ":", 2)
			if len(parts) >= 2 {
				return strings.TrimSpace(parts[1])
			}
		}
	}
	return ""
}

// extractReasonFromQi extracts the description/reason from pacman -Qi output.
func extractReasonFromQi(output string) string {
	// Look for "Description" line
	lines := strings.Split(output, "\n")
	for _, line := range lines {
		if strings.HasPrefix(line, "Description") {
			// Extract the description text after the colon
			parts := strings.SplitN(line, ":", 2)
			if len(parts) >= 2 {
				return strings.TrimSpace(parts[1])
			}
		}
	}
	return "orphaned package"
}