package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	demoMode := flag.Bool("demo", false, "run in demo mode")
	version := flag.Bool("version", false, "print version")
	flag.Parse()

	if *version {
		fmt.Println("arch-clear v0.1.0")
		os.Exit(0)
	}

	if *demoMode {
		fmt.Println("arch-clear demo mode - no operations performed")
		os.Exit(0)
	}

	// Normal mode - show help/instruction since we don't launch a window
	fmt.Println("arch-clear - use --demo for demo mode or --version for version")
	fmt.Println("This binary is intended for appimage packaging, not direct execution.")
	os.Exit(0)
}
