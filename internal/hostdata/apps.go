package hostdata

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// Application is an installed desktop entry discovered from the host filesystem.
type Application struct {
	ID              string
	Name            string
	Version         string
	Package         string
	Source          string
	DesktopFile     string
	Exec            string
	Icon            string
	Sources         []string
	StartupWMClass  string
	Categories      []string
	Size            int64
	Installed       int64
	LastUsed        int64
	Startup         bool
	UpdateAvailable bool
}

type desktopRoot struct {
	path    string
	source  string
	startup bool
}

func Applications() ([]Application, error) {
	home, err := os.UserHomeDir()
	if err != nil || strings.TrimSpace(home) == "" {
		if err == nil {
			err = fmt.Errorf("home directory is unavailable")
		}
		return nil, fmt.Errorf("find home directory: %w", err)
	}

	packages, err := Packages()
	if err != nil {
		return nil, err
	}
	packageByName := make(map[string]Package, len(packages))
	for _, pkg := range packages {
		packageByName[pkg.Name] = pkg
	}

	roots := []desktopRoot{
		{path: "/usr/share/applications", source: "system"},
		{path: "/usr/local/share/applications", source: "system"},
		{path: "/var/lib/flatpak/exports/share/applications", source: "flatpak"},
		{path: filepath.Join(home, ".local/share/flatpak/exports/share/applications"), source: "flatpak"},
		{path: filepath.Join(home, ".local/share/applications"), source: "user"},
		{path: filepath.Join(home, ".config/autostart"), source: "user", startup: true},
	}

	var applications []Application
	for _, root := range roots {
		err := filepath.WalkDir(root.path, func(path string, entry os.DirEntry, walkErr error) error {
			if walkErr != nil {
				if os.IsNotExist(walkErr) && path == root.path {
					return filepath.SkipDir
				}
				return fmt.Errorf("read desktop entry %s: %w", path, walkErr)
			}
			if entry.IsDir() || !strings.EqualFold(filepath.Ext(entry.Name()), ".desktop") {
				return nil
			}
			file, err := os.Open(path)
			if err != nil {
				return fmt.Errorf("open desktop entry %s: %w", path, err)
			}
			values, err := parseDesktopEntry(file)
			closeErr := file.Close()
			if err != nil {
				return fmt.Errorf("parse desktop entry %s: %w", path, err)
			}
			if closeErr != nil {
				return fmt.Errorf("close desktop entry %s: %w", path, closeErr)
			}
			application, ok := applicationFromEntry(path, root, values)
			if !ok {
				return nil
			}
			if info, err := entry.Info(); err == nil {
				application.Installed = info.ModTime().Unix()
				application.LastUsed = info.ModTime().Unix()
			}
			if root.source == "flatpak" && application.Package == "" {
				application.Package = strings.TrimSuffix(filepath.Base(path), ".desktop")
				application.Source = "flatpak"
			}
			if application.Package != "" {
				if pkg, found := packageByName[application.Package]; found {
					application.Version = pkg.Version
					application.Size = pkg.Size
					application.UpdateAvailable = pkg.UpdateAvailable
				}
			}
			applications = append(applications, application)
			return nil
		})
		if err != nil {
			return nil, err
		}
	}

	if err := attachPacmanOwners(applications); err != nil {
		return nil, err
	}
	for index := range applications {
		if applications[index].Package == "" {
			continue
		}
		if pkg, found := packageByName[applications[index].Package]; found {
			applications[index].Version = pkg.Version
			applications[index].Size = pkg.Size
			applications[index].UpdateAvailable = pkg.UpdateAvailable
		}
	}
	applications = mergeApplications(applications)
	sort.Slice(applications, func(i, j int) bool {
		if applications[i].Name == applications[j].Name {
			return applications[i].DesktopFile < applications[j].DesktopFile
		}
		return strings.ToLower(applications[i].Name) < strings.ToLower(applications[j].Name)
	})
	return applications, nil
}

// mergeApplications folds desktop entries that describe the same app into one row.
func mergeApplications(applications []Application) []Application {
	order := make([]string, 0, len(applications))
	byKey := make(map[string]*Application, len(applications))
	for _, app := range applications {
		key := mergeKey(app)
		existing, ok := byKey[key]
		if !ok {
			copied := app
			copied.Sources = uniqueSource(copied.Sources, app.Source)
			byKey[key] = &copied
			order = append(order, key)
			continue
		}
		existing.Sources = uniqueSource(existing.Sources, app.Source)
		if existing.Package == "" && app.Package != "" {
			existing.Package = app.Package
			existing.Version = app.Version
			existing.Size = app.Size
			existing.UpdateAvailable = app.UpdateAvailable
			existing.Source = app.Source
		}
		if existing.Icon == "" {
			existing.Icon = app.Icon
		}
		if existing.StartupWMClass == "" {
			existing.StartupWMClass = app.StartupWMClass
		}
		if existing.Exec == "" {
			existing.Exec = app.Exec
		}
		if !strings.HasPrefix(existing.DesktopFile, "/usr") && strings.HasPrefix(app.DesktopFile, "/usr") {
			existing.DesktopFile = app.DesktopFile
		}
	}
	merged := make([]Application, 0, len(order))
	for _, key := range order {
		merged = append(merged, *byKey[key])
	}
	return merged
}

func uniqueSource(sources []string, source string) []string {
	if source == "" {
		return sources
	}
	for _, existing := range sources {
		if existing == source {
			return sources
		}
	}
	return append(sources, source)
}

func mergeKey(app Application) string {
	if app.Package != "" {
		return "pkg:" + app.Package
	}
	if app.StartupWMClass != "" {
		return "wm:" + strings.ToLower(app.StartupWMClass)
	}
	if app.Exec != "" {
		return "exec:" + strings.ToLower(strings.Fields(app.Exec)[0])
	}
	if app.Icon != "" {
		return "icon:" + strings.ToLower(app.Icon)
	}
	return "name:" + strings.ToLower(app.Name)
}

// isMimeHandler reports entries that only register a url or mime type.
func isMimeHandler(values map[string]string) bool {
	if !strings.Contains(values["Categories"], "X-MimeTypesSupported") {
		return false
	}
	return strings.TrimSpace(values["Exec"]) == "" || strings.HasPrefix(strings.TrimSpace(values["Exec"]), "xdg-open")
}

func parseDesktopEntry(file *os.File) (map[string]string, error) {
	values := make(map[string]string)
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 4096), 1024*1024)
	inDesktopEntry := false
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			inDesktopEntry = line == "[Desktop Entry]"
			continue
		}
		if !inDesktopEntry || line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, found := strings.Cut(line, "=")
		if found {
			values[key] = value
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return values, nil
}

func applicationFromEntry(path string, root desktopRoot, values map[string]string) (Application, bool) {
	name := strings.TrimSpace(values["Name"])
	execLine := strings.TrimSpace(values["Exec"])
	if name == "" || values["NoDisplay"] == "true" || values["Hidden"] == "true" {
		return Application{}, false
	}
	if isMimeHandler(values) {
		return Application{}, false
	}
	if execLine == "" && values["DBusActivatable"] != "true" {
		return Application{}, false
	}
	tryExec := strings.TrimSpace(values["TryExec"])
	if tryExec != "" {
		command := strings.Fields(tryExec)[0]
		if _, err := exec.LookPath(command); err != nil {
			return Application{}, false
		}
	}

	categories := make([]string, 0)
	for _, category := range strings.Split(values["Categories"], ";") {
		if category = strings.TrimSpace(category); category != "" {
			categories = append(categories, category)
		}
	}
	return Application{
		ID:             filepath.Clean(path),
		Name:           name,
		Source:         root.source,
		DesktopFile:    path,
		Exec:           execLine,
		Icon:           resolveIcon(values["Icon"]),
		StartupWMClass: strings.TrimSpace(values["StartupWMClass"]),
		Categories:     categories,
		Startup:        root.startup,
	}, true
}

func attachPacmanOwners(applications []Application) error {
	semaphore := make(chan struct{}, 8)
	errorsByIndex := make([]error, len(applications))
	var workers sync.WaitGroup

	for index := range applications {
		if applications[index].Source != "system" {
			continue
		}
		workers.Add(1)
		go func(index int) {
			defer workers.Done()
			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			owner, err := pacmanOwner(applications[index].DesktopFile)
			if err != nil {
				errorsByIndex[index] = err
				return
			}
			if owner != "" {
				applications[index].Package = owner
				applications[index].Source = "pacman"
			}
		}(index)
	}
	workers.Wait()
	for _, err := range errorsByIndex {
		if err != nil {
			return err
		}
	}
	return nil
}

func pacmanOwner(path string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	command := exec.CommandContext(ctx, "pacman", "-Qo", path)
	command.Env = append(os.Environ(), "LC_ALL=C")
	output, err := command.CombinedOutput()
	cancel()
	if err != nil {
		var exitError *exec.ExitError
		unowned := strings.Contains(string(output), "error: No package owns "+path)
		if errors.As(err, &exitError) && exitError.ExitCode() == 1 && unowned {
			return "", nil
		}
		return "", fmt.Errorf("query pacman owner for %s: %w: %s", path, err, strings.TrimSpace(string(output)))
	}
	left, right, found := strings.Cut(strings.TrimSpace(string(output)), " is owned by ")
	fields := strings.Fields(right)
	if !found || left != path || len(fields) == 0 {
		return "", fmt.Errorf("query pacman owner for %s: unexpected output %q", path, strings.TrimSpace(string(output)))
	}
	return fields[0], nil
}
