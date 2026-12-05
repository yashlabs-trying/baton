package version

import "runtime"

var (
	Version   = "0.3.0-rc.1"
	Commit    = "dev"
	BuildDate = "unknown"
)

func String() string {
	return Version + " (" + Commit + ", " + BuildDate + ", " + runtime.Version() + ")"
}
