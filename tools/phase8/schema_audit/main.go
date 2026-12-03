package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/yashlabs-opensource/baton/internal/compat"
)

type rec struct {
	Slug            string          `json:"slug"`
	InputParameters json.RawMessage `json:"input_parameters"`
}

func main() {
	f, err := os.Open(os.Args[1])
	if err != nil {
		panic(err)
	}
	defer f.Close()
	cat, err := compat.NewCatalog()
	if err != nil {
		panic(err)
	}
	p, _ := cat.Registry.Get("gemini")
	c := compat.New(cat.Registry, compat.Options{TrustedIngress: true})
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1024*1024), 8*1024*1024)
	accepted, rejected := 0, 0
	reasons := map[string]int{}
	for n := 0; sc.Scan() && n < 1000; n++ {
		var t rec
		if json.Unmarshal(sc.Bytes(), &t) != nil || len(t.InputParameters) == 0 {
			continue
		}
		body, _ := json.Marshal(map[string]any{"model": "m", "messages": []any{map[string]any{"role": "user", "content": "x"}}, "tools": []any{map[string]any{"type": "function", "function": map[string]any{"name": t.Slug, "parameters": json.RawMessage(t.InputParameters)}}}})
		_, err := c.Prepare(p, "gemini-2.0-flash", body, &compat.Credentials{APIKey: "k", BaseURL: "http://127.0.0.1:9"})
		if err == nil {
			accepted++
		} else if errors.Is(err, compat.ErrUnsupported) {
			rejected++
			msg := err.Error()
			for _, k := range []string{"oneOf", "anyOf", "allOf", "additionalProperties", "$ref", "$defs", "patternProperties", "not", "if", "then", "else"} {
				if strings.Contains(msg, "\""+k+"\"") {
					reasons[k]++
					break
				}
			}
		} else {
			reasons["other"]++
		}
	}
	out := map[string]any{"schemas": accepted + rejected, "accepted": accepted, "rejected": rejected, "reject_reasons": reasons, "policy": "strict Gemini schema rejection; no silent weakening"}
	b, _ := json.MarshalIndent(out, "", " ")
	os.Stdout.Write(b)
	fmt.Println()
	_ = os.WriteFile(os.Args[2], b, 0644)
}
