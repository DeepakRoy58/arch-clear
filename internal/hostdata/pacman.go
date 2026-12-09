package hostdata

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Package is an installed pacman package with read-only update and orphan data.
type Package struct {
	Name            string
	Version         string
	Description     string
	Group           string
	InstallReason   string
	Size            int64
	Dependencies    []string
	RequiredBy      []string
	UpdateAvailable bool
	UpdateVersion   string
	Orphan          bool
	Foreign         bool
}

func Packages() ([]Package, error) {
	info, err := runPacman("-Qi")
	if err != nil {
		return nil, err
	}
	packages := parsePackageInfo(info)

	updates, err := runPacmanQuery("-Qu")
	if err != nil {
		return nil, err
	}
	updateVersions := parseUpdates(updates)

	orphans, err := runPacmanQuery("-Qdtq")
	if err != nil {
		return nil, err
	}
	orphanNames := make(map[string]bool)
	for _, name := range strings.Fields(orphans) {
		orphanNames[name] = true
	}

	foreign, err := runPacmanQuery("-Qm")
	if err != nil {
		return nil, err
	}
	foreignNames := make(map[string]bool)
	for _, name := range strings.Fields(foreign) {
		foreignNames[name] = true
	}

	for index := range packages {
		packages[index].UpdateVersion, packages[index].UpdateAvailable = updateVersions[packages[index].Name]
		packages[index].Orphan = orphanNames[packages[index].Name]
		packages[index].Foreign = foreignNames[packages[index].Name]
	}
	sort.Slice(packages, func(i, j int) bool {
		return packages[i].Name < packages[j].Name
	})
	return packages, nil
}

// normalizeInstallReason maps pacman's sentence to a short lowercase word.
func normalizeInstallReason(value string) string {
	lower := strings.ToLower(value)
	switch {
	case strings.Contains(lower, "explicit"):
		return "explicit"
	case strings.Contains(lower, "depend"):
		return "dependency"
	default:
		return "unknown"
	}
}

func runPacman(args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	command := exec.CommandContext(ctx, "pacman", args...)
	command.Env = append(os.Environ(), "LC_ALL=C")
	output, err := command.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("pacman %s: %w: %s", args[0], err, strings.TrimSpace(string(output)))
	}
	return string(output), nil
}

func runPacmanQuery(args ...string) (string, error) {
	output, err := runPacman(args...)
	if err == nil {
		return output, nil
	}
	var exitError *exec.ExitError
	if errors.As(err, &exitError) && exitError.ExitCode() == 1 {
		message := strings.TrimSpace(strings.TrimPrefix(err.Error(), fmt.Sprintf("pacman %s: exit status 1:", args[0])))
		if message == "" {
			return "", nil
		}
	}
	return "", err
}

func parsePackageInfo(output string) []Package {
	var packages []Package
	var current Package
	hasName := false

	flush := func() {
		if hasName {
			if current.Dependencies == nil {
				current.Dependencies = []string{}
			}
			if current.RequiredBy == nil {
				current.RequiredBy = []string{}
			}
			packages = append(packages, current)
		}
		current = Package{}
		hasName = false
	}

	for _, line := range strings.Split(output, "\n") {
		key, value, found := strings.Cut(line, ":")
		if !found {
			continue
		}
		value = strings.TrimSpace(value)
		switch strings.TrimSpace(key) {
		case "Name":
			if hasName {
				flush()
			}
			current.Name = value
			hasName = value != ""
		case "Version":
			current.Version = value
		case "Description":
			current.Description = value
		case "Groups":
			if value != "" && value != "None" {
				current.Group = strings.Fields(value)[0]
			}
		case "Installed Size":
			current.Size = parsePacmanSize(value)
		case "Depends On":
			if value != "" && value != "None" {
				current.Dependencies = strings.Fields(value)
			}
		case "Install Reason":
			current.InstallReason = normalizeInstallReason(value)
		case "Required By":
			for _, name := range strings.Fields(value) {
				if name != "None" {
					current.RequiredBy = append(current.RequiredBy, name)
				}
			}
		}
	}
	flush()
	return packages
}

func parsePacmanSize(value string) int64 {
	fields := strings.Fields(value)
	if len(fields) == 0 {
		return 0
	}
	number, err := strconv.ParseFloat(fields[0], 64)
	if err != nil || number < 0 {
		return 0
	}
	multipliers := map[string]float64{
		"B": 1, "byte": 1, "bytes": 1,
		"KiB": 1024, "MiB": 1024 * 1024, "GiB": 1024 * 1024 * 1024,
		"TiB": 1024 * 1024 * 1024 * 1024,
	}
	multiplier, ok := multipliers[strings.TrimSpace(strings.TrimSuffix(fields[len(fields)-1], ","))]
	if !ok {
		return 0
	}
	return int64(number * multiplier)
}

func parseUpdates(output string) map[string]string {
	updates := make(map[string]string)
	for _, line := range strings.Split(output, "\n") {
		fields := strings.Fields(line)
		if len(fields) >= 4 && fields[2] == "->" {
			updates[fields[0]] = fields[3]
		}
	}
	return updates
}
