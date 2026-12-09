package api

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"arch-clear/internal/guard"
	"arch-clear/internal/hostdata"
	"arch-clear/internal/pkgs"
	"arch-clear/internal/plan"
	"arch-clear/internal/run"
)

// AppDetails returns the expanded card data for one desktop entry.
func (s *Service) AppDetails(id string) (pkgs.AppDetail, error) {
	if strings.TrimSpace(id) == "" {
		return pkgs.AppDetail{}, errors.New("application id is required")
	}
	return pkgs.Cache(id, func() (pkgs.AppDetail, error) {
		home, err := os.UserHomeDir()
		if err != nil || home == "" {
			return pkgs.AppDetail{}, fmt.Errorf("home directory is unavailable")
		}
		applications, err := hostdata.Applications()
		if err != nil {
			return pkgs.AppDetail{}, fmt.Errorf("read applications: %w", err)
		}
		var app *hostdata.Application
		for index := range applications {
			if applications[index].ID == id {
				app = &applications[index]
				break
			}
		}
		if app == nil {
			return pkgs.AppDetail{}, pkgs.ErrAppNotFound
		}
		rows, err := pkgs.Discover(home, pkgs.IdentityFor(*app))
		if err != nil {
			return pkgs.AppDetail{}, err
		}
		if app.Package != "" {
			if packages, err := hostdata.Packages(); err == nil {
				for _, pkg := range packages {
					if pkg.Name != app.Package {
						continue
					}
					for index := range rows {
						if rows[index].Path == "pacman package "+app.Package {
							rows[index].Size = pkg.Size
							rows[index].Files = 1
						}
					}
				}
			}
		}
		detail := pkgs.AppDetail{
			ID: app.ID, Home: home, Name: app.Name, Version: app.Version,
			Rows: rows,
		}
		for _, row := range rows {
			detail.Size += row.Size
			if row.Kind == "pacman" || row.Kind == "flatpak" {
				continue
			}
			if info, err := os.Stat(row.Path); err == nil {
				if stamp := info.ModTime().Unix(); stamp > detail.Active {
					detail.Active = stamp
				}
			}
		}
		if app.Package == "" && detail.Version == "" {
			detail.Version = appimageVersion(app.DesktopFile)
		}
		sort.SliceStable(rows, func(i, j int) bool {
			return tierOrder(rows[i].Tier) < tierOrder(rows[j].Tier)
		})
		detail.Rows = rows
		return detail, nil
	})
}

// ForgetApp drops an app's cached details after a removal.
func (s *Service) ForgetApp(id string) {
	pkgs.Forget(id)
}

func tierOrder(tier string) int {
	switch tier {
	case "proven":
		return 0
	case "probable":
		return 1
	default:
		return 2
	}
}

func appimageVersion(desktopFile string) string {
	data, err := os.ReadFile(desktopFile)
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(data), "\n") {
		key, value, found := strings.Cut(line, "=")
		if found && strings.TrimSpace(key) == "X-AppImage-Version" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

// ActiveLabel renders the newest mtime as a short age, or nothing.
func ActiveLabel(unix int64) string {
	if unix <= 0 {
		return ""
	}
	age := time.Since(time.Unix(unix, 0))
	switch {
	case age < time.Hour:
		return "active just now"
	case age < 24*time.Hour:
		return fmt.Sprintf("active %d hours ago", int(age.Hours()))
	case age < 30*24*time.Hour:
		return fmt.Sprintf("active %d days ago", int(age.Hours()/24))
	default:
		return "active months ago"
	}
}

// PreviewLeftovers validates leftover paths and hashes the removal plan.
func (s *Service) PreviewLeftovers(paths []string) (CleanupPreview, error) {
	items, err := leftoverItems(paths)
	if err != nil {
		return CleanupPreview{}, err
	}
	p := plan.PlanFromItems(items)
	hash, err := p.Hash()
	if err != nil {
		return CleanupPreview{}, fmt.Errorf("hash leftover plan: %w", err)
	}
	return CleanupPreview{Items: p.Items, PlanHash: hash, TotalSize: p.TotalSize}, nil
}

// ExecuteLeftovers revalidates the hash and removes the leftover paths.
func (s *Service) ExecuteLeftovers(paths []string, expectedHash string) (CleanupResult, error) {
	items, err := leftoverItems(paths)
	if err != nil {
		return CleanupResult{}, err
	}
	p := plan.PlanFromItems(items)
	hash, err := p.Hash()
	if err != nil {
		return CleanupResult{}, fmt.Errorf("hash leftover plan: %w", err)
	}
	if hash != expectedHash {
		return CleanupResult{}, errors.New("leftover plan changed; review it again")
	}
	result := CleanupResult{PlanHash: hash, Steps: make([]run.Progress, 0, len(p.Items))}
	if err := s.executor().ExecutePlanWithProgress(p, func(step run.Progress) {
		result.Steps = append(result.Steps, step)
	}); err != nil {
		return result, fmt.Errorf("execute leftover plan: %w", err)
	}
	recordSteps(result.Steps, p.Items)
	result.Finished = true
	return result, nil
}

func leftoverItems(paths []string) ([]plan.Item, error) {
	if len(paths) == 0 {
		return nil, errors.New("select at least one leftover")
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return nil, fmt.Errorf("home directory is unavailable")
	}
	seen := map[string]bool{}
	items := make([]plan.Item, 0, len(paths))
	for _, path := range paths {
		if seen[path] {
			return nil, errors.New("leftover selection contains duplicates")
		}
		seen[path] = true
		relative, err := guard.ValidatePath(path, home)
		if err != nil {
			return nil, fmt.Errorf("refuse %s: %w", path, err)
		}
		full := filepath.Join(home, relative)
		info, err := os.Lstat(full)
		if err != nil {
			return nil, fmt.Errorf("inspect leftover: %w", err)
		}
		size := info.Size()
		if info.IsDir() {
			size, _ = pkgs.DirectorySize(full)
		}
		items = append(items, plan.Item{Path: full, Size: size, Tier: 1, Reason: "leftover data", Description: "leftover data"})
	}
	return items, nil
}

// AppCacheSizes returns the regenerable cache size per application id.
func (s *Service) AppCacheSizes() (map[string]int64, error) {
	applications, err := hostdata.Applications()
	if err != nil {
		return nil, fmt.Errorf("read applications: %w", err)
	}
	sizes := make(map[string]int64, len(applications))
	for _, app := range applications {
		detail, err := s.AppDetails(app.ID)
		if err != nil {
			continue
		}
		for _, row := range detail.Rows {
			if row.Label == pkgs.ClassCache {
				sizes[app.ID] += row.Size
			}
		}
	}
	return sizes, nil
}
