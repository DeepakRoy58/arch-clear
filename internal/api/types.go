package api

import "arch-clear/internal/plan"

// ScanIntent is the intent the frontend sends to start a scan.
type ScanIntent struct {
	Category string `json:"category"`
	Force    bool   `json:"force"`
}

// PlanPreview is the preview of a plan shown before confirmation.
type PlanPreview struct {
	ID        string
	Items     []plan.Item
	TotalSize int64
	Confirmed bool
}

// RunResult is the result of running a confirmed plan.
type RunResult struct {
	FreedSize    int64
	SkippedItems int
	FailedItems  int
	LogRef       string
}

// HealthReport is the startup health check report.
type HealthReport struct {
	PKExec        bool
	PolkitAgent   bool
	PacmanLock    bool
	GraphicsLibs  bool
	SuggestedFix  string
}

// PackageRemovalPreview is the preview of packages to be removed.
type PackageRemovalPreview struct {
	FreedSize   int64
	Packages    []string
	Warnings    []string
	RiskDetails string
}

// ScanStream is a stream of scan results.
type ScanStream struct {
	Items  []plan.Item
	Status string // "streaming", "paused", "cancelled", "completed"
	Error  string
}

// PackageInfo is information about a package/app.
type PackageInfo struct {
	Name        string
	Version     string
	Size        int64
	Source      string // "pacman", "aur", "flatpak", "appimage"
	InstallDate string
}

// StatusSample is a snapshot of system status.
type StatusSample struct {
	Health  string
	CPU     string
	Memory  string
	Disk    string
	Network string
}

// Setting is a user-configurable setting.
type Setting struct {
	Name  string
	Value string
	Type  string // "boolean", "integer", "select"
	Label string
}

// HistoryEntry is an entry in the operation history.
type HistoryEntry struct {
	Time      string
	Action    string
	Path      string
	Bytes     int64
	Result    string
}