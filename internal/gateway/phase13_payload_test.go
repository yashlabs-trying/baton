package gateway

import "github.com/yashlabs-opensource/baton/internal/agentpayload"

func agentPayload(target int, stream bool) []byte { return agentpayload.Generate(target, stream) }

var phase13Sizes = []struct {
	name string
	n    int
}{
	{"1KiB", 1 << 10}, {"10KiB", 10 << 10}, {"100KiB", 100 << 10}, {"1MiB", 1 << 20}, {"4MiB", 4 << 20}, {"8MiB", 8 << 20},
}
