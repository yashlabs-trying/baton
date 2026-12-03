// Command seldiff runs differential cases produced by pyref.py through the
// production Go tool-catalog policy and prints its model-facing decisions.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"

	"github.com/yashlabs-opensource/baton/internal/protocol"
	"github.com/yashlabs-opensource/baton/internal/toolselect"
)

type caseTool struct {
	Name        string  `json:"name"`
	Description *string `json:"description"`
	Parameters  *string `json:"parameters"`
}

type diffCase struct {
	ID       int        `json:"id"`
	Tools    []caseTool `json:"tools"`
	Query    string     `json:"query"`
	Followup string     `json:"followup"`
	Calls    []string   `json:"calls"`
	K        int        `json:"k"`
	Core     []string   `json:"core"`
	MinTools int        `json:"min_tools"`
}

type result struct {
	ID       int      `json:"id"`
	Turn1    []string `json:"turn1"`
	Turn2    []string `json:"turn2"`
	Kept     []string `json:"kept"`
	Applied1 bool     `json:"applied1"`
	Reason1  string   `json:"reason1"`
	Reason2  string   `json:"reason2"`
}

func text(s string) []protocol.ContentBlock {
	return []protocol.ContentBlock{{Type: protocol.ContentText, Text: s}}
}

func facing(tools []protocol.Tool, d toolselect.Decision) []string {
	src := tools
	if d.Applied {
		src = d.Selected
	}
	out := make([]string, len(src))
	for i, t := range src {
		out[i] = t.Name
	}
	return out
}

func main() {
	in := bufio.NewScanner(os.Stdin)
	in.Buffer(make([]byte, 64<<20), 64<<20)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()
	for in.Scan() {
		var c diffCase
		if err := json.Unmarshal(in.Bytes(), &c); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		tools := make([]protocol.Tool, len(c.Tools))
		for i, t := range c.Tools {
			tools[i].Name = t.Name
			if t.Description != nil {
				tools[i].Description = *t.Description
			}
			if t.Parameters != nil {
				tools[i].Parameters = json.RawMessage(*t.Parameters)
			}
		}
		opt := toolselect.Options{MinTools: c.MinTools, K: c.K, Core: c.Core}
		ir := &protocol.Request{Tools: tools, Messages: []protocol.Message{
			{Role: protocol.RoleSystem, Content: text("sys")},
			{Role: protocol.RoleUser, Content: text(c.Query)},
		}}
		d1 := toolselect.Plan(ir, opt)
		calls := make([]protocol.ToolCall, len(c.Calls))
		for j, n := range c.Calls {
			calls[j] = protocol.ToolCall{ID: fmt.Sprintf("c%d", j), Name: n, Arguments: json.RawMessage(`{}`)}
		}
		ir.Messages = append(ir.Messages, protocol.Message{Role: protocol.RoleAssistant, ToolCalls: calls})
		for j := range c.Calls {
			ir.Messages = append(ir.Messages, protocol.Message{Role: protocol.RoleTool, ToolCallID: fmt.Sprintf("c%d", j), Content: text("ok")})
		}
		ir.Messages = append(ir.Messages, protocol.Message{Role: protocol.RoleUser, Content: text(c.Followup)})
		d2 := toolselect.Plan(ir, opt)
		b, _ := json.Marshal(result{ID: c.ID, Turn1: facing(tools, d1), Turn2: facing(tools, d2), Kept: d1.Kept,
			Applied1: d1.Applied, Reason1: d1.Reason, Reason2: d2.Reason})
		out.Write(b)
		out.WriteByte('\n')
	}
	if err := in.Err(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}
