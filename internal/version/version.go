package version

import "runtime"

var (
	Version   = "0.2.0-apex-final"
	Commit    = "dev"
	BuildDate = "unknown"
)

func String() string {
	return Version + " (" + Commit + ", " + BuildDate + ", " + runtime.Version() + ")"
}
