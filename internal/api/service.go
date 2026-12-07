package api

import (
	"fmt"
	"os"
	"strings"

	"arch-clear/internal/plan"
	"arch-clear/internal/run"
	"arch-clear/internal/scan/browser"
	"arch-clear/internal/scan/developer"
	"arch-clear/internal/scan/disk"
	"arch-clear/internal/scan/pacman"
)

// Service exposes read-only scan data and startup signals to the Wails frontend.
type Service struct {
	logStage func(string)
}

// NewService creates the API service.
func NewService(logStage func(string)) *Service {
	return &Service{logStage: logStage}
}

// DemoMode reports whether destructive operations are disabled for this process.
func (s *Service) DemoMode() bool {
	return run.IsDemoMode()
}

// FrontendReady records that the mounted frontend reached its backend API.
func (s *Service) FrontendReady() {
	if s.logStage != nil {
		s.logStage("frontend_loaded")
	}
}

// Scan starts the read-only cache scan and returns its items.
func (s *Service) Scan() ([]plan.Item, error) {
	if strings.TrimSpace(os.Getenv("HOME")) == "" {
		return nil, fmt.Errorf("home directory is unavailable")
	}
	if s.logStage != nil {
		s.logStage("scan_started")
	}
	items := make([]plan.Item, 0)
	pacmanItems, err := pacman.ScanCache()
	if err != nil {
		return nil, fmt.Errorf("scan package cache: %w", err)
	}
	items = append(items, pacmanItems...)
	browserItems, err := browser.ScanBrowserCaches()
	if err != nil {
		return nil, fmt.Errorf("scan browser caches: %w", err)
	}
	items = append(items, browserItems...)
	developerItems, err := developer.ScanDeveloperCaches()
	if err != nil {
		return nil, fmt.Errorf("scan developer caches: %w", err)
	}
	items = append(items, developerItems...)
	return items, nil
}

// AnalyzeHome returns read-only disk usage for the user's home directory.
func (s *Service) AnalyzeHome() (disk.Report, error) {
	home, err := os.UserHomeDir()
	if err != nil || strings.TrimSpace(home) == "" {
		if err == nil {
			err = fmt.Errorf("home directory is unavailable")
		}
		return disk.Report{}, fmt.Errorf("find home directory: %w", err)
	}
	if s.logStage != nil {
		s.logStage("scan_started")
	}
	report, err := disk.Analyze(home)
	if err != nil {
		return disk.Report{}, fmt.Errorf("analyze home disk usage: %w", err)
	}
	return report, nil
}
