package api

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"sync/atomic"

	"arch-clear/internal/hostdata"
	"arch-clear/internal/buildinfo"
	"arch-clear/internal/oplog"
	"arch-clear/internal/plan"
	"arch-clear/internal/run"
	"arch-clear/internal/scan/browser"
	"arch-clear/internal/scan/developer"
	"arch-clear/internal/scan/disk"
	"arch-clear/internal/scan/pacman"
	"arch-clear/internal/settings"
)

// Service exposes read-only scan data and startup signals to the Wails frontend.
type Service struct {
	logStage     func(string)
	scanItems    func() ([]plan.Item, error)
	executor     func() run.Executor
	emitProgress func(run.Progress)
	folderPicker func() (string, error)
	analyzeStop  atomic.Bool
	analyzeMu    sync.Mutex
	analyzePart  FolderReport
}

// SetFolderPicker connects the native folder dialog owned by the runtime.
func (s *Service) SetFolderPicker(picker func() (string, error)) {
	s.folderPicker = picker
}

// CleanupPreview is a fresh, validated selection awaiting explicit confirmation.
type CleanupPreview struct {
	Items     []plan.Item
	PlanHash  string
	TotalSize int64
}

// CleanupResult reports completion and path-free progress for the reviewed plan.
type CleanupResult struct {
	PlanHash string
	Finished bool
	Steps    []run.Progress
}

// CleanupProgressEvent is the Wails event emitted for each cleanup step.
const CleanupProgressEvent = "cleanup-progress"

// NewService creates the API service.
func NewService(logStage func(string)) *Service {
	return &Service{
		logStage: logStage,
		executor: func() run.Executor {
			if run.IsDemoMode() {
				return run.NewDemoPlanExecutor()
			}
			trashReview := true
			if current, err := settings.Load(); err == nil {
				trashReview = current.ReviewItems == "trash"
			}
			return run.NewConfiguredPlanExecutor(trashReview)
		},
	}
}

// SetProgressEmitter connects cleanup progress to the application runtime.
func (s *Service) SetProgressEmitter(emit func(run.Progress)) {
	s.emitProgress = emit
}

// DemoMode reports whether destructive operations are disabled for this process.
func (s *Service) DemoMode() bool {
	return run.IsDemoMode()
}

// BuildInfo returns the link-time build identity shown in settings.
func (s *Service) BuildInfo() string {
	return buildinfo.String()
}

// History returns the recorded operations, newest first.
func (s *Service) History() ([]oplog.Entry, error) {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return nil, fmt.Errorf("home directory is unavailable")
	}
	return oplog.Read(home)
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
	if s.scanItems != nil {
		return s.scanItems()
	}
	items := make([]plan.Item, 0)
	current, settingsErr := settings.Load()
	if settingsErr != nil {
		current = settings.Defaults()
	}
	pacmanItems, err := pacman.ScanCacheKeep(current.PackageCacheKeep)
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
	sessionItems, err := developer.ScanAISessions(current.AISessionDays)
	if err != nil {
		return nil, fmt.Errorf("scan ai sessions: %w", err)
	}
	items = append(items, sessionItems...)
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

// Applications returns installed applications from visible desktop entries.
func (s *Service) Applications() ([]hostdata.Application, error) {
	return hostdata.Applications()
}

// Packages returns the installed pacman package inventory and local update data.
func (s *Service) Packages() ([]hostdata.Package, error) {
	return hostdata.Packages()
}

// SystemStatus returns measured Linux resource and process data.
func (s *Service) SystemStatus() (hostdata.SystemStatus, error) {
	return hostdata.Snapshot()
}

// PreviewCleanup re-scans and hashes the exact selected items before confirmation.
func (s *Service) PreviewCleanup(paths []string) (CleanupPreview, error) {
	p, err := s.selectedPlan(paths)
	if err != nil {
		return CleanupPreview{}, err
	}
	hash, err := p.Hash()
	if err != nil {
		return CleanupPreview{}, fmt.Errorf("hash cleanup preview: %w", err)
	}
	return CleanupPreview{Items: p.Items, PlanHash: hash, TotalSize: p.TotalSize}, nil
}

// ExecuteCleanup revalidates the preview hash before handing its plan to the executor.
func (s *Service) ExecuteCleanup(paths []string, expectedHash string) (CleanupResult, error) {
	p, err := s.selectedPlan(paths)
	if err != nil {
		return CleanupResult{}, err
	}
	hash, err := p.Hash()
	if err != nil {
		return CleanupResult{}, fmt.Errorf("hash cleanup plan: %w", err)
	}
	if hash != expectedHash {
		return CleanupResult{}, errors.New("cleanup plan changed; review it again")
	}
	result := CleanupResult{PlanHash: hash, Steps: make([]run.Progress, 0, len(p.Items))}
	err = s.executor().ExecutePlanWithProgress(p, func(step run.Progress) {
		result.Steps = append(result.Steps, step)
		if s.emitProgress != nil {
			s.emitProgress(step)
		}
	})
	if err != nil {
		return result, fmt.Errorf("execute cleanup plan: %w", err)
	}
	recordSteps(result.Steps, p.Items)
	result.Finished = true
	return result, nil
}

// recordSteps appends one operations log line per finished step.
func recordSteps(steps []run.Progress, items []plan.Item) {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return
	}
	for index, step := range steps {
		entry := oplog.Entry{Action: "clean", Detail: fmt.Sprintf("step %d", step.Index), Result: step.Status}
		if index < len(items) {
			entry.Detail = items[index].Path
			entry.Bytes = items[index].Size
		}
		_ = oplog.Append(home, entry)
	}
}

func (s *Service) selectedPlan(paths []string) (*plan.Plan, error) {
	if len(paths) == 0 {
		return nil, errors.New("select at least one cleanup item")
	}
	selected := make(map[string]struct{}, len(paths))
	for _, path := range paths {
		if _, exists := selected[path]; exists {
			return nil, errors.New("cleanup selection contains duplicate items")
		}
		selected[path] = struct{}{}
	}
	items, err := s.Scan()
	if err != nil {
		return nil, fmt.Errorf("refresh cleanup selection: %w", err)
	}
	planned := make([]plan.Item, 0, len(paths))
	for _, item := range items {
		if _, exists := selected[item.Path]; exists {
			planned = append(planned, item)
			delete(selected, item.Path)
		}
	}
	if len(selected) != 0 {
		return nil, errors.New("one or more selected cleanup items are no longer available")
	}
	p := plan.PlanFromItems(planned)
	if err := p.Validate(); err != nil {
		return nil, fmt.Errorf("validate cleanup selection: %w", err)
	}
	return p, nil
}
