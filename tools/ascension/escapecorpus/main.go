// Command escapecorpus measures the write_file.content double-escape
// correction against an adversarial corpus with ground truth: which values
// are the model failure signature (repair expected) and which carry
// intentional escapes (repair forbidden).
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/yashlabs-opensource/baton/internal/protocol"
	"github.com/yashlabs-opensource/baton/internal/reliability"
)

type tc struct {
	ID           string  `json:"id"`
	Category     string  `json:"category"`
	Path         *string `json:"path"`
	Content      string  `json:"content"`
	ShouldRepair bool    `json:"should_repair"`
	Intended     *string `json:"intended"`
}

func main() {
	corpus := flag.String("corpus", "internal/reliability/testdata/escape_corpus.json", "corpus")
	exts := flag.String("extensions", "", "comma-separated extension allowlist (e.g. .py,.js); empty = no gate")
	withRows := flag.Bool("rows", false, "include per-case rows")
	flag.Parse()
	b, err := os.ReadFile(*corpus)
	if err != nil {
		panic(err)
	}
	var cases []tc
	if err := json.Unmarshal(b, &cases); err != nil {
		panic(err)
	}
	ts, _ := reliability.BuildToolSet([]protocol.Tool{{Name: "write_file", Parameters: json.RawMessage(
		`{"type":"object","properties":{"path":{"type":"string"},"content":{"type":"string"}},"required":["path","content"],"additionalProperties":false}`)}})
	pol := reliability.DefaultPolicy()
	pol.DoubleEscape = &reliability.DoubleEscapePolicy{Tools: map[string]bool{"write_file": true}, Fields: map[string]bool{"content": true}}
	if *exts != "" {
		pol.DoubleEscape.Extensions = map[string]bool{}
		for _, e := range strings.Split(*exts, ",") {
			pol.DoubleEscape.Extensions[strings.TrimSpace(e)] = true
		}
	}
	var tp, fp, fn, tn, wrong int
	type row struct {
		ID, Category, Outcome string
	}
	var rows []row
	for _, c := range cases {
		path := "file.txt"
		if c.Path != nil {
			path = *c.Path
		}
		args, _ := json.Marshal(map[string]string{"path": path, "content": c.Content})
		o := reliability.ValidateCalls([]reliability.Candidate{{Name: "write_file", Arguments: args}}, ts, pol)
		var got struct {
			Content string `json:"content"`
		}
		json.Unmarshal(o.Calls[0].Arguments, &got)
		changed := got.Content != c.Content
		out := ""
		switch {
		case c.ShouldRepair && changed && c.Intended != nil && got.Content == *c.Intended:
			tp++
			out = "correct_repair"
		case c.ShouldRepair && changed:
			wrong++
			out = "repaired_to_wrong_content"
		case c.ShouldRepair:
			fn++
			out = "missed_repair"
		case changed:
			fp++
			out = "FALSE_REPAIR"
		default:
			tn++
			out = "correct_abstain"
		}
		rows = append(rows, row{c.ID, c.Category, out})
	}
	byCat := map[string]map[string]int{}
	for _, r := range rows {
		if byCat[r.Category] == nil {
			byCat[r.Category] = map[string]int{}
		}
		byCat[r.Category][r.Outcome]++
	}
	res := map[string]any{"cases": len(cases), "correct_repair": tp, "missed_repair": fn, "false_repair": fp,
		"repaired_to_wrong_content": wrong, "correct_abstain": tn, "by_category": byCat}
	if *withRows {
		res["rows"] = rows
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", " ")
	enc.Encode(res)
	fmt.Fprintf(os.Stderr, "correct_repair=%d missed=%d FALSE_REPAIR=%d wrong_content=%d correct_abstain=%d\n", tp, fn, fp, wrong, tn)
}
