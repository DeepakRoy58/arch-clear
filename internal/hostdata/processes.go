package hostdata

import (
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// AppGroup is one installed application with every process it owns merged.
type AppGroup struct {
	Key         string
	Name        string
	Icon        string
	Kind        string // app, process or kernel
	MainPID     int
	PIDs        []int
	Count       int
	MemoryBytes uint64
	CPUPercent  float64
	Command     string
	Executable  string
}

type processDetail struct {
	Process
	PPID    int
	Exe     string
	Cmdline string
	ticks   uint64
}

type appEntry struct {
	Key   string
	Name  string
	Icon  string
	Names []string
}

var appIndexCache struct {
	mu      sync.Mutex
	entries []appEntry
	at      time.Time
}

const appIndexTTL = 5 * time.Minute

func loadAppEntries() []appEntry {
	appIndexCache.mu.Lock()
	defer appIndexCache.mu.Unlock()
	if len(appIndexCache.entries) > 0 && time.Since(appIndexCache.at) < appIndexTTL {
		return appIndexCache.entries
	}
	applications, err := Applications()
	if err != nil {
		return appIndexCache.entries
	}
	entries := make([]appEntry, 0, len(applications))
	for _, app := range applications {
		names := []string{}
		if executable := firstExecToken(app.Exec); executable != "" {
			names = append(names, strings.ToLower(filepath.Base(executable)))
		}
		if app.StartupWMClass != "" {
			names = append(names, strings.ToLower(app.StartupWMClass))
		}
		entries = append(entries, appEntry{Key: app.ID, Name: app.Name, Icon: app.Icon, Names: names})
	}
	appIndexCache.entries = entries
	appIndexCache.at = time.Now()
	return entries
}

func firstExecToken(execLine string) string {
	fields := strings.Fields(execLine)
	for _, field := range fields {
		if strings.HasPrefix(field, "%") || field == "env" {
			continue
		}
		return strings.Trim(field, `"'`)
	}
	return ""
}

func readProcessDetailsAt(procRoot string) (map[int]processDetail, error) {
	entries, err := os.ReadDir(procRoot)
	if err != nil {
		return nil, err
	}
	details := make(map[int]processDetail)
	for _, entry := range entries {
		pid, err := strconv.Atoi(entry.Name())
		if err != nil || !entry.IsDir() {
			continue
		}
		dir := filepath.Join(procRoot, entry.Name())
		line, err := os.ReadFile(filepath.Join(dir, "stat"))
		if err != nil {
			continue
		}
		process, ticks, ppid, err := parseProcessDetail(string(line))
		if err != nil {
			continue
		}
		process.PID = pid
		process.MemoryBytes *= uint64(os.Getpagesize())
		exe, _ := os.Readlink(filepath.Join(dir, "exe"))
		cmdline, _ := os.ReadFile(filepath.Join(dir, "cmdline"))
		details[pid] = processDetail{
			Process: process,
			PPID:    ppid,
			Exe:     exe,
			Cmdline: strings.TrimSpace(strings.ReplaceAll(string(cmdline), "\x00", " ")),
			ticks:   ticks,
		}
	}
	return details, nil
}

func parseProcessDetail(line string) (Process, uint64, int, error) {
	process, ticks, err := parseProcessStat(line)
	if err != nil {
		return Process{}, 0, 0, err
	}
	openParen := strings.IndexByte(line, '(')
	closeParen := strings.LastIndexByte(line, ')')
	fields := strings.Fields(line[closeParen+1:])
	if openParen < 0 || len(fields) < 2 {
		return Process{}, 0, 0, err
	}
	ppid, err := strconv.Atoi(fields[1])
	if err != nil {
		return Process{}, 0, 0, err
	}
	return process, ticks, ppid, nil
}

// groupProcesses merges processes into one row per application.
func groupProcesses(details map[int]processDetail, entries []appEntry) []AppGroup {
	byName := make(map[string]appEntry)
	for _, entry := range entries {
		for _, name := range entry.Names {
			if _, exists := byName[name]; !exists {
				byName[name] = entry
			}
		}
	}

	groups := make(map[string]*AppGroup)
	for pid, detail := range details {
		entry, matched := resolveApp(details, pid, byName)
		var key string
		group := &AppGroup{}
		switch {
		case matched:
			key = "app:" + entry.Key
			group.Name = entry.Name
			group.Icon = entry.Icon
			group.Kind = "app"
		case detail.Exe == "":
			key = "kernel"
			group.Name = "kernel"
			group.Kind = "kernel"
		default:
			base := filepath.Base(detail.Exe)
			key = "process:" + base
			group.Name = base
			group.Kind = "process"
		}
		existing, ok := groups[key]
		if !ok {
			group.Key = key
			group.MainPID = pid
			groups[key] = group
			existing = group
		}
		existing.PIDs = append(existing.PIDs, pid)
		existing.Count++
		existing.MemoryBytes += detail.MemoryBytes
		existing.CPUPercent += detail.CPUPercent
		if pid < existing.MainPID {
			existing.MainPID = pid
			existing.Command = detail.Cmdline
			existing.Executable = detail.Exe
		}
		if existing.Command == "" {
			existing.Command = detail.Cmdline
			existing.Executable = detail.Exe
		}
	}

	result := make([]AppGroup, 0, len(groups))
	for _, group := range groups {
		sort.Ints(group.PIDs)
		result = append(result, *group)
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].MemoryBytes == result[j].MemoryBytes {
			return result[i].Name < result[j].Name
		}
		return result[i].MemoryBytes > result[j].MemoryBytes
	})
	if len(result) > 15 {
		result = result[:15]
	}
	return result
}

func resolveApp(details map[int]processDetail, pid int, byName map[string]appEntry) (appEntry, bool) {
	current := pid
	for depth := 0; depth < 16 && current > 0; depth++ {
		detail, ok := details[current]
		if !ok {
			return appEntry{}, false
		}
		candidates := []string{}
		if detail.Exe != "" {
			candidates = append(candidates, strings.ToLower(filepath.Base(detail.Exe)))
		}
		if detail.Cmdline != "" {
			first := strings.Fields(detail.Cmdline)[0]
			candidates = append(candidates, strings.ToLower(filepath.Base(first)))
		}
		for _, candidate := range candidates {
			if entry, found := byName[candidate]; found {
				return entry, true
			}
		}
		current = detail.PPID
	}
	return appEntry{}, false
}
