package guard

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

// protectedRoots are the filesystem roots that can never be removed under any circumstances.
var protectedRoots = []string{
	"/",
	"/usr",
	"/etc",
	"/boot",
	"/var/lib/pacman",
}

// protectedNames are directory/file names that are always forbidden.
var protectedNames = map[string]bool{
	".git": true,
	".ssh": true,
	".gnupg": true,
}

// Allowlist maps categories to their allowed root paths.
type Allowlist map[string]string

// IsProtected returns true if the path is in the forever-protected set.
// No override is ever allowed for these paths.
func IsProtected(path string) bool {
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

// IsProtectedName returns true if the given name is in the protected set.
func IsProtectedName(name string) bool {
	if n, ok := protectedNames[name]; ok {
		return n
	}
	// Also check any name starting with .git
	if strings.HasPrefix(name, ".git") {
		return true
	}
	return false
}

// Allow checks if a path is within the allowed root for the given category.
func (a Allowlist) Allow(path, category string) bool {
	root, ok := a[category]
	if !ok {
		return false
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return false
	}
	abs = filepath.Clean(abs)
	root = filepath.Clean(root)
	if resolvedRoot, err := filepath.EvalSymlinks(root); err == nil {
		root = filepath.Clean(resolvedRoot)
	}
	if resolvedAbs, err := filepath.EvalSymlinks(abs); err == nil {
		abs = filepath.Clean(resolvedAbs)
	}
	return abs == root || strings.HasPrefix(abs+"/", root+"/")
}

// ValidatePath checks a path for deletion safety.
// It resolves symlinks, checks protected roots, allowlist, and protected names.
// Returns an error if the path should not be deleted.
func ValidatePath(path, category string, allow Allowlist) error {
	// Absolute hard no: protected roots
	if IsProtected(path) {
		return fmt.Errorf("path %s is protected and cannot be removed", path)
	}

	// Check allowlist for the category
	if !allow.Allow(path, category) {
		return fmt.Errorf("path %s is not within allowed root for category %s", path, category)
	}

	// Resolve symlinks and clean the path
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return fmt.Errorf("cannot resolve path %s: %w", path, err)
	}

	resolved = filepath.Clean(resolved)

	// Re-check protected roots and allowlist after resolution
	if IsProtected(resolved) {
		return fmt.Errorf("resolved path %s escapes into a protected root", resolved)
	}
	if !allow.Allow(resolved, category) {
		return fmt.Errorf("resolved path %s escapes allowed root for category %s", resolved, category)
	}

	// Check protected names in path components
	parts := strings.Split(resolved, "/")
	for _, part := range parts {
		if part == "" {
			continue
		}
		if IsProtectedName(part) {
			return fmt.Errorf("path %s contains protected name %s", resolved, part)
		}
	}

	// Check mount points (basic check)
	if isMountPoint(resolved) {
		return fmt.Errorf("path %s is a mount point and cannot be removed", resolved)
	}

	return nil
}

// isMountPoint checks if a path is a mount point by comparing device numbers.
func isMountPoint(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	parent := filepath.Dir(path)
	if parent == path {
		return false
	}
	parentInfo, err := os.Stat(parent)
	if err != nil {
		return false
	}
	// Compare device numbers using syscall.Stat_t
	stat := info.Sys().(*syscall.Stat_t)
	parentStat := parentInfo.Sys().(*syscall.Stat_t)
	return stat.Dev != parentStat.Dev
}

// RunningProcessCheck checks if a path is held open by a running process.
// Returns (isHeld, reason).
func RunningProcessCheck(path string) (held bool, reason string) {
	target, err := filepath.Abs(path)
	if err != nil {
		return false, ""
	}
	target = filepath.Clean(target)
	if resolved, err := filepath.EvalSymlinks(target); err == nil {
		target = filepath.Clean(resolved)
	}

	procEntries, err := os.ReadDir("/proc")
	if err != nil {
		return false, ""
	}
	for _, procEntry := range procEntries {
		pid := procEntry.Name()
		if !isNumeric(pid) {
			continue
		}
		procDir := filepath.Join("/proc", pid)
		name := processName(procDir)

		if exe, err := os.Readlink(filepath.Join(procDir, "exe")); err == nil {
			if pathsOverlap(target, cleanProcPath(exe)) {
				return true, "in use by " + name
			}
		}

		if cmdline, err := os.ReadFile(filepath.Join(procDir, "cmdline")); err == nil {
			for _, arg := range strings.Split(string(cmdline), "\x00") {
				if arg == "" {
					continue
				}
				candidate := arg
				if abs, err := filepath.Abs(candidate); err == nil {
					candidate = filepath.Clean(abs)
				}
				if pathsOverlap(target, candidate) {
					return true, "in use by " + name
				}
			}
		}

		fdDir := filepath.Join(procDir, "fd")
		if fds, err := os.ReadDir(fdDir); err == nil {
			for _, fd := range fds {
				linked, err := os.Readlink(filepath.Join(fdDir, fd.Name()))
				if err != nil {
					continue
				}
				if pathsOverlap(target, cleanProcPath(linked)) {
					return true, "in use by " + name
				}
			}
		}
	}
	return false, ""
}

func isNumeric(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func processName(procDir string) string {
	if data, err := os.ReadFile(filepath.Join(procDir, "comm")); err == nil {
		name := strings.TrimSpace(string(data))
		if name != "" {
			return name
		}
	}
	return "unknown process"
}

func cleanProcPath(path string) string {
	if suffix := " (deleted)"; strings.HasSuffix(path, suffix) {
		path = strings.TrimSuffix(path, suffix)
	}
	return filepath.Clean(path)
}

func pathsOverlap(a, b string) bool {
	a = filepath.Clean(a)
	b = filepath.Clean(b)
	if a == "." || b == "." || a == "" || b == "" {
		return false
	}
	return a == b || strings.HasPrefix(a+string(os.PathSeparator), b+string(os.PathSeparator)) || strings.HasPrefix(b+string(os.PathSeparator), a+string(os.PathSeparator))
}

// SafeDelete removes a path according to its tier.
// tier "safe": delete directly (item regenerates).
// tier "review": move to freedesktop trash.
// Returns bytes freed and error.
func SafeDelete(path, tier string) (int64, error) {
	var bytes int64
	var err error

	switch tier {
	case "safe":
		bytes, err = deleteDirect(path)
	case "review":
		bytes, err = deleteToTrash(path)
	default:
		return 0, fmt.Errorf("unknown tier %s", tier)
	}

	if err == nil {
		logOperation(path, tier, bytes, "success")
	}
	return bytes, err
}

// deleteDirect removes a file or directory directly.
func deleteDirect(path string) (int64, error) {
	info, err := os.Stat(path)
	if err != nil {
		return 0, err
	}
	var removed int64
	if info.IsDir() {
		removed, err = removeDirWithCount(path)
	} else {
		removed = 1 // placeholder byte count
		err = os.Remove(path)
	}
	return removed, err
}

// removeDirWithCount walks a directory, sums file sizes, then removes it.
func removeDirWithCount(path string) (int64, error) {
	var total int64
	err := filepath.Walk(path, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			// Skip files we can't stat
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}
		if !info.IsDir() {
			total += info.Size()
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	err = os.RemoveAll(path)
	return total, err
}

// deleteToTrash moves a file/directory to the freedesktop trash.
// Implements a minimal subset of the trash spec.
func deleteToTrash(path string) (int64, error) {
	// freedesktop trash spec:
	// ~/.local/share/Trash/files/<original-name>
	// ~/.local/share/Trash/info/<uuid>.info
	// info file contains Path, Truncated, DeleteOnDeletion fields

	// Get the filename (basename)
	base := filepath.Base(path)

	// Trash directory
	home := os.Getenv("HOME")
	if home == "" {
		home = "/tmp"
	}
	trashDir := filepath.Join(home, ".local/share/Trash/files")
	trashInfo := filepath.Join(home, ".local/share/Trash/info")

	os.MkdirAll(trashDir, 0700)
	os.MkdirAll(trashInfo, 0700)

	// Move the file/dir to trash
	dest := filepath.Join(trashDir, base)

	// For directories, we need to move the whole tree
	// Use rename if on same filesystem, otherwise copy+delete
	err := os.Rename(path, dest)
	if err != nil {
		// Fallback: not implemented fully for now
		return 0, fmt.Errorf("cannot move to trash: %w", err)
	}

	// Write trash info file
	infoName := base + ".info"
	infoPath := filepath.Join(trashInfo, infoName)
	infoContent := fmt.Sprintf(`{"Path": "%s", "Truncated": false, "DeleteOnDeletion": false}`, path)
	err = os.WriteFile(infoPath, []byte(infoContent), 0644)
	if err != nil {
		// Try to undo the move
		os.Rename(dest, path)
		return 0, err
	}

	// Calculate bytes before move
	info, err := os.Stat(dest)
	var bytes int64
	if err == nil {
		bytes = info.Size()
	}
	return bytes, nil
}

// logOperation appends a JSON line to the operations log file.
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

	data, err := json.Marshal(entry)
	if err != nil {
		return
	}

	// Append to file
	f, err := os.OpenFile(logFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return
	}
	defer f.Close()
	f.Write(data)
	f.WriteString("\n") // use WriteString not WriteByte
}