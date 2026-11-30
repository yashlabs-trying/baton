package version

import "runtime"

var (
	Version   = "0.1.0-phase1"
	Commit    = "dev"
	BuildDate = "unknown"
)

func String() string {
	return Version + " (" + Commit + ", " + BuildDate + ", " + runtime.Version() + ")"
}
