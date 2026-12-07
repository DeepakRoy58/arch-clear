package hostdata

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// SystemStatus is a measured, read-only snapshot of Linux host resources.
type SystemStatus struct {
	CollectedAt           string
	CPUPercent            float64
	CPUCores              int
	MemoryUsedBytes       uint64
	MemoryTotalBytes      uint64
	SwapUsedBytes         uint64
	SwapTotalBytes        uint64
	DiskUsedBytes         uint64
	DiskTotalBytes        uint64
	LoadAverage           [3]float64
	UptimeSeconds         float64
	ProcessCount          int
	NetworkRxKiBPerSecond float64
	NetworkTxKiBPerSecond float64
	Processes             []Process
}

// Process contains current memory use and CPU use over the sampling interval.
type Process struct {
	Name        string
	PID         int
	MemoryBytes uint64
	CPUPercent  float64
}

type cpuCounters struct {
	idle  uint64
	total uint64
}

type processCounters struct {
	process Process
	ticks   uint64
}

func Snapshot() (SystemStatus, error) {
	beforeCPU, err := readCPUCounters()
	if err != nil {
		return SystemStatus{}, err
	}
	beforeNetwork, err := readNetworkCounters()
	if err != nil {
		return SystemStatus{}, err
	}
	beforeProcesses, err := readProcesses()
	if err != nil {
		return SystemStatus{}, err
	}

	const sampleInterval = 150 * time.Millisecond
	time.Sleep(sampleInterval)

	afterCPU, err := readCPUCounters()
	if err != nil {
		return SystemStatus{}, err
	}
	afterNetwork, err := readNetworkCounters()
	if err != nil {
		return SystemStatus{}, err
	}
	afterProcesses, err := readProcesses()
	if err != nil {
		return SystemStatus{}, err
	}

	memory, err := readMemoryInfo()
	if err != nil {
		return SystemStatus{}, err
	}
	load, err := readLoadAverage()
	if err != nil {
		return SystemStatus{}, err
	}
	uptime, err := readUptime()
	if err != nil {
		return SystemStatus{}, err
	}
	diskUsed, diskTotal, err := readHomeDisk()
	if err != nil {
		return SystemStatus{}, err
	}

	totalDelta := difference(afterCPU.total, beforeCPU.total)
	idleDelta := difference(afterCPU.idle, beforeCPU.idle)
	cpuPercent := 0.0
	if totalDelta > 0 {
		cpuPercent = 100 * (1 - float64(idleDelta)/float64(totalDelta))
	}

	elapsedSeconds := sampleInterval.Seconds()
	result := SystemStatus{
		CollectedAt:           time.Now().UTC().Format(time.RFC3339),
		CPUPercent:            clampPercent(cpuPercent),
		CPUCores:              runtime.NumCPU(),
		MemoryUsedBytes:       memory.total - memory.available,
		MemoryTotalBytes:      memory.total,
		SwapUsedBytes:         memory.swapTotal - memory.swapFree,
		SwapTotalBytes:        memory.swapTotal,
		DiskUsedBytes:         diskUsed,
		DiskTotalBytes:        diskTotal,
		LoadAverage:           load,
		UptimeSeconds:         uptime,
		ProcessCount:          len(afterProcesses),
		NetworkRxKiBPerSecond: float64(difference(afterNetwork.rx, beforeNetwork.rx)) / 1024 / elapsedSeconds,
		NetworkTxKiBPerSecond: float64(difference(afterNetwork.tx, beforeNetwork.tx)) / 1024 / elapsedSeconds,
		Processes:             compareProcesses(beforeProcesses, afterProcesses, totalDelta),
	}
	return result, nil
}

func readCPUCounters() (cpuCounters, error) {
	data, err := os.ReadFile("/proc/stat")
	if err != nil {
		return cpuCounters{}, fmt.Errorf("read cpu counters: %w", err)
	}
	for _, line := range strings.Split(string(data), "\n") {
		if !strings.HasPrefix(line, "cpu ") {
			continue
		}
		fields := strings.Fields(line)[1:]
		if len(fields) < 4 {
			return cpuCounters{}, fmt.Errorf("parse cpu counters: unexpected /proc/stat format")
		}
		var counters cpuCounters
		for index, field := range fields {
			if index > 7 {
				break
			}
			value, err := strconv.ParseUint(field, 10, 64)
			if err != nil {
				return cpuCounters{}, fmt.Errorf("parse cpu counter %q: %w", field, err)
			}
			counters.total += value
			if index == 3 || index == 4 {
				counters.idle += value
			}
		}
		return counters, nil
	}
	return cpuCounters{}, fmt.Errorf("parse cpu counters: aggregate cpu row is missing")
}

type networkCounters struct {
	rx uint64
	tx uint64
}

func readNetworkCounters() (networkCounters, error) {
	data, err := os.ReadFile("/proc/net/dev")
	if err != nil {
		return networkCounters{}, fmt.Errorf("read network counters: %w", err)
	}
	var counters networkCounters
	for _, line := range strings.Split(string(data), "\n")[2:] {
		_, values, found := strings.Cut(line, ":")
		if !found {
			continue
		}
		fields := strings.Fields(values)
		if len(fields) < 9 {
			continue
		}
		rx, rxErr := strconv.ParseUint(fields[0], 10, 64)
		tx, txErr := strconv.ParseUint(fields[8], 10, 64)
		if rxErr != nil || txErr != nil {
			return networkCounters{}, fmt.Errorf("parse network counters: unexpected /proc/net/dev format")
		}
		counters.rx += rx
		counters.tx += tx
	}
	return counters, nil
}

func readProcesses() (map[int]processCounters, error) {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return nil, fmt.Errorf("read process table: %w", err)
	}
	processes := make(map[int]processCounters)
	for _, entry := range entries {
		pid, err := strconv.Atoi(entry.Name())
		if err != nil || !entry.IsDir() {
			continue
		}
		line, err := os.ReadFile(filepath.Join("/proc", entry.Name(), "stat"))
		if err != nil {
			continue
		}
		process, ticks, err := parseProcessStat(string(line))
		if err != nil {
			continue
		}
		process.PID = pid
		process.MemoryBytes *= uint64(os.Getpagesize())
		processes[pid] = processCounters{process: process, ticks: ticks}
	}
	return processes, nil
}

func parseProcessStat(line string) (Process, uint64, error) {
	openParen := strings.IndexByte(line, '(')
	closeParen := strings.LastIndexByte(line, ')')
	if openParen < 0 || closeParen <= openParen {
		return Process{}, 0, fmt.Errorf("unexpected process stat format")
	}
	fields := strings.Fields(line[closeParen+1:])
	if len(fields) <= 21 {
		return Process{}, 0, fmt.Errorf("unexpected process stat field count")
	}
	userTicks, err := strconv.ParseUint(fields[11], 10, 64)
	if err != nil {
		return Process{}, 0, fmt.Errorf("parse process user cpu ticks: %w", err)
	}
	systemTicks, err := strconv.ParseUint(fields[12], 10, 64)
	if err != nil {
		return Process{}, 0, fmt.Errorf("parse process system cpu ticks: %w", err)
	}
	rss, err := strconv.ParseInt(fields[21], 10, 64)
	if err != nil || rss < 0 {
		return Process{}, 0, fmt.Errorf("parse process resident memory: invalid value")
	}
	return Process{
		Name:        strings.Trim(line[openParen+1:closeParen], " "),
		MemoryBytes: uint64(rss),
	}, userTicks + systemTicks, nil
}

func readMemoryInfo() (struct {
	total     uint64
	available uint64
	swapTotal uint64
	swapFree  uint64
}, error) {
	data, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return struct {
			total     uint64
			available uint64
			swapTotal uint64
			swapFree  uint64
		}{}, fmt.Errorf("read memory information: %w", err)
	}
	values := make(map[string]uint64)
	for _, line := range strings.Split(string(data), "\n") {
		key, value, found := strings.Cut(line, ":")
		if !found {
			continue
		}
		fields := strings.Fields(value)
		if len(fields) == 0 {
			continue
		}
		amount, err := strconv.ParseUint(fields[0], 10, 64)
		if err != nil {
			return struct {
				total     uint64
				available uint64
				swapTotal uint64
				swapFree  uint64
			}{}, fmt.Errorf("parse memory field %s: %w", key, err)
		}
		values[key] = amount * 1024
	}
	result := struct {
		total     uint64
		available uint64
		swapTotal uint64
		swapFree  uint64
	}{
		total:     values["MemTotal"],
		available: values["MemAvailable"],
		swapTotal: values["SwapTotal"],
		swapFree:  values["SwapFree"],
	}
	if result.total == 0 || result.available > result.total || result.swapFree > result.swapTotal {
		return result, fmt.Errorf("parse memory information: required values are missing or inconsistent")
	}
	return result, nil
}

func readLoadAverage() ([3]float64, error) {
	data, err := os.ReadFile("/proc/loadavg")
	if err != nil {
		return [3]float64{}, fmt.Errorf("read load average: %w", err)
	}
	fields := strings.Fields(string(data))
	if len(fields) < 3 {
		return [3]float64{}, fmt.Errorf("parse load average: unexpected /proc/loadavg format")
	}
	var result [3]float64
	for index := range result {
		result[index], err = strconv.ParseFloat(fields[index], 64)
		if err != nil || math.IsNaN(result[index]) || math.IsInf(result[index], 0) {
			return [3]float64{}, fmt.Errorf("parse load average: invalid value %q", fields[index])
		}
	}
	return result, nil
}

func readUptime() (float64, error) {
	data, err := os.ReadFile("/proc/uptime")
	if err != nil {
		return 0, fmt.Errorf("read system uptime: %w", err)
	}
	fields := strings.Fields(string(data))
	if len(fields) == 0 {
		return 0, fmt.Errorf("parse system uptime: value is missing")
	}
	uptime, err := strconv.ParseFloat(fields[0], 64)
	if err != nil || uptime < 0 || math.IsNaN(uptime) || math.IsInf(uptime, 0) {
		return 0, fmt.Errorf("parse system uptime: invalid value %q", fields[0])
	}
	return uptime, nil
}

func readHomeDisk() (uint64, uint64, error) {
	home, err := os.UserHomeDir()
	if err != nil || strings.TrimSpace(home) == "" {
		if err == nil {
			err = fmt.Errorf("home directory is unavailable")
		}
		return 0, 0, fmt.Errorf("find home directory: %w", err)
	}
	var stats syscall.Statfs_t
	if err := syscall.Statfs(home, &stats); err != nil {
		return 0, 0, fmt.Errorf("read home filesystem usage: %w", err)
	}
	blockSize := uint64(stats.Bsize)
	total := stats.Blocks * blockSize
	available := stats.Bavail * blockSize
	if available > total {
		return 0, 0, fmt.Errorf("read home filesystem usage: available space exceeds total space")
	}
	return total - available, total, nil
}

func compareProcesses(before, after map[int]processCounters, totalDelta uint64) []Process {
	processes := make([]Process, 0, len(after))
	for pid, current := range after {
		process := current.process
		if previous, found := before[pid]; found {
			tickDelta := difference(current.ticks, previous.ticks)
			if totalDelta > 0 {
				process.CPUPercent = 100 * float64(tickDelta) * float64(runtime.NumCPU()) / float64(totalDelta)
			}
		}
		processes = append(processes, process)
	}
	sort.Slice(processes, func(i, j int) bool {
		if processes[i].CPUPercent == processes[j].CPUPercent {
			return processes[i].MemoryBytes > processes[j].MemoryBytes
		}
		return processes[i].CPUPercent > processes[j].CPUPercent
	})
	if len(processes) > 12 {
		processes = processes[:12]
	}
	return processes
}

func difference(current, previous uint64) uint64 {
	if current < previous {
		return 0
	}
	return current - previous
}

func clampPercent(value float64) float64 {
	return math.Max(0, math.Min(100, value))
}
