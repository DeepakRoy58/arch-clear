package api

import (
	"testing"
)

func TestScanWithoutHomeDoesNotLogScanStarted(t *testing.T) {
	t.Setenv("HOME", " ")
	var stages []string
	service := NewService(func(stage string) {
		stages = append(stages, stage)
	})

	if _, err := service.Scan(); err == nil {
		t.Fatal("Scan accepted a missing home directory")
	}
	if len(stages) != 0 {
		t.Fatalf("scan stages = %v, want none", stages)
	}
}

func TestDemoModeReadsCurrentEnvironment(t *testing.T) {
	service := NewService(nil)
	t.Setenv("ARCH_CLEAR_DEMO", "1")
	if !service.DemoMode() {
		t.Fatal("DemoMode should be true when ARCH_CLEAR_DEMO=1")
	}
	t.Setenv("ARCH_CLEAR_DEMO", "0")
	if service.DemoMode() {
		t.Fatal("DemoMode should be false when ARCH_CLEAR_DEMO=0")
	}
}
