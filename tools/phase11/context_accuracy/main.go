// Command context_accuracy replays Baton's production session token
// estimator (affinity.EstimateInputTokens / affinity.Observe) over the real
// multi-turn requests captured in Phase 10.7 (Qwen2.5-7B-Instruct-AWQ on
// vLLM 0.10.2). The ground truth is the prompt_tokens vLLM reported for each
// request, i.e. the real tokenizer plus chat template and tool rendering.
// Each turn is estimated before its own count is revealed, exactly as the
// gateway would at admission.
package main

import (
	"bufio"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"

	"github.com/yashlabs-opensource/baton/internal/affinity"
	"github.com/yashlabs-opensource/baton/internal/protocol"
)

type capture struct {
	TS          json.Number `json:"ts"`
	Label       string      `json:"label"`
	RequestB64  string      `json:"request_b64"`
	ResponseB64 string      `json:"response_b64"`
}

type row struct {
	Label        string  `json:"label"`
	Arm          string  `json:"arm"`
	Session      int     `json:"session"`
	Turn         int     `json:"turn"`
	InputBytes   int     `json:"input_bytes"`
	ActualTokens int     `json:"vllm_prompt_tokens"`
	Estimate     int     `json:"estimate"`
	Source       string  `json:"estimate_source"`
	ErrPct       float64 `json:"error_pct"`
	LowerBound   int     `json:"legacy_lower_bound_16B"`
}

func usage(resp []byte) (int, bool) {
	var u struct {
		Usage *struct {
			PromptTokens int `json:"prompt_tokens"`
		} `json:"usage"`
	}
	if json.Unmarshal(resp, &u) == nil && u.Usage != nil {
		return u.Usage.PromptTokens, true
	}
	sc := bufio.NewScanner(bytes.NewReader(resp))
	sc.Buffer(make([]byte, 1<<20), 8<<20)
	for sc.Scan() {
		l := bytes.TrimPrefix(sc.Bytes(), []byte("data: "))
		if json.Unmarshal(l, &u) == nil && u.Usage != nil && u.Usage.PromptTokens > 0 {
			return u.Usage.PromptTokens, true
		}
	}
	return 0, false
}

func main() {
	dir := flag.String("captures", "reports/phase10.7/evidence/gpu/captures", "capture directory")
	out := flag.String("out", "", "JSONL output")
	flag.Parse()
	var rows []row
	sid := 0
	for _, arm := range []string{"A", "D", "E", "F"} {
		f, err := os.Open(filepath.Join(*dir, arm+".jsonl"))
		if err != nil {
			panic(err)
		}
		dec := json.NewDecoder(f)
		dec.UseNumber()
		type turn struct {
			ts     float64
			msgs   int
			bytes  int
			tokens int
			task   string
		}
		bySession := map[string][]turn{}
		for dec.More() {
			var c capture
			if err := dec.Decode(&c); err != nil {
				panic(err)
			}
			req, _ := base64.StdEncoding.DecodeString(c.RequestB64)
			resp, _ := base64.StdEncoding.DecodeString(c.ResponseB64)
			w, err := protocol.DecodeOpenAIChatRequest(req)
			if err != nil {
				continue
			}
			ir, err := w.ToAgentIR()
			if err != nil || len(ir.Messages) < 2 {
				continue
			}
			tok, ok := usage(resp)
			if !ok {
				continue
			}
			task := ""
			for _, m := range ir.Messages {
				if m.Role == protocol.RoleUser {
					task = m.Text()
					break
				}
			}
			ts, _ := strconv.ParseFloat(string(c.TS), 64)
			sh := affinity.ShapeOf(ir)
			bySession[task] = append(bySession[task], turn{ts: ts, msgs: len(ir.Messages), bytes: sh.InputBytes, tokens: tok, task: task})
		}
		f.Close()
		keys := make([]string, 0, len(bySession))
		for k := range bySession {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			ts := bySession[k]
			sort.Slice(ts, func(i, j int) bool { return ts[i].ts < ts[j].ts })
			// A task may have been run more than once in an arm; split runs
			// where the conversation restarts (message count drops).
			var e affinity.Entry
			known := false
			sid++
			turnNo := 0
			prevMsgs := 0
			for _, t := range ts {
				if t.msgs <= prevMsgs {
					e, known = affinity.Entry{}, false
					sid++
					turnNo = 0
				}
				prevMsgs = t.msgs
				est, src := affinity.EstimateInputTokens(t.bytes, e, known)
				errPct := 100 * float64(est-t.tokens) / float64(t.tokens)
				rows = append(rows, row{Label: "real_vllm_counts", Arm: arm, Session: sid, Turn: turnNo, InputBytes: t.bytes,
					ActualTokens: t.tokens, Estimate: est, Source: src, ErrPct: errPct, LowerBound: (t.bytes + 15) / 16})
				affinity.Observe(&e, t.bytes, t.tokens, 0, false)
				known = true
				turnNo++
			}
		}
	}
	if *out != "" {
		fh, _ := os.Create(*out)
		enc := json.NewEncoder(fh)
		for _, r := range rows {
			_ = enc.Encode(r)
		}
		fh.Close()
	}
	bySrc := map[string][]float64{}
	lbViol := 0
	for _, r := range rows {
		bySrc[r.Source] = append(bySrc[r.Source], math.Abs(r.ErrPct))
		if r.LowerBound > r.ActualTokens {
			lbViol++
		}
	}
	fmt.Printf("requests=%d sessions=%d (real vLLM prompt_tokens; Qwen2.5-7B-AWQ)\n", len(rows), sid)
	fmt.Printf("%-20s %6s %9s %9s %9s %9s\n", "source", "n", "MAE%", "p50|e|%", "p90|e|%", "max|e|%")
	for _, s := range []string{affinity.EstByteHeuristic, affinity.EstSessionAnchored, affinity.EstSessionCalibrated} {
		v := bySrc[s]
		if len(v) == 0 {
			continue
		}
		sort.Float64s(v)
		sum := 0.0
		for _, x := range v {
			sum += x
		}
		q := func(p float64) float64 { return v[int(math.Ceil(p*float64(len(v))))-1] }
		fmt.Printf("%-20s %6d %8.2f%% %8.2f%% %8.2f%% %8.2f%%\n", s, len(v), sum/float64(len(v)), q(.5), q(.9), v[len(v)-1])
	}
	fmt.Printf("legacy 16B/token lower bound violations: %d of %d\n", lbViol, len(rows))
}
