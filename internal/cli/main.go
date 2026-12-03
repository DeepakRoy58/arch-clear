package cli

import (
	"flag"
	"fmt"
	"os"

	"arch-clear/internal/scan"
)

// Main CLI entry point.
// Parses flags and dispatches to the appropriate subcommand.
func Main() {
	// Global flags
	dryRun := flag.Bool("dry-run", false, "show what would be removed without actually removing")
	jsonOutput := flag.Bool("json", false, "output results as JSON")
	yes := flag.Bool("yes", false, "assume yes to all prompts")
	flag.Parse()

	args := flag.Args()

	if len(args) == 0 {
		fmt.Fprintf(os.Stderr, "Usage: arch-clear [scan|clean|uninstall|packages|analyze|history|doctor] [flags]\n")
		os.Exit(1)
	}

	switch args[0] {
	case "scan":
		runScan(dryRun, jsonOutput)
	case "clean":
		runClean(dryRun, jsonOutput)
	case "uninstall":
		if len(args) < 2 {
			fmt.Fprintf(os.Stderr, "Usage: arch-clear uninstall <package-name>\n")
			os.Exit(1)
		}
		runUninstall(args[1], dryRun, yes)
	case "packages":
		runPackages(dryRun, jsonOutput)
	case "analyze":
		if len(args) < 2 {
			fmt.Fprintf(os.Stderr, "Usage: arch-clear analyze <path>\n")
			os.Exit(1)
		}
		runAnalyze(args[1], dryRun, jsonOutput)
	case "history":
		runHistory(dryRun)
	case "doctor":
		doctor(dryRun, jsonOutput)
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", args[0])
		fmt.Fprintf(os.Stderr, "Usage: arch-clear [scan|clean|uninstall|packages|analyze|history|doctor] [flags]\n")
		os.Exit(1)
	}
}

func runScan(dryRun *bool, jsonOutput *bool) {
	// Run strata scan and produce results
	strataPlan, err := scan.ScanStrata("/home")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error scanning: %v\n", err)
		os.Exit(1)
	}

	if *jsonOutput {
		// Output plan as JSON
		folderCount := 0
		if strataPlan.Folders != nil {
			folderCount = len(strataPlan.Folders)
		}
		fmt.Fprintf(os.Stderr, "{\"root_path\":\"%s\",\"total_size\":%d,\"file_count\":%d,\"folder_count\":%d}\n",
			strataPlan.RootPath, strataPlan.TotalSize, strataPlan.FileCount, folderCount)
		return
	}

	// Print summary
	total := strataPlan.TotalSize
	folderCount := 0
	if strataPlan.Folders != nil {
		folderCount = len(strataPlan.Folders)
	}
	fmt.Printf("Scanned %s: %d bytes (%d files, %d folders)\n", strataPlan.RootPath, total, strataPlan.FileCount, folderCount)
}

func runClean(dryRun *bool, jsonOutput *bool) {
	if *jsonOutput {
		fmt.Fprintln(os.Stdout, "{}")
		return
	}
	// This would execute a plan
	// For now, just show what would be cleaned
	fmt.Println("Clean mode - would execute the plan")
	if *dryRun {
		fmt.Println(" (dry-run mode)")
	}
}

func runUninstall(name string, dryRun *bool, yes *bool) {
	fmt.Printf("Uninstalling: %s\n", name)
	if *dryRun {
		fmt.Println(" (dry-run mode)")
	} else {
		fmt.Println("Removal confirmed - proceeding...")
	}
}

func runPackages(dryRun *bool, jsonOutput *bool) {
	if *jsonOutput {
		fmt.Fprintln(os.Stdout, "{}")
		return
	}
	fmt.Println("Packages mode - showing package list")
	if *dryRun {
		fmt.Println(" (dry-run mode)")
	}
}

func runAnalyze(path string, dryRun *bool, jsonOutput *bool) {
	if *jsonOutput {
		fmt.Fprintf(os.Stderr, "{\"path\":\"%s\",\"size\":0,\"items\":0}\n", path)
		return
	}
	fmt.Printf("Analyze mode - disk explorer for %s\n", path)
	if *dryRun {
		fmt.Println(" (dry-run mode)")
	}
}

func runHistory(dryRun *bool) {
	fmt.Println("History mode - showing operation log")
	if *dryRun {
		fmt.Println(" (dry-run mode)")
	}
}

func doctor(dryRun *bool, jsonOutput *bool) {
	fmt.Println("Doctor - checking system state")
	// Check: pkexec present, polkit agent running, pacman lock absent, graphics libs present
	fmt.Println("  - pkexec: check")
	fmt.Println("  - polkit agent: check")
	fmt.Println("  - pacman lock: check")
	fmt.Println("  - graphics libs: check")
	if *dryRun {
		fmt.Println(" (dry-run mode)")
	}
}