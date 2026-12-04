package run

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

type Runner interface {
	Command(args ...string) (string, error)
	LookPath(cmd string) (string, error)
}

type cmdRunner struct{}

func (r *cmdRunner) Command(args ...string) (string, error) {
	if len(args) == 0 {
		return "", errors.New("empty command")
	}
	output, err := exec.Command(args[0], args[1:]...).CombinedOutput()
	return string(output), err
}

func (r *cmdRunner) LookPath(cmd string) (string, error) {
	return exec.LookPath(cmd)
}

type cmdOut struct {
	output string
}

func (c *cmdOut) Write(p []byte) (int, error) {
	c.output = string(p)
	return len(p), nil
}

type Plan struct {
	Items []struct {
		Path string
		Size int64
		Tier int
	}
}

type PlanExecutor struct {
	runner      Runner
	trashEnabled bool
}

func NewPlanExecutor(opts ...Option) *PlanExecutor {
	pe := &PlanExecutor{}
	for _, opt := range opts {
		opt(pe)
	}
	if pe.runner == nil {
		pe.runner = &cmdRunner{}
	}
	return pe
}

type Option func(*PlanExecutor)

func WithTrash() Option {
	return func(pe *PlanExecutor) {
		pe.trashEnabled = true
	}
}

var (
	TierSafe = 0
	TierReview = 1
	TierRisk = 2
)

func (pe *PlanExecutor) ExecutePlan(p *Plan) error {
	if p == nil || len(p.Items) == 0 {
		return errors.New("empty plan")
	}

	var freed int64

	for _, item := range p.Items {
		var bytes int64
		var err error
		tier := item.Tier

		switch tier {
		case TierSafe:
			bytes, err = deleteDirect(item.Path)
		case TierReview:
			if pe.trashEnabled {
				bytes, err = deleteToTrash(item.Path)
			} else {
				bytes, err = deleteDirect(item.Path)
			}
		case TierRisk:
			return fmt.Errorf("risk tier item should not be in auto-execution plan: %s", item.Path)
		}

		if err != nil {
			logOperation(item.Path, tierName(tier), 0, "failed: "+err.Error())
			continue
		}
		freed += bytes
		logOperation(item.Path, tierName(tier), bytes, "success")
	}

	logOperation("plan_total", "summary", freed, "completed")

	return nil
}

func tierName(tier int) string {
	switch tier {
	case TierSafe:
		return "safe"
	case TierReview:
		return "review"
	case TierRisk:
		return "risk"
	default:
		return "unknown"
	}
}

func deleteDirect(path string) (int64, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return 0, err
	}
	var removed int64
	if info.IsDir() {
		removed, err = removeDirWithCount(path)
	} else {
		removed = info.Size()
		err = os.Remove(path)
	}
	return removed, err
}

func removeDirWithCount(path string) (int64, error) {
	var total int64
	err := filepath.Walk(path, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}
		if !info.IsDir() {
			total += info.Size()
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	err = os.RemoveAll(path)
	return total, err
}

func deleteToTrash(path string) (int64, error) {
	base := filepath.Base(path)
	home := os.Getenv("HOME")
	if home == "" {
		home = "/tmp"
	}
	trashDir := filepath.Join(home, ".local/share/Trash/files")
	trashInfo := filepath.Join(home, ".local/share/Trash/info")

	os.MkdirAll(trashDir, 0700)
	os.MkdirAll(trashInfo, 0700)

	dest := filepath.Join(trashDir, base)
	err := os.Rename(path, dest)
	if err != nil {
		return 0, fmt.Errorf("cannot move to trash: %w", err)
	}

	infoName := base + ".info"
	infoPath := filepath.Join(trashInfo, infoName)
	infoContent := fmt.Sprintf(`{"Path": "%s", "Truncated": false, "DeleteOnDeletion": false}`, path)
	err = os.WriteFile(infoPath, []byte(infoContent), 0644)
	if err != nil {
		os.Rename(dest, path)
		return 0, err
	}

	info, err := os.Stat(dest)
	var resultBytes int64
	if err == nil {
		resultBytes = info.Size()
	}
	return resultBytes, nil
}

func logOperation(path, tier string, bytes int64, result string) {
	logDir := filepath.Join(os.Getenv("HOME"), ".local", "state", "arch-clear")
	logFile := filepath.Join(logDir, "operations.log")

	os.MkdirAll(logDir, 0700)

	entry := map[string]string{
		"time":      time.Now().Format(time.RFC3339),
		"action":    path,
		"tier":      tier,
		"bytes":     fmt.Sprintf("%d", bytes),
		"result":    result,
	}

	data, err := json.Marshal(entry)
	if err != nil {
		return
	}

	f, err := os.OpenFile(logFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return
	}
	defer f.Close()
	f.Write(data)
	f.WriteString("\n")
}