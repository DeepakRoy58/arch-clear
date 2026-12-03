package cli

import (
	"flag"
	"fmt"
	"os"

	"arch-clear/internal/plan"
	"arch-clear/internal/scan"
)

// Main CLI entry point.
// Parses flags and dispatches to the appropriate subcommand.
func Main() {
	// Global flags
	dryRun := flag.Bool("dry-run", false, "show what would be removed without actually removing")
	flag.Parse()

	args := flag.Args()

	if len(args) == 0 {
		fmt.Fprintf(os.Stderr, "Usage: arch-clear [scan|clean|uninstall|packages|strata|pulse|doctor] [flags]\n")
		os.Exit(1)
	}

	switch args[0] {
	case "scan":
		runScan(dryRun)
	case "clean":
		runClean(dryRun)
	case "uninstall":
		if len(args) < 2 {
			fmt.Fprintf(os.Stderr, "Usage: arch-clear uninstall <package-name>\n")
			os.Exit(1)
		}
		runUninstall(args[1], dryRun)
	case "packages":
		runPackages(dryRun)
	case "strata":
		runStrata(dryRun)
	case "pulse":
		runPulse()
	case "doctor":
		doctor()
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", args[0])
		fmt.Fprintf(os.Stderr, "Usage: arch-clear [scan|clean|uninstall|packages|strata|pulse|doctor] [flags]\n")
		os.Exit(1)
	}
}

func runScan(dryRun *bool) {
	// Run all scans and produce a plan
	// For now, just scan strata as a demonstration
	strataPlan, err := scan.ScanStrata("/home")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error scanning strata: %v\n", err)
		os.Exit(1)
	}

	// Convert to plan items
	var items []plan.Item
	for _, folder := range strataPlan.Folders {
		items = append(items, plan.Item{
			Path:   folder.Path,
			Size:   folder.Size,
			Tier:   plan.TierSafe, // strata items are safe by default
			Reason: "disk usage",
		})
	}

	// Print summary
	total := strataPlan.TotalSize
	fmt.Printf("Scanned %s: %d bytes (%d files)\n", strataPlan.RootPath, total, strataPlan.FileCount)
	fmt.Printf("Found %d items\n", len(items))
}

func runClean(dryRun *bool) {
	// This would execute a plan
	// For now, just show what would be cleaned
	fmt.Println("Clean mode - would execute the plan")
	if *dryRun {
		fmt.Println(" (dry-run mode)")
	}
}

func runUninstall(name string, dryRun *bool) {
	fmt.Printf("Uninstalling: %s\n", name)
	if *dryRun {
		fmt.Println(" (dry-run mode)")
	}
}

func runPackages(dryRun *bool) {
	fmt.Println("Packages mode - showing package list")
	if *dryRun {
		fmt.Println(" (dry-run mode)")
	}
}

func runStrata(dryRun *bool) {
	fmt.Println("Strata mode - disk explorer")
	if *dryRun {
		fmt.Println(" (dry-run mode)")
	}
}

func runPulse() {
	fmt.Println("Pulse mode - system status")
}

func doctor() {
	fmt.Println("Doctor - checking system state")
	// Check: pkexec, polkit agent, pacman lock, graphics libs
	fmt.Println("  - pkexec: check")
	fmt.Println("  - polkit agent: check")
	fmt.Println("  - pacman lock: check")
	fmt.Println("  - graphics libs: check")
}