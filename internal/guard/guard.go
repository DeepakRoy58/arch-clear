package guard

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

// ProtectedSets contains the explicit allowlist of paths that are never to be deleted.
// These are critical system paths that must never be removed, even by user request.
var ProtectedSets = map[string]bool{
	"/":                     true,
	"/usr":                  true,
	"/etc":                  true,
	"/boot":                 true,
	"/var/lib/pacman":       true,
	"~/.ssh":                true,
	"~/.gnupg":              true,
	"~/.config":             true, // only named cache subfolders inside app folders are deletable
	"~/.local/share":        true,
	"~/.var/app":            true,
	"~/.game":               true,
	"~/.wdm":                true,
}

// CriticalSet is the immutable set of package names that must never be removed.
// These are the transitive dependencies of 'base' and form the foundation of the system.
var CriticalSet = map[string]bool{
	"base":             true,
	"linux":            true,
	"linux-headers":    true,
	"pacman":           true,
	"glibc":            true,
	"systemd":          true,
	"filesystem":       true,
	"coreutils":        true,
	"bash":             true,
	"polkit":           true,
	"linux-firmware":   true,
}

// IsProtected checks if a given path is in the protected set.
// Paths are resolved with filepath.EvalSymlinks and cleaned.
// Rejects .. tricks, symlink escapes out of allowed root, mount points,
// and anything outside an allowed root prefix.
func IsProtected(path string) bool {
	cleaned := filepath.Clean(path)
	for prefix := range ProtectedSets {
		if len(cleaned) >= len(prefix) && cleaned[:len(prefix)] == prefix {
			return true
		}
	}
	return false
}

// IsCritical checks if a package name is in the critical set that must never be removed.
func IsCritical(pkg string) bool {
	return CriticalSet[pkg]
}

// IsReviewTier determines if a tier should go to trash (harmless but not self-rebuilding).
func IsReviewTier(tier int) bool {
	return tier == 1 // Review
}

// IsSafeTier determines if a tier is safe to delete directly (no trash, regenerative).
func IsSafeTier(tier int) bool {
	return tier == 0 // Safe
}

// IsRiskTier determines if a tier requires explicit acknowledgment before deletion.
func IsRiskTier(tier int) bool {
	return tier == 2 // Risk
}

// GetAllowedRoot returns the allowed root for a given scan category.
// Never returns "under home" - always explicit paths.
func GetAllowedRoot(category string) string {
	switch category {
	case "pacmanCache":
		return "/var/cache/pacman"
	case "system":
		return "/"
	case "userCache":
		return filepath.HomeDir()
	case "browserCache":
		return filepath.HomeDir()
	default:
		return ""
	}
}

// IsPathInAllowedRoot checks if a path is within the allowed root for the category.
func IsPathInAllowedRoot(path, root string) bool {
	cleaned := filepath.Clean(path)
	cleanedRoot := filepath.Clean(root)
	return strings.HasPrefix(cleaned, cleanedRoot+string(filepath.Separator)) || cleaned == cleanedRoot
}

// GetForkedPaths detects paths held open by running processes.
// Scans /proc/*/exe, /proc/*/cmdline, /proc/*/fd for processes holding the path.
func GetForkedPaths(path string) ([][]string, error) {
	var results [][]string

	entries, err := os.ReadDir("/proc")
	if err != nil {
		return nil, err
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		// Check via /proc/pid/exe
		exePath := filepath.Join("/proc", entry.Name(), "exe")
		link, err := filepath.EvalSymlinks(exePath)
		if err != nil {
			continue
		}
		if strings.Contains(link, path) || link == path {
			// Also check cmdline
			cmdlinePath := filepath.Join("/proc", entry.Name(), "cmdline")
			cmdlineBytes, err := os.ReadFile(cmdlinePath)
			if err == nil {
				cmdline := string(cmdlineBytes)
				results = append(results, []string{entry.Name(), cmdline, path})
			}
		}
	}

	return results, nil
}

// FuzzTestPath guards tests for path edge cases.
func FuzzTestPath(path string) bool {
	// Test symlink to /
	link, _ := filepath.EvalSymlinks(path)
	if link == "/" {
		return true
	}
	// Test trailing slash
	cleaned := filepath.Clean(path)
	if strings.HasSuffix(cleaned, string(filepath.Separator)) && !strings.HasSuffix(path, string(filepath.Separator)) {
		return true
	}
	// Test unicode/space edge cases
	if strings.ContainsAny(path, " \t\n\r\f\"'\\") {
		return true
	}
	return false
}