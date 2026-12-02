package gateway

import (
	"strings"
	"testing"

	"github.com/yashlabs-opensource/baton/internal/controlplane"
)

func TestPhase106MASIBackendMismatchAbstains(t *testing.T) {
	fv, srv, g := masiGateway(t, true, validWrite, nil)
	g.masi.Runtime.Backend = "not-the-selected-backend"
	body := masiBody(false, masiWriteTools, "")
	resp, out := masiPost(t, srv, body)
	if resp.StatusCode != 200 {
		t.Fatalf("status %d: %s", resp.StatusCode, out)
	}
	if string(fv.bodies[0]) != body {
		t.Fatal("mismatched backend received a transformed body")
	}
	if resp.Header.Get("X-Baton-Schema-Outcome") != "abstained" {
		t.Fatalf("outcome=%q", resp.Header.Get("X-Baton-Schema-Outcome"))
	}
}

func TestPhase106RegenerationSendsEscalatedBody(t *testing.T) {
	n := 0
	reply := func([]byte) []fakeCall {
		n++
		if n == 1 {
			return []fakeCall{{"write_file", `{"path":"a.py"}`}}
		}
		return []fakeCall{{"write_file", `{"path":"a.py","content":"x"}`}}
	}
	fv, srv, _ := masiGateway(t, false, reply, func(c *controlplane.Config) {
		c.Reliability.Regeneration.Enabled = true
		c.Reliability.Regeneration.MaxAttempts = 1
	})
	body := masiBody(false, masiWriteTools, "")
	masiPost(t, srv, body)
	if len(fv.bodies) != 2 {
		t.Fatalf("attempts=%d", len(fv.bodies))
	}
	if string(fv.bodies[0]) != body {
		t.Fatal("first attempt changed the original request")
	}
	if string(fv.bodies[1]) == body || !strings.Contains(string(fv.bodies[1]), `"tool_choice":"required"`) {
		t.Fatalf("regeneration did not apply the intended wire change: %s", fv.bodies[1])
	}
}

func TestPhase106RawFieldPatchPreservesUnrelatedBytes(t *testing.T) {
	raw := []byte(`{"model":"m","user":"tenant-a","tools":[],"tool_choice":"auto"}`)
	out, ok := setTopLevelField(raw, "tool_choice", []byte(`"required"`))
	if !ok {
		t.Fatal("patch failed")
	}
	want := `{"model":"m","user":"tenant-a","tools":[],"tool_choice":"required"}`
	if string(out) != want {
		t.Fatalf("got %s", out)
	}
	out, ok = setTopLevelField([]byte(`{"model":"m","user":"tenant-a"}`), "tool_choice", []byte(`"required"`))
	if !ok || string(out) != `{"model":"m","user":"tenant-a","tool_choice":"required"}` {
		t.Fatalf("insert got %s ok=%v", out, ok)
	}
}
