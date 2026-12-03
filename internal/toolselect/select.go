// Package toolselect is the opt-in, deterministic large-catalog shortlist
// policy frozen in research as round2_large_catalog_lexical_prune_v1
// (tools/intelligence_lab/lab/interventions.py: LexicalPrune with restore).
//
// It only chooses a model-facing subset. The caller keeps the original tools
// authoritative for validation and never executes anything here.
//
// The shortlist is a pure function of (first user message, authorized
// catalog, k, core), exactly as in the research runner, which computed it once
// per episode from the first user message. Because that message is the same on
// every turn of an episode, recomputing it per request yields the research
// "sticky" subset without any session table: no TTL, no cross-tenant state,
// and identical behavior with or without session identity, across restarts
// and across backend failover.
package toolselect

import (
	"math"
	"sort"
	"strings"

	"github.com/yashlabs-opensource/baton/internal/protocol"
)

const PolicyVersion = "round2_large_catalog_lexical_prune_v1"

// BM25 constants of the frozen reference (_bm25 defaults).
const (
	bm25K1 = 1.2
	bm25B  = 0.75
)

type Options struct {
	MinTools int
	K        int
	Core     []string
}

// Decision is the per-request outcome.
//
//   - Applied: Selected is the model-facing subset, in original catalog order.
//   - Restored: an assistant turn in the history called an authorized tool
//     that the shortlist hides, so the full catalog is sent (research restore).
//   - otherwise the policy abstained for Reason and the request is unchanged.
type Decision struct {
	Applied  bool
	Restored bool
	Reason   string
	Selected []protocol.Tool
	// Kept is the research "kept" list: sorted core names present in the
	// catalog, then the top-k BM25 names that are not core, in rank order.
	Kept []string
}

const (
	ReasonBelowMinimum   = "catalog_below_minimum_or_disabled"
	ReasonAmbiguousNames = "ambiguous_tool_names"
	ReasonBadParameters  = "unsupported_parameters_json"
	ReasonNotSmaller     = "shortlist_not_smaller"
	ReasonRestored       = "pruned_tool_referenced"
	ReasonSelected       = "selected"
)

type posting struct {
	doc int32
	tf  int32
}

// Catalog is the immutable BM25 index of one authorized tool catalog. It is
// safe for concurrent use and holds no request data.
type Catalog struct {
	names    []string
	index    map[string]int32
	docLen   []float64
	avg      float64
	postings map[string][]posting
	byName   []int32 // doc indices in name order (zero-score tie order)
	retained int     // approximate bytes held, for cache accounting
}

// NewCatalog indexes tools. It returns a non-empty reason when the policy
// must abstain for this catalog regardless of the request.
func NewCatalog(tools []protocol.Tool) (*Catalog, string) {
	n := len(tools)
	c := &Catalog{
		names:    make([]string, n),
		index:    make(map[string]int32, n),
		docLen:   make([]float64, n),
		postings: map[string][]posting{},
		byName:   make([]int32, n),
	}
	total := 0
	tf := map[string]int32{}
	for i, t := range tools {
		if t.Name == "" {
			return nil, ReasonAmbiguousNames
		}
		if _, dup := c.index[t.Name]; dup {
			// The reference keys tools by name (a dict); duplicates make the
			// authorized identity ambiguous, so Baton abstains instead.
			return nil, ReasonAmbiguousNames
		}
		c.names[i] = t.Name
		c.index[t.Name] = int32(i)
		c.byName[i] = int32(i)
		words, ok := toolTokens(t)
		if !ok {
			return nil, ReasonBadParameters
		}
		c.docLen[i] = float64(len(words))
		total += len(words)
		clear(tf)
		for _, w := range words {
			tf[w]++
		}
		for w, f := range tf {
			c.postings[w] = append(c.postings[w], posting{int32(i), f})
		}
		c.retained += len(t.Name) + 48 + len(tf)*8
	}
	for w, p := range c.postings {
		c.retained += len(w) + 48 + cap(p)*8
	}
	if n > 0 {
		c.avg = float64(total) / float64(n)
	}
	sort.Slice(c.byName, func(i, j int) bool { return c.names[c.byName[i]] < c.names[c.byName[j]] })
	return c, ""
}

// Len is the number of tools in the catalog.
func (c *Catalog) Len() int { return len(c.names) }

// Retained approximates the bytes the index holds.
func (c *Catalog) Retained() int { return c.retained }

// Plan applies the frozen policy to one request without an index cache.
func Plan(ir *protocol.Request, opt Options) Decision {
	if ir == nil || opt.K <= 0 || len(ir.Tools) < opt.MinTools {
		return Decision{Reason: ReasonBelowMinimum}
	}
	c, reason := NewCatalog(ir.Tools)
	if reason != "" {
		return Decision{Reason: reason}
	}
	return c.Plan(ir, opt)
}

// Plan applies the frozen policy using this catalog's index. ir.Tools must be
// the catalog the index was built from. It never mutates ir.
func (c *Catalog) Plan(ir *protocol.Request, opt Options) Decision {
	if ir == nil || opt.K <= 0 || len(ir.Tools) < opt.MinTools || len(ir.Tools) != len(c.names) {
		return Decision{Reason: ReasonBelowMinimum}
	}
	kept := c.kept(firstUserText(ir.Messages), opt)
	keep := make(map[string]struct{}, len(kept))
	for _, n := range kept {
		keep[n] = struct{}{}
	}
	for _, m := range ir.Messages {
		if m.Role != protocol.RoleAssistant {
			continue
		}
		for _, call := range m.ToolCalls {
			if _, inCatalog := c.index[call.Name]; !inCatalog {
				continue
			}
			if _, shown := keep[call.Name]; !shown {
				return Decision{Restored: true, Reason: ReasonRestored, Kept: kept}
			}
		}
	}
	if len(kept) >= len(c.names) {
		return Decision{Reason: ReasonNotSmaller, Kept: kept}
	}
	out := make([]protocol.Tool, 0, len(kept))
	for _, t := range ir.Tools {
		if _, ok := keep[t.Name]; ok {
			out = append(out, t)
		}
	}
	return Decision{Applied: true, Reason: ReasonSelected, Selected: out, Kept: kept}
}

// firstUserText mirrors next(m["content"] for m in messages if role=="user").
// Text blocks of a multi-part message are joined with a space so separate
// parts cannot merge into one token (the reference only saw string content).
func firstUserText(msgs []protocol.Message) string {
	for _, m := range msgs {
		if m.Role != protocol.RoleUser {
			continue
		}
		var b strings.Builder
		for _, c := range m.Content {
			if c.Type == protocol.ContentText {
				if b.Len() > 0 {
					b.WriteByte(' ')
				}
				b.WriteString(c.Text)
			}
		}
		return b.String()
	}
	return ""
}

// kept reproduces sorted(core & docs) + [n for n in _bm25(q, docs, k) if n not in core].
func (c *Catalog) kept(query string, opt Options) []string {
	n := len(c.names)
	// Distinct query terms present in the corpus, in a fixed order, so each
	// document's float sum is accumulated in one reproducible order.
	qset := map[string]struct{}{}
	for _, w := range pyWords(query) {
		if _, ok := c.postings[w]; ok {
			qset[w] = struct{}{}
		}
	}
	q := make([]string, 0, len(qset))
	for w := range qset {
		q = append(q, w)
	}
	sort.Strings(q)
	scores := make([]float64, n)
	var hit []int32
	for _, w := range q {
		ps := c.postings[w]
		d := float64(len(ps))
		idf := math.Log(1 + (float64(n)-d+0.5)/(d+0.5))
		for _, p := range ps {
			f := float64(p.tf)
			// Terms with tf == 0 add exactly +0.0 in the reference; skipping
			// them leaves every sum bit-identical.
			if scores[p.doc] == 0 {
				hit = append(hit, p.doc)
			}
			scores[p.doc] += idf * f * (bm25K1 + 1) / (f + bm25K1*(1-bm25B+bm25B*c.docLen[p.doc]/c.avg))
		}
	}
	// Ranking key: (-score, name). Positive scores first, then zero scores in
	// name order, which byName already provides.
	sort.Slice(hit, func(i, j int) bool {
		a, b := hit[i], hit[j]
		if scores[a] != scores[b] {
			return scores[a] > scores[b]
		}
		return c.names[a] < c.names[b]
	})
	top := make([]int32, 0, opt.K)
	for _, d := range hit {
		if len(top) == opt.K {
			break
		}
		if scores[d] > 0 {
			top = append(top, d)
		}
	}
	for _, d := range c.byName {
		if len(top) == opt.K {
			break
		}
		if scores[d] == 0 {
			top = append(top, d)
		}
	}
	core := make(map[string]struct{}, len(opt.Core))
	for _, name := range opt.Core {
		core[name] = struct{}{}
	}
	kept := make([]string, 0, len(core)+opt.K)
	for name := range core {
		if _, ok := c.index[name]; ok {
			kept = append(kept, name)
		}
	}
	sort.Strings(kept)
	for _, d := range top {
		if _, ok := core[c.names[d]]; !ok {
			kept = append(kept, c.names[d])
		}
	}
	return kept
}

// toolTokens mirrors _words(" ".join([name, description, json.dumps(parameters)])).
func toolTokens(t protocol.Tool) ([]string, bool) {
	params := "{}"
	if len(t.Parameters) > 0 {
		p, err := pyDumps(t.Parameters)
		if err != nil {
			return nil, false
		}
		params = p
	}
	return pyWords(t.Name + " " + t.Description + " " + params), true
}

// pyWords mirrors re.findall(r"[a-z0-9]+", s.lower()). Only three Unicode
// case mappings produce ASCII letters: A-Z, U+212A KELVIN SIGN -> "k", and
// U+0130 -> "i" + U+0307 (Python applies the SpecialCasing full mapping, so
// the combining dot ends the token).
func pyWords(s string) []string {
	var out []string
	cur := make([]byte, 0, 32)
	flush := func() {
		if len(cur) > 0 {
			out = append(out, string(cur))
			cur = cur[:0]
		}
	}
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			cur = append(cur, byte(r))
		case r >= 'A' && r <= 'Z':
			cur = append(cur, byte(r+'a'-'A'))
		case r == 0x212A:
			cur = append(cur, 'k')
		case r == 0x130:
			cur = append(cur, 'i')
			flush()
		default:
			flush()
		}
	}
	flush()
	return out
}
