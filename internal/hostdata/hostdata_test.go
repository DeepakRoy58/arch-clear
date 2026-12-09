package hostdata

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestParsePackageInfo(t *testing.T) {
	output := `Name            : example
Version         : 2.4-1
Description     : Example installed package
Groups          : desktop
Installed Size  : 1.50 MiB
Depends On      : glibc openssl
Install Reason  : Explicitly installed

Name            : runtime
Version         : 1.2-3
Description     : Shared runtime
Groups          : None
Installed Size  : 64.00 KiB
Depends On      : None
Install Reason  : Installed as a dependency
`
	packages := parsePackageInfo(output)
	if len(packages) != 2 {
		t.Fatalf("parsed %d packages, want 2", len(packages))
	}
	if packages[0].Name != "example" || packages[0].Size != 1572864 || packages[0].Group != "desktop" {
		t.Fatalf("first package = %+v", packages[0])
	}
	if strings.Join(packages[0].Dependencies, ",") != "glibc,openssl" {
		t.Fatalf("dependencies = %v", packages[0].Dependencies)
	}
	if packages[1].Name != "runtime" || packages[1].Size != 65536 || len(packages[1].Dependencies) != 0 {
		t.Fatalf("second package = %+v", packages[1])
	}
}

func TestParseUpdates(t *testing.T) {
	updates := parseUpdates("bash 5.2.37-1 -> 5.2.37-2\n")
	if updates["bash"] != "5.2.37-2" || len(updates) != 1 {
		t.Fatalf("updates = %v", updates)
	}
}

func TestApplicationFromDesktopEntry(t *testing.T) {
	file, err := os.CreateTemp(t.TempDir(), "sample.desktop")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = file.Close() }()

	_, err = file.WriteString("[Desktop Entry]\nName=Sample Editor\nExec=sample-editor %F\nIcon=sample-editor\nCategories=Development;TextEditor;\n")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.Seek(0, 0); err != nil {
		t.Fatal(err)
	}
	values, err := parseDesktopEntry(file)
	if err != nil {
		t.Fatal(err)
	}
	root := desktopRoot{path: t.TempDir(), source: "user", startup: true}
	app, ok := applicationFromEntry(file.Name(), root, values)
	if !ok {
		t.Fatal("applicationFromEntry did not return a visible desktop application")
	}
	if app.Name != "Sample Editor" || app.Exec != "sample-editor %F" || !app.Startup {
		t.Fatalf("application = %+v", app)
	}
	if app.Source != "user" || strings.Join(app.Categories, ",") != "Development,TextEditor" {
		t.Fatalf("application metadata = %+v", app)
	}
}

func TestParseProcessStat(t *testing.T) {
	line := "321 (worker process) S 1 2 3 4 5 6 7 8 9 10 11 12 13 14 15 16 17 18 19 20 21 22 23 24 25\n"
	process, ticks, err := parseProcessStat(line)
	if err != nil {
		t.Fatal(err)
	}
	if process.Name != "worker process" || process.MemoryBytes != 21 || ticks != 23 {
		t.Fatalf("process = %+v, ticks = %d", process, ticks)
	}
}

func TestSnapshotReadsLiveHostData(t *testing.T) {
	snapshot, err := Snapshot()
	if err != nil {
		t.Fatalf("Snapshot() error = %v", err)
	}
	if snapshot.CPUCores <= 0 || snapshot.MemoryTotalBytes == 0 || snapshot.DiskTotalBytes == 0 {
		t.Fatalf("snapshot lacks measured host totals: %+v", snapshot)
	}
	if snapshot.ProcessCount <= 0 || snapshot.CollectedAt == "" {
		t.Fatalf("snapshot lacks process or timestamp data: %+v", snapshot)
	}
	t.Logf("live host snapshot: %d cores, %d processes, %s collected",
		snapshot.CPUCores, snapshot.ProcessCount, snapshot.CollectedAt)
}

func TestPackagesReadsLocalPacmanDatabase(t *testing.T) {
	if _, err := exec.LookPath("pacman"); err != nil {
		t.Skip("pacman is not installed")
	}
	packages, err := Packages()
	if err != nil {
		t.Fatalf("Packages() error = %v", err)
	}
	if len(packages) == 0 {
		t.Fatal("Packages() returned no locally installed packages")
	}
	t.Logf("live pacman inventory: %d installed packages, %d updates, %d orphans",
		len(packages), countPackages(packages, func(pkg Package) bool { return pkg.UpdateAvailable }),
		countPackages(packages, func(pkg Package) bool { return pkg.Orphan }))
}

func TestApplicationsReadsDesktopEntries(t *testing.T) {
	if _, err := exec.LookPath("pacman"); err != nil {
		t.Skip("pacman is not installed")
	}
	applications, err := Applications()
	if err != nil {
		t.Fatalf("Applications() error = %v", err)
	}
	for _, app := range applications {
		if app.Name == "" || app.DesktopFile == "" {
			t.Fatalf("application lacks its desktop-entry identity: %+v", app)
		}
	}
	t.Logf("live desktop inventory: %d applications", len(applications))
}

func countPackages(packages []Package, match func(Package) bool) int {
	count := 0
	for _, pkg := range packages {
		if match(pkg) {
			count++
		}
	}
	return count
}

func writeFakeProc(t *testing.T, root string, pid, ppid int, comm, exe, cmdline string, rssPages int) {
	t.Helper()
	dir := filepath.Join(root, strconv.Itoa(pid))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	fields := make([]string, 22)
	for index := range fields {
		fields[index] = "0"
	}
	fields[0] = "S"
	fields[1] = strconv.Itoa(ppid)
	fields[11] = "1"
	fields[12] = "1"
	fields[21] = strconv.Itoa(rssPages)
	stat := strconv.Itoa(pid) + " (" + comm + ") " + strings.Join(fields, " ")
	if err := os.WriteFile(filepath.Join(dir, "stat"), []byte(stat), 0o644); err != nil {
		t.Fatal(err)
	}
	if exe != "" {
		if err := os.Symlink(exe, filepath.Join(dir, "exe")); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "cmdline"), []byte(strings.ReplaceAll(cmdline, " ", "\x00")+"\x00"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestGroupProcessesJoinsBrowserChildrenAndSumsMemory(t *testing.T) {
	procRoot := t.TempDir()
	exe := "/usr/lib/chromium/chromium"
	writeFakeProc(t, procRoot, 100, 1, "chromium", exe, "chromium --browser", 100)
	writeFakeProc(t, procRoot, 200, 100, "chromium", exe, "chromium --type=renderer", 50)
	writeFakeProc(t, procRoot, 300, 200, "chromium", exe, "chromium --type=gpu", 25)
	writeFakeProc(t, procRoot, 400, 1, "bash", "/usr/bin/bash", "bash", 5)

	details, err := readProcessDetailsAt(procRoot)
	if err != nil {
		t.Fatal(err)
	}
	entries := []appEntry{{Key: "/apps/chromium.desktop", Name: "Chromium", Icon: "data:image/png;base64,AA==", Names: []string{"chromium"}}}
	groups := groupProcesses(details, entries)

	var browser *AppGroup
	for index := range groups {
		if groups[index].Name == "Chromium" {
			browser = &groups[index]
		}
	}
	if browser == nil {
		t.Fatalf("no chromium group in %+v", groups)
	}
	pageSize := uint64(os.Getpagesize())
	if browser.Count != 3 || browser.MemoryBytes != 175*pageSize {
		t.Fatalf("chromium group = %+v, want 3 processes and summed memory", browser)
	}
	if browser.MainPID != 100 || browser.Icon == "" {
		t.Fatalf("chromium main pid or icon = %+v", browser)
	}
	for _, group := range groups {
		if group.Name == "bash" && group.Kind != "process" {
			t.Fatalf("bash kind = %q, want process", group.Kind)
		}
		if strings.HasPrefix(group.Name, "chrom") && group.Name != "Chromium" {
			t.Fatalf("truncated comm leaked as a name: %q", group.Name)
		}
	}
}
