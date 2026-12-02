package parser

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func benchFixtures(b *testing.B) []string {
	b.Helper()
	path := filepath.Join("..", "..", "tests", "fixtures", "parser", "generated.jsonl")
	f, err := os.Open(path)
	if err != nil {
		b.Fatal(err)
	}
	defer f.Close()
	var raws []string
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 1<<20), 16<<20)
	for sc.Scan() {
		var fx struct {
			Raw string `json:"raw"`
		}
		if err := json.Unmarshal(sc.Bytes(), &fx); err != nil {
			b.Fatal(err)
		}
		raws = append(raws, fx.Raw)
	}
	return raws
}

func parseForBench(raw string, chunk int) (int, int) {
	p := NewHermesParser(Limits{})
	calls := 0
	bytesIn := 0
	emit := func(ev ToolEvent) error {
		if ev.Kind == ToolEnd {
			calls++
		}
		return nil
	}
	bb := []byte(raw)
	bytesIn = len(bb)
	for i := 0; i < len(bb); i += chunk {
		end := i + chunk
		if end > len(bb) {
			end = len(bb)
		}
		if err := p.Write(bb[i:end], emit); err != nil {
			break
		}
	}
	_ = p.Finish(emit)
	return calls, bytesIn
}

func BenchmarkHermesWhole(b *testing.B) {
	raws := benchFixtures(b)
	var total int
	for _, r := range raws {
		total += len(r)
	}
	b.SetBytes(int64(total))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, r := range raws {
			parseForBench(r, len(r)+1)
		}
	}
}

func BenchmarkHermesByteByByte(b *testing.B) {
	raws := benchFixtures(b)
	var total int
	for _, r := range raws {
		total += len(r)
	}
	b.SetBytes(int64(total))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, r := range raws {
			parseForBench(r, 1)
		}
	}
}
