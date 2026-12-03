package controlplane

import (
	"strings"
	"testing"
	"time"
)

func TestP137TransportReliabilityConfig(t *testing.T) {
	base := minimalConfig("")
	with := func(extra string) string {
		return strings.Replace(base, "  timeout: 5s\n", "  timeout: 5s\n"+extra, 1)
	}
	c, err := Load(writeTemp(t, with("  idle_conn_timeout: 4s\n  connection_replay: {mode: stale_only, max: 2, window: 500ms}\n")))
	if err != nil {
		t.Fatal(err)
	}
	if c.Backend.IdleConnTimeout != 4*time.Second || c.Backend.StaleReplays() != 2 || c.Backend.ConnectionReplay.Window != 500*time.Millisecond {
		t.Fatalf("%+v", c.Backend)
	}
	c, err = Load(writeTemp(t, with("  connection_replay: {mode: off}\n")))
	if err != nil || c.Backend.StaleReplays() >= 0 {
		t.Fatalf("off must disable replay: %v %d", err, c.Backend.StaleReplays())
	}
	d := Default()
	if d.Backend.StaleReplays() != 0 || d.Backend.RetryUnknownDispatch || d.Telemetry.TransportTrace {
		t.Fatal("defaults: replay default (1 via transport), unknown-dispatch retry off, trace off")
	}
	for _, bad := range []string{
		"  connection_replay: {mode: always}\n",
		"  connection_replay: {max: 4}\n",
		"  connection_replay: {window: 11s}\n",
		"  idle_conn_timeout: -1s\n",
	} {
		if _, err := Load(writeTemp(t, with(bad))); err == nil {
			t.Fatalf("accepted %q", bad)
		}
	}
}
