// Package buildinfo exposes the build identity stamped at link time.
package buildinfo

import (
	"fmt"
	"strings"
)

// Version is the semantic release line.
var Version = "0.2.3"

// SHA is the short git commit stamped by the packaging script.
var SHA = "dev"

// Built is the utc build timestamp stamped by the packaging script.
var Built = "unknown"

// String returns a single lowercase identity line for --version and settings.
func String() string {
	sha := strings.TrimSpace(SHA)
	built := strings.TrimSpace(Built)
	if sha == "" || sha == "dev" {
		return fmt.Sprintf("arch-clear v%s (unbuilt)", Version)
	}
	if built == "" || built == "unknown" {
		return fmt.Sprintf("arch-clear v%s (%s)", Version, sha)
	}
	return fmt.Sprintf("arch-clear v%s (%s, %s)", Version, sha, built)
}

// Info is the structured identity exposed to the frontend.
type Info struct {
	Version string
	SHA     string
	Built   string
	Line    string
}

// Snapshot returns the current build identity.
func Snapshot() Info {
	return Info{Version: Version, SHA: SHA, Built: Built, Line: String()}
}
