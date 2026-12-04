// Command escapereplay applies Baton's production double-escape correction
// (reliability.ValidateCalls with an allowlisted DoubleEscapePolicy) to the
// write_file calls recorded in championship trajectories. It is an offline
// counterfactual for one gateway policy on recorded model output; it does not
// re-run the model, so later turns that would differ are not simulated.
//
// Input: JSONL lines {"task_id","arm","path","arguments"}. Output: the same
// plus {"valid","repaired","repairs","content"}.
package main

import (
	"bufio"
	"encoding/json"
	"os"

	"github.com/yashlabs-opensource/baton/internal/protocol"
	"github.com/yashlabs-opensource/baton/internal/reliability"
)

func main() {
	ts, err := reliability.BuildToolSet([]protocol.Tool{{Name: "write_file", Parameters: json.RawMessage(
		`{"type":"object","properties":{"path":{"type":"string"},"content":{"type":"string"}},"required":["path","content"],"additionalProperties":false}`)}})
	if err != nil {
		panic(err)
	}
	pol := reliability.DefaultPolicy()
	pol.DoubleEscape = &reliability.DoubleEscapePolicy{Tools: map[string]bool{"write_file": true}, Fields: map[string]bool{"content": true}}
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 1<<20), 1<<24)
	enc := json.NewEncoder(os.Stdout)
	for sc.Scan() {
		var in map[string]any
		if json.Unmarshal(sc.Bytes(), &in) != nil {
			continue
		}
		args, _ := in["arguments"].(string)
		o := reliability.ValidateCalls([]reliability.Candidate{{Index: 0, Name: "write_file", Arguments: []byte(args)}}, ts, pol)
		in["valid"] = o.AllValid
		in["repaired"] = o.Repaired
		var kinds []string
		for _, r := range o.Repairs {
			kinds = append(kinds, r.Kind)
		}
		in["repairs"] = kinds
		if len(o.Calls) == 1 {
			in["repaired_arguments"] = string(o.Calls[0].Arguments)
			var a struct {
				Content string `json:"content"`
			}
			json.Unmarshal(o.Calls[0].Arguments, &a)
			in["content"] = a.Content
		}
		enc.Encode(in)
	}
}
