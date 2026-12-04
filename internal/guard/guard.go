package guard

import (
	"lucky-os/arch-clear/internal/plan"
)

// ProtectedSets contains the explicit allowlist of paths that are never to be deleted.
// These are critical system paths that must never be removed, even by user request.
var ProtectedSets = map[string]bool{
	"/":                    true,
	"/usr":                 true,
	"/etc":                 true,
	"/boot":                true,
	"/var/lib/pacman":      true,
	"~/.ssh":               true,
	"~/.gnupg":             true,
	"~/.config":            true, // only named cache subfolders inside app folders are deletable
	"~/.local/share":       true,
	"~/.var/app":           true,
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
func IsProtected(path string) bool {
	cleaned := cleanPath(path)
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

// cleanPath resolves symlinks and normalizes the path.
func cleanPath(path string) string {
	// Resolve symlinks and normalize
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return path
	}
	// Normalize the path
	normalized := filepath.ToFileName(resolved)
	return normalized
}

// IsSafeTier determines if a tier is safe to delete directly (no trash, regenerative).
func IsSafeTier(tier plan.Tier) bool {
	return tier == plan.TierSafe
}

// IsReviewTier determines if a tier should go to trash (harmless but not self-rebuilding).
func IsReviewTier(tier plan.Tier) bool {
	return tier == plan.TierReview
}

// IsRiskTier determines if a tier requires explicit acknowledgment before deletion.
func IsRiskTier(tier plan.Tier) bool {
	return tier == plan.TierRisk
}