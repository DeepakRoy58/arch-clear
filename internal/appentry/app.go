package appentry

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sync"

	"arch-clear/frontend"
	"arch-clear/internal/api"
	"arch-clear/internal/buildinfo"
	"arch-clear/internal/guard"
	"arch-clear/internal/run"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"
	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// Main logs process startup and dispatches the supported command-line forms.
func Main(args []string) int {
	if err := applySandbox(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if err := logStage("start"); err != nil {
		fmt.Fprintf(os.Stderr, "write startup log: %v\n", err)
		return 1
	}
	return Run(args)
}

func applySandbox() error {
	override := os.Getenv("ARCH_CLEAR_HOME")
	if override == "" {
		return nil
	}
	root, err := guard.SandboxHome(override)
	if err != nil {
		return fmt.Errorf("refuse ARCH_CLEAR_HOME: %w", err)
	}
	return os.Setenv("HOME", root)
}

// Run dispatches supported command-line forms.
func Run(args []string) int {
	if len(args) == 1 && args[0] == "--version" {
		fmt.Println(buildinfo.String())
		return 0
	}
	if len(args) == 1 && args[0] == "helper" {
		if os.Getenv("ARCH_CLEAR_DEMO") == "1" {
			fmt.Fprintln(os.Stderr, "helper is disabled in demo mode")
			return 1
		}
		input, err := io.ReadAll(os.Stdin)
		if err != nil {
			fmt.Fprintf(os.Stderr, "read helper plan: %v\n", err)
			return 1
		}
		if err := run.RemoveAsHelper(input); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		return 0
	}
	if len(args) != 0 {
		fmt.Fprintln(os.Stderr, "usage: arch-clear [--version|helper]")
		return 2
	}
	if err := startWindow(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}

func startWindow() error {
	assets, err := fs.Sub(frontend.FS, "dist")
	if err != nil {
		return fmt.Errorf("open embedded frontend assets: %w", err)
	}
	service := api.NewService(func(stage string) {
		if err := logStage(stage); err != nil {
			fmt.Fprintf(os.Stderr, "write startup log: %v\n", err)
		}
	})
	var runtimeContext context.Context
	var contextMu sync.RWMutex
	service.SetProgressEmitter(func(progress run.Progress) {
		contextMu.RLock()
		ctx := runtimeContext
		contextMu.RUnlock()
		if ctx == nil {
			fmt.Fprintln(os.Stderr, "emit cleanup progress: Wails runtime is not ready")
			return
		}
		wailsruntime.EventsEmit(ctx, api.CleanupProgressEvent, progress)
	})
	service.SetFolderPicker(func() (string, error) {
		contextMu.RLock()
		ctx := runtimeContext
		contextMu.RUnlock()
		if ctx == nil {
			return "", fmt.Errorf("folder picker: Wails runtime is not ready")
		}
		return wailsruntime.OpenDirectoryDialog(ctx, wailsruntime.OpenDialogOptions{Title: "choose a project folder"})
	})
	return wails.Run(&options.App{
		Title:     "arch-clear",
		Width:     1180,
		Height:    760,
		MinWidth:  920,
		MinHeight: 600,
		Frameless: true,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: options.NewRGB(16, 29, 33),
		Linux: &linux.Options{
			ProgramName:         "arch-clear",
			WindowIsTranslucent: false,
			WebviewGpuPolicy:    linux.WebviewGpuPolicyAlways,
		},
		OnStartup: func(ctx context.Context) {
			contextMu.Lock()
			runtimeContext = ctx
			contextMu.Unlock()
			if err := logStage("window_created"); err != nil {
				fmt.Fprintf(os.Stderr, "write startup log: %v\n", err)
			}
		},
		Bind: []interface{}{service},
	})
}

func logStage(stage string) error {
	switch stage {
	case "start", "window_created", "frontend_loaded", "scan_started":
	default:
		return fmt.Errorf("unknown startup stage %q", stage)
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("find home directory: %w", err)
	}
	logDir := filepath.Join(home, ".local", "state", "arch-clear")
	if err := os.MkdirAll(logDir, 0700); err != nil {
		return fmt.Errorf("create startup log directory: %w", err)
	}
	flags := os.O_CREATE | os.O_WRONLY | os.O_APPEND
	if stage == "start" {
		flags = os.O_CREATE | os.O_WRONLY | os.O_TRUNC
	}
	logFile, err := os.OpenFile(filepath.Join(logDir, "arch-clear.log"), flags, 0600)
	if err != nil {
		return fmt.Errorf("open startup log: %w", err)
	}
	if _, err := fmt.Fprintln(logFile, stage); err != nil {
		closeErr := logFile.Close()
		if closeErr != nil {
			return fmt.Errorf("write startup stage: %w", errors.Join(err, fmt.Errorf("close startup log: %w", closeErr)))
		}
		return fmt.Errorf("write startup stage: %w", err)
	}
	if err := logFile.Close(); err != nil {
		return fmt.Errorf("close startup log: %w", err)
	}
	return nil
}
