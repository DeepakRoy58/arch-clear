package api

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"sort"
	"strings"
	"time"

	"arch-clear/internal/guard"
	"arch-clear/internal/hostdata"
	"arch-clear/internal/oplog"
	"arch-clear/internal/run"
)

// AppRemovalItem is one package shown in the uninstall confirmation.
type AppRemovalItem struct {
	Name string
	Size int64
	Kind string
}

// AppRemovalPreview is a validated package selection awaiting confirmation.
type AppRemovalPreview struct {
	Packages  []AppRemovalItem
	TotalSize int64
	PlanHash  string
}

type removalSelection struct {
	Pacman  []hostdata.Package
	Flatpak []string
}

var installedPackages = hostdata.Packages

var installedFlatpaks = readInstalledFlatpaks

var lookPath = exec.LookPath

var runCommand = func(ctx context.Context, name string, args ...string) ([]byte, error) {
	command := exec.CommandContext(ctx, name, args...)
	command.Env = append(os.Environ(), "LC_ALL=C")
	return command.CombinedOutput()
}

func readInstalledFlatpaks() ([]string, error) {
	if _, err := lookPath("flatpak"); err != nil {
		return nil, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	output, err := runCommand(ctx, "flatpak", "list", "--app", "--columns=application")
	if err != nil {
		return nil, fmt.Errorf("list flatpak apps: %w", err)
	}
	ids := []string{}
	for _, line := range strings.Split(string(output), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			ids = append(ids, line)
		}
	}
	return ids, nil
}

// PreviewPackageRemoval validates installed pacman and flatpak packages and hashes the selection.
func (s *Service) PreviewPackageRemoval(names []string) (AppRemovalPreview, error) {
	selection, err := validateRemovalSelection(names)
	if err != nil {
		return AppRemovalPreview{}, err
	}
	total := int64(0)
	items := make([]AppRemovalItem, 0, len(selection.Pacman)+len(selection.Flatpak))
	for _, pkg := range selection.Pacman {
		total += pkg.Size
		items = append(items, AppRemovalItem{Name: pkg.Name, Size: pkg.Size, Kind: "pacman"})
	}
	for _, id := range selection.Flatpak {
		items = append(items, AppRemovalItem{Name: id, Size: 0, Kind: "flatpak"})
	}
	return AppRemovalPreview{Packages: items, TotalSize: total, PlanHash: removalHash(selection)}, nil
}

// ExecutePackageRemoval removes the validated packages through pkexec or flatpak.
func (s *Service) ExecutePackageRemoval(names []string, expectedHash string) (CleanupResult, error) {
	selection, err := validateRemovalSelection(names)
	if err != nil {
		return CleanupResult{}, err
	}
	hash := removalHash(selection)
	if hash != expectedHash {
		return CleanupResult{}, errors.New("package selection changed; review it again")
	}
	count := len(selection.Pacman) + len(selection.Flatpak)
	result := CleanupResult{PlanHash: hash, Steps: make([]run.Progress, 0, count)}
	if run.IsDemoMode() {
		for index := 0; index < count; index++ {
			result.Steps = append(result.Steps, run.Progress{
				Index: index + 1, Total: count, Status: "skipped",
				Message: "demo mode, nothing is removed",
			})
		}
		result.Finished = true
		return result, nil
	}

	if len(selection.Pacman) > 0 {
		if _, err := lookPath("pkexec"); err != nil {
			return result, errors.New("pkexec is unavailable; install polkit to remove packages")
		}
		// plain -R: no recursive dependency removal and no config deletion.
		// pacman refuses when another package still depends on the target.
		args := []string{"pacman", "-R", "--noconfirm", "--"}
		for _, pkg := range selection.Pacman {
			args = append(args, pkg.Name)
		}
		if err := runPrivileged(args); err != nil {
			return result, err
		}
	}
	if len(selection.Flatpak) > 0 {
		if _, err := lookPath("flatpak"); err != nil {
			return result, errors.New("flatpak is unavailable")
		}
		args := append([]string{"uninstall", "-y", "--noninteractive"}, selection.Flatpak...)
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
		output, err := runCommand(ctx, "flatpak", args...)
		cancel()
		if err != nil {
			return result, commandError("remove flatpak apps", output, err)
		}
	}

	index := 0
	for _, pkg := range selection.Pacman {
		index++
		result.Steps = append(result.Steps, run.Progress{Index: index, Total: count, Status: "removed", Message: pkg.Name})
	}
	for _, id := range selection.Flatpak {
		index++
		result.Steps = append(result.Steps, run.Progress{Index: index, Total: count, Status: "removed", Message: id})
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		for _, pkg := range selection.Pacman {
			_ = oplog.Append(home, oplog.Entry{Action: "uninstall", Detail: pkg.Name, Bytes: pkg.Size, Result: "removed"})
		}
		for _, id := range selection.Flatpak {
			_ = oplog.Append(home, oplog.Entry{Action: "uninstall", Detail: id, Result: "removed"})
		}
	}
	result.Finished = true
	return result, nil
}

func runPrivileged(args []string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()
	output, err := runCommand(ctx, "pkexec", args...)
	if err != nil {
		return commandError("remove packages", output, err)
	}
	return nil
}

func commandError(action string, output []byte, err error) error {
	message := strings.TrimSpace(string(output))
	if message == "" {
		message = err.Error()
	}
	return fmt.Errorf("%s: %w: %s", action, err, message)
}

func validateRemovalSelection(names []string) (removalSelection, error) {
	if len(names) == 0 {
		return removalSelection{}, errors.New("select at least one package")
	}
	installed, err := installedPackages()
	if err != nil {
		return removalSelection{}, fmt.Errorf("read installed packages: %w", err)
	}
	flatpaks, err := installedFlatpaks()
	if err != nil {
		return removalSelection{}, err
	}
	byName := make(map[string]hostdata.Package, len(installed))
	for _, pkg := range installed {
		byName[pkg.Name] = pkg
	}
	flatpakSet := make(map[string]bool, len(flatpaks))
	for _, id := range flatpaks {
		flatpakSet[id] = true
	}

	seen := make(map[string]struct{}, len(names))
	selection := removalSelection{}
	for _, name := range names {
		if name == "" || strings.HasPrefix(name, "-") || strings.ContainsAny(name, " \t\n/\\") {
			return removalSelection{}, fmt.Errorf("invalid package name %q", name)
		}
		if guard.IsCritical(name) {
			return removalSelection{}, fmt.Errorf("refuse to remove critical package %s", name)
		}
		if _, exists := seen[name]; exists {
			return removalSelection{}, fmt.Errorf("package %s is selected twice", name)
		}
		seen[name] = struct{}{}
		if pkg, ok := byName[name]; ok {
			selection.Pacman = append(selection.Pacman, pkg)
			continue
		}
		if flatpakSet[name] {
			selection.Flatpak = append(selection.Flatpak, name)
			continue
		}
		return removalSelection{}, fmt.Errorf("package %s is not installed", name)
	}
	sort.Slice(selection.Pacman, func(i, j int) bool { return selection.Pacman[i].Name < selection.Pacman[j].Name })
	sort.Strings(selection.Flatpak)
	return selection, nil
}

func removalHash(selection removalSelection) string {
	lines := make([]string, 0, len(selection.Pacman)+len(selection.Flatpak))
	for _, pkg := range selection.Pacman {
		lines = append(lines, "pacman:"+pkg.Name)
	}
	for _, id := range selection.Flatpak {
		lines = append(lines, "flatpak:"+id)
	}
	sort.Strings(lines)
	digest := sha256.Sum256([]byte("v1\n" + strings.Join(lines, "\n")))
	return hex.EncodeToString(digest[:])
}

// runHelper sends one payload to the privileged helper through pkexec.
var runHelper = func(payload []byte) error {
	executable, err := os.Executable()
	if err != nil {
		return fmt.Errorf("find executable: %w", err)
	}
	command := exec.Command("pkexec", executable, "helper")
	command.Stdin = bytes.NewReader(payload)
	command.Env = append(os.Environ(), "LC_ALL=C")
	var stderr bytes.Buffer
	command.Stderr = &stderr
	if err := command.Run(); err != nil {
		message := strings.TrimSpace(stderr.String())
		if message == "" {
			message = err.Error()
		}
		return fmt.Errorf("helper failed: %s", strings.ToLower(message))
	}
	return nil
}

// MarkPackage changes the install reason of an installed package through the helper.
func (s *Service) MarkPackage(name string, asDependency bool) error {
	if name == "" || strings.HasPrefix(name, "-") || strings.ContainsAny(name, " \t\n/\\") {
		return fmt.Errorf("invalid package name %q", name)
	}
	if guard.IsCritical(name) {
		return fmt.Errorf("refuse to change critical package %s", name)
	}
	installed, err := installedPackages()
	if err != nil {
		return fmt.Errorf("read installed packages: %w", err)
	}
	found := false
	for _, pkg := range installed {
		if pkg.Name == name {
			found = true
			break
		}
	}
	if !found {
		return fmt.Errorf("package %s is not installed", name)
	}
	if run.IsDemoMode() {
		return errors.New("demo mode, nothing is changed")
	}
	if _, err := lookPath("pkexec"); err != nil {
		return errors.New("pkexec is unavailable; install polkit to change package state")
	}
	payload, err := json.Marshal(run.HelperPlan{Operation: "mark", Names: []string{name}, AsDeps: asDependency})
	if err != nil {
		return fmt.Errorf("encode helper plan: %w", err)
	}
	return runHelper(payload)
}

// PackageFiles counts the files owned by an installed package.
func (s *Service) PackageFiles(name string) (int, error) {
	if name == "" || strings.HasPrefix(name, "-") || strings.ContainsAny(name, " \t\n/\\") {
		return 0, fmt.Errorf("invalid package name %q", name)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	output, err := runCommand(ctx, "pacman", "-Ql", name)
	if err != nil {
		return 0, commandError("list package files", output, err)
	}
	count := 0
	for _, line := range strings.Split(string(output), "\n") {
		if strings.TrimSpace(line) != "" {
			count++
		}
	}
	return count, nil
}

// WhyChain returns the shortest chain from a package up to an explicit one.
// The first element is the package itself. An orphan returns just itself.
func WhyChain(name string, packages []hostdata.Package) ([]string, string) {
	byName := make(map[string]hostdata.Package, len(packages))
	for _, pkg := range packages {
		byName[pkg.Name] = pkg
	}
	target, ok := byName[name]
	if !ok {
		return []string{name}, "not installed"
	}
	if target.InstallReason == "explicit" {
		return []string{name}, "installed by you"
	}
	type node struct {
		name string
		path []string
	}
	queue := []node{{name: name, path: []string{name}}}
	seen := map[string]bool{name: true}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		pkg := byName[current.name]
		for _, parent := range pkg.RequiredBy {
			if seen[parent] {
				continue
			}
			next := byName[parent]
			if _, found := byName[parent]; !found {
				continue
			}
			path := append(append([]string{}, current.path...), parent)
			if next.InstallReason == "explicit" {
				return path, ""
			}
			seen[parent] = true
			queue = append(queue, node{name: parent, path: path})
		}
	}
	return []string{name}, "nothing needs it"
}
