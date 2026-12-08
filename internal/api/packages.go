package api

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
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
}

// AppRemovalPreview is a validated package selection awaiting confirmation.
type AppRemovalPreview struct {
	Packages  []AppRemovalItem
	TotalSize int64
	PlanHash  string
}

var installedPackages = hostdata.Packages

var lookPath = exec.LookPath

var runCommand = func(ctx context.Context, name string, args ...string) ([]byte, error) {
	command := exec.CommandContext(ctx, name, args...)
	command.Env = append(os.Environ(), "LC_ALL=C")
	return command.CombinedOutput()
}

// PreviewPackageRemoval validates installed pacman packages and hashes the selection.
func (s *Service) PreviewPackageRemoval(names []string) (AppRemovalPreview, error) {
	packages, err := validatePackageSelection(names)
	if err != nil {
		return AppRemovalPreview{}, err
	}
	total := int64(0)
	items := make([]AppRemovalItem, 0, len(packages))
	for _, pkg := range packages {
		total += pkg.Size
		items = append(items, AppRemovalItem{Name: pkg.Name, Size: pkg.Size})
	}
	hash := packageSelectionHash(packages)
	return AppRemovalPreview{Packages: items, TotalSize: total, PlanHash: hash}, nil
}

// ExecutePackageRemoval removes the validated packages through pkexec.
func (s *Service) ExecutePackageRemoval(names []string, expectedHash string) (CleanupResult, error) {
	packages, err := validatePackageSelection(names)
	if err != nil {
		return CleanupResult{}, err
	}
	hash := packageSelectionHash(packages)
	if hash != expectedHash {
		return CleanupResult{}, errors.New("package selection changed; review it again")
	}
	result := CleanupResult{PlanHash: hash, Steps: make([]run.Progress, 0, len(packages))}
	if run.IsDemoMode() {
		for index := range packages {
			result.Steps = append(result.Steps, run.Progress{
				Index: index + 1, Total: len(packages), Status: "skipped",
				Message: "demo mode, nothing is removed",
			})
		}
		result.Finished = true
		return result, nil
	}
	if _, err := lookPath("pkexec"); err != nil {
		return result, errors.New("pkexec is unavailable; install polkit to remove packages")
	}

	args := []string{"pacman", "-Rns", "--noconfirm", "--"}
	for _, pkg := range packages {
		args = append(args, pkg.Name)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	output, err := runCommand(ctx, "pkexec", args...)
	cancel()
	if err != nil {
		message := strings.TrimSpace(string(output))
		if message == "" {
			message = err.Error()
		}
		return result, fmt.Errorf("remove packages: %w: %s", err, message)
	}
	for index, pkg := range packages {
		result.Steps = append(result.Steps, run.Progress{
			Index: index + 1, Total: len(packages), Status: "removed", Message: pkg.Name,
		})
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		for _, pkg := range packages {
			_ = oplog.Append(home, oplog.Entry{Action: "uninstall", Detail: pkg.Name, Bytes: pkg.Size, Result: "removed"})
		}
	}
	result.Finished = true
	return result, nil
}

func validatePackageSelection(names []string) ([]hostdata.Package, error) {
	if len(names) == 0 {
		return nil, errors.New("select at least one package")
	}
	installed, err := installedPackages()
	if err != nil {
		return nil, fmt.Errorf("read installed packages: %w", err)
	}
	byName := make(map[string]hostdata.Package, len(installed))
	for _, pkg := range installed {
		byName[pkg.Name] = pkg
	}
	seen := make(map[string]struct{}, len(names))
	selected := make([]hostdata.Package, 0, len(names))
	for _, name := range names {
		if name == "" || strings.HasPrefix(name, "-") || strings.ContainsAny(name, " \t\n/\\") {
			return nil, fmt.Errorf("invalid package name %q", name)
		}
		if guard.IsCritical(name) {
			return nil, fmt.Errorf("refuse to remove critical package %s", name)
		}
		if _, exists := seen[name]; exists {
			return nil, fmt.Errorf("package %s is selected twice", name)
		}
		pkg, ok := byName[name]
		if !ok {
			return nil, fmt.Errorf("package %s is not installed", name)
		}
		seen[name] = struct{}{}
		selected = append(selected, pkg)
	}
	sort.Slice(selected, func(i, j int) bool { return selected[i].Name < selected[j].Name })
	return selected, nil
}

func packageSelectionHash(packages []hostdata.Package) string {
	lines := make([]string, 0, len(packages))
	for _, pkg := range packages {
		lines = append(lines, pkg.Name)
	}
	digest := sha256.Sum256([]byte("v1\n" + strings.Join(lines, "\n")))
	return hex.EncodeToString(digest[:])
}
