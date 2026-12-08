package guard

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/unix"
)

var (
	ErrInvalidPath     = errors.New("invalid path")
	ErrOutsideRoot     = errors.New("path is outside the allowed root")
	ErrProtectedPath   = errors.New("path is protected")
	ErrSymlink         = errors.New("symlinks are not allowed")
	ErrMountBoundary   = errors.New("path crosses a mount boundary")
	ErrUnsupportedFile = errors.New("path is not a regular file or directory")
)

// ProtectedSets contains paths that must never be removed.
var ProtectedSets = map[string]bool{
	"/":               true,
	"/dev":            true,
	"/usr":            true,
	"/etc":            true,
	"/boot":           true,
	"/proc":           true,
	"/root":           true,
	"/run":            true,
	"/sys":            true,
	"/var/lib/pacman": true,
	"~/.ssh":          true,
	"~/.gnupg":        true,
	"~/.config":       true,
	"~/.local/share":  true,
	"~/.var/app":      true,
	"~/.game":         true,
	"~/.wdm":          true,
}

// CriticalSet is the immutable set of package names that must never be removed.
var CriticalSet = map[string]bool{
	"base":           true,
	"linux":          true,
	"linux-headers":  true,
	"pacman":         true,
	"glibc":          true,
	"systemd":        true,
	"filesystem":     true,
	"coreutils":      true,
	"bash":           true,
	"polkit":         true,
	"linux-firmware": true,
}

// IsProtected reports whether path is a protected path or a descendant of one.
func IsProtected(path string) bool {
	if path == "" || !filepath.IsAbs(path) {
		return true
	}

	candidates := []string{filepath.Clean(path)}
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		candidates = append(candidates, filepath.Clean(resolved))
	}

	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return true
	}
	for protected, enabled := range ProtectedSets {
		if !enabled {
			continue
		}
		if strings.HasPrefix(protected, "~/") {
			if home == "" {
				continue
			}
			protected = filepath.Join(home, filepath.FromSlash(protected[2:]))
		}
		protected = filepath.Clean(protected)

		roots := []string{protected}
		if resolved, err := filepath.EvalSymlinks(protected); err == nil {
			roots = append(roots, filepath.Clean(resolved))
		}
		for _, candidate := range candidates {
			for _, root := range roots {
				if root == string(filepath.Separator) {
					if candidate == root {
						return true
					}
					continue
				}
				if isSameOrChild(candidate, root) {
					return true
				}
			}
		}
	}
	return false
}

// IsCritical reports whether pkg is a package that must not be removed.
func IsCritical(pkg string) bool {
	return CriticalSet[pkg]
}

func IsReviewTier(tier int) bool {
	return tier == 1
}

func IsSafeTier(tier int) bool {
	return tier == 0
}

func IsRiskTier(tier int) bool {
	return tier == 2
}

// GetAllowedRoot returns a narrow root for a scan category.
func GetAllowedRoot(category string) string {
	switch category {
	case "pacmanCache":
		return "/var/cache/pacman/pkg"
	default:
		return ""
	}
}

// IsPathInAllowedRoot reports whether path is the root or a component-wise descendant.
func IsPathInAllowedRoot(path, root string) bool {
	if !filepath.IsAbs(path) || !filepath.IsAbs(root) {
		return false
	}
	return isSameOrChild(filepath.Clean(path), filepath.Clean(root))
}

// ValidatePath confirms that path is a real, non-symlink file or directory below root.
// The returned path is relative to root and can be passed to an os.Root operation.
func ValidatePath(path, root string) (string, error) {
	if path == "" || root == "" || !filepath.IsAbs(path) || !filepath.IsAbs(root) {
		return "", ErrInvalidPath
	}
	cleanPath, cleanRoot := filepath.Clean(path), filepath.Clean(root)
	if path != cleanPath || root != cleanRoot {
		return "", fmt.Errorf("%w: path must be clean", ErrInvalidPath)
	}
	relative, err := filepath.Rel(cleanRoot, cleanPath)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrInvalidPath, err)
	}
	if relative == "." || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return "", ErrOutsideRoot
	}
	if IsProtected(cleanRoot) || IsProtected(cleanPath) {
		return "", ErrProtectedPath
	}

	resolvedRoot, err := filepath.EvalSymlinks(cleanRoot)
	if err != nil {
		return "", fmt.Errorf("%w: resolve root: %w", ErrInvalidPath, err)
	}
	if resolvedRoot != cleanRoot {
		return "", ErrSymlink
	}
	rootInfo, err := os.Lstat(cleanRoot)
	if err != nil {
		return "", fmt.Errorf("%w: inspect root: %w", ErrInvalidPath, err)
	}
	if rootInfo.Mode()&os.ModeSymlink != 0 {
		return "", ErrSymlink
	}
	if !rootInfo.IsDir() {
		return "", fmt.Errorf("%w: root is not a directory", ErrInvalidPath)
	}

	rootMount, err := mountID(cleanRoot)
	if err != nil {
		return "", fmt.Errorf("%w: inspect root mount: %w", ErrInvalidPath, err)
	}
	current := cleanRoot
	parts := strings.Split(relative, string(filepath.Separator))
	for index, part := range parts {
		current = filepath.Join(current, part)
		info, err := os.Lstat(current)
		if err != nil {
			return "", fmt.Errorf("%w: inspect target: %w", ErrInvalidPath, err)
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return "", ErrSymlink
		}
		if !info.IsDir() && !info.Mode().IsRegular() {
			return "", ErrUnsupportedFile
		}
		if index < len(parts)-1 && !info.IsDir() {
			return "", fmt.Errorf("%w: parent is not a directory", ErrInvalidPath)
		}
		targetMount, err := mountID(current)
		if err != nil {
			return "", fmt.Errorf("%w: inspect target mount: %w", ErrInvalidPath, err)
		}
		if targetMount != rootMount {
			return "", ErrMountBoundary
		}
	}
	return relative, nil
}

func mountID(path string) (uint64, error) {
	var stat unix.Statx_t
	if err := unix.Statx(unix.AT_FDCWD, path, unix.AT_SYMLINK_NOFOLLOW, unix.STATX_MNT_ID, &stat); err != nil {
		return 0, err
	}
	if stat.Mask&unix.STATX_MNT_ID == 0 {
		return 0, errors.New("filesystem did not report a mount id")
	}
	return stat.Mnt_id, nil
}

func isSameOrChild(path, root string) bool {
	relative, err := filepath.Rel(root, path)
	if err != nil {
		return false
	}
	return relative == "." || (relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator)))
}

// SandboxHome validates an ARCH_CLEAR_HOME override and returns the confined root.
// The directory must live under the system temp directory and carry the marker file.
func SandboxHome(path string) (string, error) {
	if path == "" {
		return "", ErrInvalidPath
	}
	clean := filepath.Clean(path)
	if !filepath.IsAbs(clean) || clean != path {
		return "", fmt.Errorf("%w: sandbox path must be absolute and clean", ErrInvalidPath)
	}
	tempRoot := filepath.Clean(os.TempDir())
	if !isSameOrChild(clean, tempRoot) || clean == tempRoot {
		return "", fmt.Errorf("%w: sandbox path must be inside %s", ErrOutsideRoot, tempRoot)
	}
	info, err := os.Lstat(clean)
	if err != nil {
		return "", fmt.Errorf("%w: inspect sandbox: %w", ErrInvalidPath, err)
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return "", fmt.Errorf("%w: sandbox must be a real directory", ErrInvalidPath)
	}
	marker := filepath.Join(clean, ".arch-clear-sandbox")
	markerInfo, err := os.Lstat(marker)
	if err != nil {
		return "", fmt.Errorf("%w: sandbox marker is missing", ErrInvalidPath)
	}
	if !markerInfo.Mode().IsRegular() {
		return "", fmt.Errorf("%w: sandbox marker is not a file", ErrInvalidPath)
	}
	return clean, nil
}

// GetForkedPaths detects executable paths that resolve to the requested path.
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
		pid := entry.Name()
		exePath := filepath.Join("/proc", pid, "exe")
		exe, err := filepath.EvalSymlinks(exePath)
		if err != nil || exe != path {
			continue
		}
		cmdline, err := os.ReadFile(filepath.Join("/proc", pid, "cmdline"))
		if err == nil {
			results = append(results, []string{pid, strings.ReplaceAll(string(cmdline), "\x00", " "), path})
		}
	}
	return results, nil
}
