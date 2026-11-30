// Package telemetry provides dependency-free Prometheus exposition, lightweight
// W3C trace-context propagation, and optional OTLP/HTTP JSON span export.
package telemetry

import (
	"bufio"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// Labels is a small label set. Keys are sorted on render.
type Labels map[string]string

func (l Labels) key(name string) string {
	if len(l) == 0 {
		return name
	}
	keys := make([]string, 0, len(l))
	for k := range l {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	b.WriteString(name)
	b.WriteByte('{')
	for i, k := range keys {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(k)
		b.WriteString("=\"")
		b.WriteString(escapeLabel(l[k]))
		b.WriteByte('"')
	}
	b.WriteByte('}')
	return b.String()
}

func escapeLabel(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, "\n", `\n`)
	s = strings.ReplaceAll(s, `"`, `\"`)
	return s
}

type histogram struct {
	buckets []float64
	counts  []uint64
	sum     float64
	count   uint64
}

// Metrics is a concurrency-safe metric registry.
type Metrics struct {
	mu       sync.Mutex
	counters map[string]float64
	gauges   map[string]float64
	hists    map[string]*histogram
	help     map[string]string
}

func NewMetrics() *Metrics {
	return &Metrics{
		counters: map[string]float64{},
		gauges:   map[string]float64{},
		hists:    map[string]*histogram{},
		help:     map[string]string{},
	}
}

// Value returns a counter or gauge value for assertions and admin views.
func (m *Metrics) Value(name string, l Labels) float64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	if l == nil {
		return m.counters[name]
	}
	return m.counters[l.key(name)]
}

func (m *Metrics) Describe(name, help string) {
	m.mu.Lock()
	m.help[name] = help
	m.mu.Unlock()
}

func (m *Metrics) Inc(name string, l Labels) { m.Add(name, 1, l) }

func (m *Metrics) Add(name string, v float64, l Labels) {
	m.mu.Lock()
	m.counters[l.key(name)] += v
	m.mu.Unlock()
}

func (m *Metrics) SetGauge(name string, v float64, l Labels) {
	m.mu.Lock()
	m.gauges[l.key(name)] = v
	m.mu.Unlock()
}

var defaultBuckets = []float64{0.5, 1, 2, 5, 10, 25, 50, 100, 250, 500, 1000, 2500, 5000, 10000, 30000, 60000, 120000}

// Gauge returns the current gauge value for assertions and admin views.
func (m *Metrics) Gauge(name string, l Labels) float64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.gauges[l.key(name)]
}

// Histogram returns (count, sum) for a histogram series.
func (m *Metrics) Histogram(name string, l Labels) (uint64, float64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	h := m.hists[l.key(name)]
	if h == nil {
		return 0, 0
	}
	return h.count, h.sum
}

func (m *Metrics) Observe(name string, v float64, l Labels) {
	key := l.key(name)
	m.mu.Lock()
	h := m.hists[key]
	if h == nil {
		h = &histogram{buckets: defaultBuckets, counts: make([]uint64, len(defaultBuckets))}
		m.hists[key] = h
	}
	for i, b := range h.buckets {
		if v <= b {
			h.counts[i]++
		}
	}
	h.sum += v
	h.count++
	m.mu.Unlock()
}

// Write renders Prometheus text exposition format 0.0.4.
func (m *Metrics) Write(w io.Writer) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	bw := bufio.NewWriter(w)
	// counters
	names := map[string]struct{}{}
	for k := range m.counters {
		names[baseName(k)] = struct{}{}
	}
	for k := range m.gauges {
		names[baseName(k)] = struct{}{}
	}
	for k := range m.hists {
		names[baseName(k)] = struct{}{}
	}
	sorted := make([]string, 0, len(names))
	for n := range names {
		sorted = append(sorted, n)
	}
	sort.Strings(sorted)
	written := map[string]bool{}
	for _, n := range sorted {
		if written[n] {
			continue
		}
		written[n] = true
		if h, ok := m.help[n]; ok && h != "" {
			fmt.Fprintf(bw, "# HELP %s %s\n", n, h)
		}
	}
	for k, v := range m.counters {
		fmt.Fprintf(bw, "%s %s\n", k, formatFloat(v))
	}
	for k, v := range m.gauges {
		fmt.Fprintf(bw, "%s %s\n", k, formatFloat(v))
	}
	hkeys := make([]string, 0, len(m.hists))
	for k := range m.hists {
		hkeys = append(hkeys, k)
	}
	sort.Strings(hkeys)
	for _, k := range hkeys {
		h := m.hists[k]
		base := baseName(k)
		labels := labelPart(k)
		for i, b := range h.buckets {
			fmt.Fprintf(bw, "%s_bucket%s %d\n", base, mergeLabel(labels, "le", formatFloat(b)), h.counts[i])
		}
		fmt.Fprintf(bw, "%s_bucket%s %d\n", base, mergeLabel(labels, "le", "+Inf"), h.count)
		fmt.Fprintf(bw, "%s_sum%s %s\n", base, labels, formatFloat(h.sum))
		fmt.Fprintf(bw, "%s_count%s %d\n", base, labels, h.count)
	}
	return bw.Flush()
}

func baseName(key string) string {
	if i := strings.IndexByte(key, '{'); i >= 0 {
		return key[:i]
	}
	return key
}

func labelPart(key string) string {
	if i := strings.IndexByte(key, '{'); i >= 0 {
		return key[i:]
	}
	return ""
}

func mergeLabel(labels, k, v string) string {
	if labels == "" {
		return "{" + k + "=\"" + v + "\"}"
	}
	return labels[:len(labels)-1] + "," + k + "=\"" + v + "\"}"
}

func formatFloat(v float64) string {
	return strconv.FormatFloat(v, 'g', -1, 64)
}

// Handler exposes metrics at /metrics.
func (m *Metrics) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		_ = m.Write(w)
	})
}
