package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/yashlabs-opensource/baton/internal/parser"
)

type fixtureIn struct {
	ID   string `json:"id"`
	Kind string `json:"kind"`
	Raw  string `json:"raw"`
}

type callOut struct {
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments"`
	Complete  bool            `json:"complete"`
	ErrorCode string          `json:"error_code,omitempty"`
	Index     int             `json:"index"`
	ArgsStart int64           `json:"-"`
}

type parseOut struct {
	ID     string    `json:"id"`
	Kind   string    `json:"kind"`
	Text   string    `json:"text"`
	Calls  []callOut `json:"calls"`
	Errors []string  `json:"errors,omitempty"`
	Chunk  int       `json:"chunk"`
	Micros int64     `json:"micros"`
}

// parseCommand is a development/test tool used by the differential harness.
func parseCommand(args []string) error {
	fs := flag.NewFlagSet("parse", flag.ContinueOnError)
	fixtures := fs.String("fixtures", "tests/fixtures/parser/generated.jsonl", "fixture JSONL")
	out := fs.String("out", "", "output JSONL (default stdout)")
	chunk := fs.Int("chunk", 0, "chunk size (0 = whole input)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	in, err := os.Open(*fixtures)
	if err != nil {
		return err
	}
	defer in.Close()
	var w *os.File
	if *out != "" {
		w, err = os.Create(*out)
		if err != nil {
			return err
		}
		defer w.Close()
	} else {
		w = os.Stdout
	}
	enc := json.NewEncoder(w)
	sc := bufio.NewScanner(in)
	sc.Buffer(make([]byte, 0, 1<<20), 64<<20)
	for sc.Scan() {
		if len(sc.Bytes()) == 0 {
			continue
		}
		var fx fixtureIn
		if err := json.Unmarshal(sc.Bytes(), &fx); err != nil {
			return err
		}
		start := time.Now()
		res := parseFixture(fx.Raw, *chunk)
		res.ID, res.Kind, res.Chunk = fx.ID, fx.Kind, *chunk
		res.Micros = time.Since(start).Microseconds()
		if err := enc.Encode(res); err != nil {
			return err
		}
	}
	if err := sc.Err(); err != nil {
		return err
	}
	if *out != "" {
		fmt.Fprintf(os.Stderr, "wrote %s\n", *out)
	}
	return nil
}

func parseFixture(raw string, chunk int) parseOut {
	res := parseOut{}
	p := parser.NewHermesParser(parser.Limits{})
	emit := func(ev parser.ToolEvent) error {
		switch ev.Kind {
		case parser.TextDelta:
			res.Text += ev.Text
		case parser.ToolEnd:
			c := callOut{Name: ev.Name, Arguments: ev.Arguments, Complete: ev.Complete, Index: ev.Index}
			if ev.ParseError != nil {
				c.ErrorCode = ev.ParseError.Code
			}
			if c.Arguments == nil {
				c.Arguments = json.RawMessage("null")
			}
			res.Calls = append(res.Calls, c)
		}
		return nil
	}
	if chunk <= 0 {
		chunk = len(raw)
	}
	if chunk == 0 {
		chunk = 1
	}
	b := []byte(raw)
	for i := 0; i < len(b); i += chunk {
		end := i + chunk
		if end > len(b) {
			end = len(b)
		}
		if err := p.Write(b[i:end], emit); err != nil {
			res.Errors = append(res.Errors, err.Error())
			break
		}
	}
	if err := p.Finish(emit); err != nil {
		res.Errors = append(res.Errors, err.Error())
	}
	if res.Calls == nil {
		res.Calls = []callOut{}
	}
	return res
}
