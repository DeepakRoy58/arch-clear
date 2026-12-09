// Package pkgs discovers the files an installed application owns outside its
// package, so the apps screen can show and remove them.
package pkgs

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"

	"arch-clear/internal/hostdata"
)

// Leftover is one removable item belonging to an application.
type Leftover struct {
	Path      string
	Label     string
	Tier      string // proven, probable, speculative
	Kind      string // pacman, flatpak, file
	Package   string
	Size      int64
	Files     int64
	Empty     bool
	NoAccess  bool
	InUse     string
	Default   bool
	Directory bool
}

// AppDetail is the expanded card data for one desktop entry.
type AppDetail struct {
	ID        string
	Home      string
	Name      string
	Version   string
	Size      int64
	Active    int64
	Rows      []Leftover
	Protected string
}

var (
	ErrAppNotFound = errors.New("application was not found")
	cacheMu        sync.Mutex
	detailCache    = map[string]AppDetail{}
	neverNames     = map[string]bool{
		".ssh": true, ".gnupg": true, ".git": true, "keyrings": true, "wallets": true,
		".mozilla": true, ".config": true, "saves": true, "savegames": true,
	}
)

// Never returns true for a path that must never be offered, even when it matches.
func Never(path string) bool {
	if !filepath.IsAbs(path) {
		return true
	}
	parts := strings.Split(path, string(filepath.Separator))
	for index, part := range parts {
		lower := strings.ToLower(part)
		if lower == ".config" && index == len(parts)-1 {
			return true
		}
		if lower != ".config" && neverNames[lower] {
			return true
		}
		if strings.HasSuffix(lower, ".pem") || strings.HasSuffix(lower, ".key") {
			return true
		}
	}
	return false
}

// Identity is what an application is known by on disk.
type Identity struct {
	ID             string
	Name           string
	Package        string
	ExecBase       string
	DesktopFile    string
	Icon           string
	StartupWMClass string
	FlatpakID      string
	Source         string
}

// Variants returns the lowercase names to match, with dash and underscore forms.
func (identity Identity) Variants() []string {
	seen := map[string]bool{}
	var variants []string
	add := func(value string) {
		value = strings.ToLower(strings.TrimSpace(value))
		if len(value) < 2 {
			return
		}
		for _, form := range []string{value, strings.ReplaceAll(value, " ", "-"), strings.ReplaceAll(value, " ", "_"), strings.ReplaceAll(value, "-", "_")} {
			if !seen[form] {
				seen[form] = true
				variants = append(variants, form)
			}
		}
	}
	add(identity.Name)
	add(identity.StartupWMClass)
	add(identity.Package)
	add(identity.ExecBase)
	return variants
}

// IdentityFor builds the identity of one installed desktop application.
func IdentityFor(app hostdata.Application) Identity {
	identity := Identity{
		ID:          app.ID,
		Name:        app.Name,
		Package:     app.Package,
		DesktopFile: app.DesktopFile,
		Icon:        app.Icon,
		Source:      app.Source,
	}
	if app.Exec != "" {
		first := strings.Fields(app.Exec)[0]
		first = strings.Trim(first, `"'`)
		identity.ExecBase = filepath.Base(first)
	}
	if app.Source == "flatpak" {
		identity.FlatpakID = strings.TrimSuffix(filepath.Base(app.DesktopFile), ".desktop")
	}
	return identity
}

type scanner struct {
	home     string
	identity Identity
	rows     []Leftover
	seen     map[string]bool
	inUse    map[string]string
	running  string
}

// Discover finds every leftover for an identity under home. It never follows
// symlinks and never leaves the home directory.
func Discover(home string, identity Identity) ([]Leftover, error) {
	if home == "" || !filepath.IsAbs(home) {
		return nil, errors.New("home directory is unavailable")
	}
	root, err := os.Lstat(home)
	if err != nil || !root.IsDir() || root.Mode()&os.ModeSymlink != 0 {
		return nil, errors.New("home directory is not a real directory")
	}
	current := scanner{home: home, identity: identity, seen: map[string]bool{}, inUse: inUsePaths()}
	current.running = runningApp(identity)
	current.scan()
	sort.SliceStable(current.rows, func(i, j int) bool {
		left, right := current.rows[i], current.rows[j]
		if left.Tier != right.Tier {
			return tierRank(left.Tier) < tierRank(right.Tier)
		}
		if left.Label != right.Label {
			return left.Label < right.Label
		}
		return left.Path < right.Path
	})
	return current.rows, nil
}

func tierRank(tier string) int {
	switch tier {
	case "proven":
		return 0
	case "probable":
		return 1
	default:
		return 2
	}
}

func (s *scanner) scan() {
	home := s.home
	identity := s.identity
	variants := identity.Variants()

	// application: the package, flatpak or the app's own binary
	if identity.Package != "" && identity.Source != "flatpak" {
		s.add(Leftover{
			Path: "pacman package " + identity.Package, Label: ClassApplication, Tier: "proven",
			Kind: "pacman", Package: identity.Package, Default: true,
		})
	}
	if identity.FlatpakID != "" {
		s.add(Leftover{Path: "flatpak " + identity.FlatpakID, Label: ClassApplication, Tier: "proven", Kind: "flatpak", Package: identity.FlatpakID, Default: true})
		s.addRoot(filepath.Join(home, ".var", "app", identity.FlatpakID), "app data", "proven", true)
	}

	// desktop entry: only when it is a user file
	if strings.HasPrefix(identity.DesktopFile, filepath.Join(home, ".local")) {
		s.addRoot(identity.DesktopFile, "desktop entry", "proven", true)
	}

	// icon: only an absolute user icon under home
	if filepath.IsAbs(identity.Icon) && strings.HasPrefix(identity.Icon, home) {
		s.addRoot(identity.Icon, "icon", "proven", true)
	}

	// autostart entry
	if identity.DesktopFile != "" {
		s.addRoot(filepath.Join(home, ".config", "autostart", filepath.Base(identity.DesktopFile)), "autostart entry", "proven", true)
	}

	// systemd user units whose ExecStart is the app
	s.scanUnits()

	variantSet := map[string]bool{}
	for _, variant := range variants {
		variantSet[variant] = true
		for _, extra := range KnownAppExtra(variant) {
			s.addClassified(filepath.Join(home, extra.Path), extra.Class)
		}
	}
	roots := []struct {
		path  string
		label string
	}{
		{filepath.Join(home, ".config"), "config"},
		{filepath.Join(home, ".local", "share"), "app data"},
		{filepath.Join(home, ".local", "state"), "app data"},
		{filepath.Join(home, ".cache"), "cache"},
	}
	for _, root := range roots {
		entries, err := os.ReadDir(root.path)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			lower := strings.ToLower(entry.Name())
			if !variantSet[lower] {
				continue
			}
			target := filepath.Join(root.path, entry.Name())
			if root.label == "cache" {
				s.addClassified(target, Class{Label: "temporary cache", Tier: "safe", Cache: true})
				continue
			}
			fallback := Class{Label: ClassAppData, Tier: "review"}
			if strings.Contains(root.path, filepath.Join(".config")) {
				fallback = Class{Label: ClassSettings, Tier: "risk", Data: true}
			}
			s.addSplit(target, fallback, isBrowser(lower))
		}
	}

	// speculative: partial matches of 5 or more characters
	if len(identity.Name) >= 5 {
		needle := strings.ToLower(identity.Name)
		for _, root := range []string{
			filepath.Join(home, ".config"), filepath.Join(home, ".local", "share"),
			filepath.Join(home, ".local", "state"), filepath.Join(home, ".cache"),
		} {
			entries, err := os.ReadDir(root)
			if err != nil {
				continue
			}
			for _, entry := range entries {
				name := strings.ToLower(entry.Name())
				if len(name) >= 5 && strings.Contains(name, needle) && !s.seen[filepath.Join(root, entry.Name())] {
					s.addRoot(filepath.Join(root, entry.Name()), "possible leftover", "speculative", false)
				}
			}
		}
	}
}

func (s *scanner) scanUnits() {
	dir := filepath.Join(s.home, ".config", "systemd", "user")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	needles := []string{strings.ToLower(s.identity.ExecBase), strings.ToLower(s.identity.Name)}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".service") {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		text := strings.ToLower(string(data))
		for _, needle := range needles {
			if needle != "" && strings.Contains(text, needle) {
				s.addRoot(path, "systemd user unit", "proven", true)
				break
			}
		}
	}
}

var browserNames = map[string]bool{
	"chromium": true, "chrome": true, "google-chrome": true, "brave": true, "brave-browser": true,
	"firefox": true, "zen": true, "vivaldi": true, "opera": true, "thorium": true,
}

func isBrowser(name string) bool {
	return browserNames[name]
}

func (s *scanner) addSplit(dir string, fallback Class, browserOnly bool) {
	info, err := os.Lstat(dir)
	if err != nil || info.Mode()&os.ModeSymlink != 0 || Never(dir) {
		return
	}
	if !info.IsDir() {
		s.addClassified(dir, fallback)
		return
	}
	children, err := os.ReadDir(dir)
	if err != nil || len(children) == 0 {
		s.addClassified(dir, fallback)
		return
	}
	for _, child := range children {
		if child.Type()&os.ModeSymlink != 0 {
			continue
		}
		class := ClassifyName(child.Name())
		if browserOnly && !class.Cache {
			continue
		}
		s.addClassified(filepath.Join(dir, child.Name()), class)
	}
	s.seen[dir] = true
}

func (s *scanner) addClassified(path string, class Class) {
	info, err := os.Lstat(path)
	if err != nil || info.Mode()&os.ModeSymlink != 0 || Never(path) || s.seen[path] {
		return
	}
	row := Leftover{Path: path, Label: class.Label, Tier: class.Tier, Kind: "file", Directory: info.IsDir()}
	if inUse := s.inUse[path]; inUse != "" {
		row.InUse = inUse
	} else if class.Cache && s.running != "" {
		row.InUse = s.running
	} else if info.IsDir() {
		row.Size, row.Files = walkSize(path, s.home)
		row.Empty = row.Size == 0
	} else {
		row.Size = info.Size()
		row.Files = 1
		row.Empty = info.Size() == 0
	}
	if info.IsDir() {
		if handle, err := os.Open(path); err != nil {
			row.NoAccess = true
		} else {
			_ = handle.Close()
		}
	}
	row.Default = (class.Cache || class.Label == ClassApplication) && row.InUse == "" && !row.NoAccess
	s.add(row)
}

func (s *scanner) addRoot(path, label, tier string, ticked bool) {
	if path == "" || Never(path) || !strings.HasPrefix(path, s.home) {
		return
	}
	info, err := os.Lstat(path)
	if err != nil || info.Mode()&os.ModeSymlink != 0 {
		return
	}
	if s.seen[path] {
		return
	}
	row := Leftover{Path: path, Label: label, Tier: tier, Kind: "file", Directory: info.IsDir()}
	if inUse := s.inUse[path]; inUse != "" {
		row.InUse = inUse
	} else if info.IsDir() {
		size, files := walkSize(path, s.home)
		row.Size = size
		row.Files = files
		row.Empty = size == 0
	} else {
		row.Size = info.Size()
		row.Files = 1
		row.Empty = info.Size() == 0
	}
	if info.IsDir() {
		if handle, err := os.Open(path); err != nil {
			row.NoAccess = true
		} else {
			_ = handle.Close()
		}
	}
	row.Default = ticked && tier != "speculative" && row.InUse == "" && !row.NoAccess
	s.add(row)
}

func (s *scanner) add(row Leftover) {
	if s.seen[row.Path] {
		return
	}
	s.seen[row.Path] = true
	s.rows = append(s.rows, row)
}

// walkSize sums a path without following symlinks or crossing mounts.
func walkSize(path, home string) (int64, int64) {
	var size, files int64
	rootInfo, err := os.Lstat(path)
	if err != nil {
		return 0, 0
	}
	var rootDevice uint64
	if stat, ok := rootInfo.Sys().(*syscall.Stat_t); ok {
		rootDevice = uint64(stat.Dev)
	}
	_ = filepath.WalkDir(path, func(current string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			if entry != nil && entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if entry.Type()&os.ModeSymlink != 0 {
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return nil
		}
		if entry.IsDir() {
			if stat, ok := info.Sys().(*syscall.Stat_t); ok && uint64(stat.Dev) != rootDevice {
				return filepath.SkipDir
			}
			return nil
		}
		if info.Mode().IsRegular() {
			size += info.Size()
			files++
		}
		return nil
	})
	return size, files
}

// runningApp returns the process name when the app's main binary is running.
func runningApp(identity Identity) string {
	needles := []string{strings.ToLower(identity.ExecBase), strings.ToLower(filepath.Base(identity.Name))}
	for name := range processNames() {
		for _, needle := range needles {
			if needle != "" && needle != "." && name == needle {
				return name
			}
		}
	}
	return ""
}

// processNames returns the running process basenames.
func processNames() map[string]bool {
	names := map[string]bool{}
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return names
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		if cmdline, err := os.ReadFile(filepath.Join("/proc", entry.Name(), "cmdline")); err == nil {
			fields := strings.Fields(strings.ReplaceAll(string(cmdline), "\x00", " "))
			if len(fields) > 0 {
				names[strings.ToLower(filepath.Base(fields[0]))] = true
			}
		}
		if exe, err := os.Readlink(filepath.Join("/proc", entry.Name(), "exe")); err == nil {
			names[strings.ToLower(filepath.Base(exe))] = true
		}
	}
	return names
}

// inUsePaths maps a path prefix to the process name that holds it.
func inUsePaths() map[string]string {
	result := map[string]string{}
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return result
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		pid := entry.Name()
		if _, err := strconv.Atoi(pid); err != nil {
			continue
		}
		cmdline, err := os.ReadFile(filepath.Join("/proc", pid, "cmdline"))
		if err != nil {
			continue
		}
		name := ""
		for _, field := range strings.Split(string(cmdline), "\x00") {
			if strings.HasPrefix(field, "/") && !strings.HasPrefix(field, "/proc") {
				name = filepath.Base(strings.TrimSpace(field))
				result[field] = name
			}
		}
	}
	return result
}

// Cache keeps one detail per app for the session.
func Cache(id string, load func() (AppDetail, error)) (AppDetail, error) {
	cacheMu.Lock()
	if detail, ok := detailCache[id]; ok {
		cacheMu.Unlock()
		return detail, nil
	}
	cacheMu.Unlock()
	detail, err := load()
	if err != nil {
		return AppDetail{}, err
	}
	cacheMu.Lock()
	detailCache[id] = detail
	cacheMu.Unlock()
	return detail, nil
}

// Forget drops a cached app after a removal.
func Forget(id string) {
	cacheMu.Lock()
	delete(detailCache, id)
	cacheMu.Unlock()
}

// DirectorySize sums a directory without following symlinks.
func DirectorySize(path string) (int64, int64) {
	return walkSize(path, "")
}

// HomePath shortens a path for display with a tilde.
func HomePath(path, home string) string {
	if home != "" && strings.HasPrefix(path, home) {
		return "~" + strings.TrimPrefix(path, home)
	}
	return path
}
