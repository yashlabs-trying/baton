package gateway

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"testing"

	"github.com/yashlabs-opensource/baton/internal/protocol"
)

// promptHashReference is the pre-Phase-13 implementation.
func promptHashReference(key []byte, ir *protocol.Request) string {
	b, _ := json.Marshal(ir.Messages)
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(ir.Model))
	mac.Write([]byte{0})
	mac.Write(b)
	return hex.EncodeToString(mac.Sum(nil))
}

func checkPromptHash(t testing.TB, body []byte) {
	w, err := protocol.DecodeOpenAIChatRequest(body)
	if err != nil {
		return
	}
	ir, err := w.ToAgentIR()
	if err != nil {
		return
	}
	g := &Gateway{hashKey: []byte("phase13-key")}
	if got, want := g.promptHash(ir), promptHashReference(g.hashKey, ir); got != want {
		t.Fatalf("prompt hash changed for %.200q", body)
	}
}

func TestPromptHashUnchanged(t *testing.T) {
	for _, n := range []int{1 << 10, 10 << 10, 100 << 10, 1 << 20} {
		checkPromptHash(t, agentPayload(n, false))
	}
	checkPromptHash(t, []byte(`{"model":"m","messages":[{"role":"user","content":"<script>&\u2028 \ud800"}]}`))
}

func FuzzPromptHashUnchanged(f *testing.F) {
	f.Add("hello <b>&amp;</b>", "{\"a\":\"\\u2029\"}")
	f.Fuzz(func(t *testing.T, content, args string) {
		if !json.Valid([]byte(args)) {
			args = `{"q":` + string(must(json.Marshal(content))) + `}`
		}
		cb, _ := json.Marshal(content)
		ab, _ := json.Marshal(args)
		body := `{"model":"m","messages":[{"role":"user","content":` + string(cb) + `},{"role":"assistant","content":` + string(cb) +
			`,"tool_calls":[{"id":"c","type":"function","function":{"name":"f","arguments":` + string(ab) + `}}]},{"role":"tool","tool_call_id":"c","content":[{"type":"text","text":` + string(cb) + `}]}]}`
		checkPromptHash(t, []byte(body))
	})
}

func must(b []byte, err error) []byte {
	if err != nil {
		panic(err)
	}
	return b
}
