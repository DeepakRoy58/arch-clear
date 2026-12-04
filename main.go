package main

import (
	"os"

	"arch-clear/internal/appentry"
)

func main() {
	os.Exit(appentry.Main(os.Args[1:]))
}
