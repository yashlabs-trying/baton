// Package toolselect is the opt-in, deterministic large-catalog shortlist
// reference policy. It only chooses a model-facing subset; the caller keeps
// the original tools authoritative for validation.
package toolselect

import (
	"encoding/json"
	"math"
	"sort"
	"strings"

	"github.com/yashlabs-opensource/baton/internal/protocol"
)

const PolicyVersion = "round2_large_catalog_lexical_prune_v1"

type Options struct {
	MinTools int
	K        int
	Core     []string
	// Prior is a previously selected sticky order for the same session and
	// catalog. Missing names make the selector fall back to fresh scoring.
	Prior []string
}

type Decision struct {
	Applied  bool
	Reason   string
	Selected []protocol.Tool
	Order    []string
}

func wordSet(s string) map[string]int {
	out := map[string]int{}
	for _, w := range strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !(r >= 'a' && r <= 'z') && !(r >= '0' && r <= '9')
	}) {
		out[w]++
	}
	return out
}

func toolText(t protocol.Tool) string {
	return t.Name + " " + t.Description + " " + string(t.Parameters)
}

// Select applies the frozen k=8 reference policy. It is deterministic and
// never changes the input slice or any tool schema.
func Select(ir *protocol.Request, opt Options) Decision {
	if ir == nil || len(ir.Tools) < opt.MinTools || opt.K <= 0 {
		return Decision{Reason: "catalog_below_minimum_or_disabled"}
	}
	if len(opt.Prior) > 0 {
		byName := map[string]protocol.Tool{}
		for _, t := range ir.Tools {
			byName[t.Name] = t
		}
		out := make([]protocol.Tool, 0, len(opt.Prior))
		for _, n := range opt.Prior {
			if t, ok := byName[n]; ok {
				out = append(out, t)
			}
		}
		if len(out) >= opt.MinTools && len(out) < len(ir.Tools) {
			return Decision{Applied: true, Reason: "sticky", Selected: out, Order: append([]string(nil), opt.Prior...)}
		}
	}
	core := map[string]bool{}
	for _, n := range opt.Core {
		core[n] = true
	}
	docs := make([]map[string]int, len(ir.Tools))
	for i, t := range ir.Tools {
		docs[i] = wordSet(toolText(t))
	}
	df := map[string]int{}
	for _, d := range docs {
		for w := range d {
			df[w]++
		}
	}
	query := map[string]bool{}
	for _, m := range ir.Messages {
		if m.Role != protocol.RoleUser {
			continue
		}
		for w := range wordSet(m.Text()) {
			query[w] = true
		}
		break
	}
	n := len(ir.Tools)
	avg := 0.0
	for _, d := range docs {
		avg += float64(len(d))
	}
	avg /= float64(n)
	type scored struct {
		idx   int
		name  string
		score float64
	}
	scores := make([]scored, 0, n)
	for i, t := range ir.Tools {
		s := 0.0
		for w := range query {
			tf := docs[i][w]
			if tf == 0 {
				continue
			}
			idf := math.Log(1 + (float64(n-df[w])+0.5)/(float64(df[w])+0.5))
			s += idf * float64(tf) * 2.2 / (float64(tf) + 1.2*(1-0.75+0.75*float64(len(docs[i]))/math.Max(avg, 1)))
		}
		scores = append(scores, scored{i, t.Name, s})
	}
	sort.SliceStable(scores, func(i, j int) bool {
		if scores[i].score != scores[j].score {
			return scores[i].score > scores[j].score
		}
		return scores[i].name < scores[j].name
	})
	keep := map[int]bool{}
	for i, t := range ir.Tools {
		if core[t.Name] {
			keep[i] = true
		}
	}
	added := 0
	for _, s := range scores {
		if keep[s.idx] {
			continue
		}
		if added >= opt.K {
			break
		}
		keep[s.idx] = true
		added++
	}
	order := make([]string, 0, len(keep))
	coreNames := make([]string, 0, len(core))
	for n := range core {
		coreNames = append(coreNames, n)
	}
	sort.Strings(coreNames)
	for _, n := range coreNames {
		if idx, ok := idxByName(ir.Tools, n); ok && keep[idx] {
			order = append(order, n)
		}
	}
	for _, s := range scores {
		if keep[s.idx] && !core[s.name] {
			order = append(order, s.name)
		}
	}
	out := make([]protocol.Tool, 0, len(order))
	for _, n := range order {
		if idx, ok := idxByName(ir.Tools, n); ok {
			out = append(out, ir.Tools[idx])
		}
	}
	if len(out) >= len(ir.Tools) {
		return Decision{Reason: "shortlist_not_smaller"}
	}
	return Decision{Applied: true, Reason: "selected", Selected: out, Order: order}
}

func idxByName(tools []protocol.Tool, name string) (int, bool) {
	for i, t := range tools {
		if t.Name == name {
			return i, true
		}
	}
	return 0, false
}

// StableIdentity returns a deterministic digest of the original authorized
// tool catalog. It is used only for evidence and cache identity.
func StableIdentity(tools []protocol.Tool) string {
	b, _ := json.Marshal(tools)
	// Keep this package dependency-free; callers can hash this canonical JSON.
	return string(b)
}
