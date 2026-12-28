// Package version holds build metadata injected by the release workflow.
package version

// Version is overridden at build time with:
//
//	-ldflags "-X github.com/nahom-network/netpulse/internal/version.Version=1.2.3"
var Version = "0.2.0"

// Commit and Date are also populated by release builds.
var (
	Commit = "dev"
	Date   = "unknown"
)

// String returns the human-readable version string shown in the UI and CLI.
func String() string {
	if Commit == "" || Commit == "dev" {
		return Version
	}
	return Version + " (" + Commit + ")"
}
