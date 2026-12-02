package compat

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"strings"
)

// AssembleStream folds OpenAI-format SSE bytes back into a single response.
// Baton uses it for logging/session capture; the conformance suite uses it to
// compare streams with LiteLLM's stream_chunk_builder output.
func AssembleStream(r io.Reader) (*ChatResponse, error) {
	out := &ChatResponse{Object: "chat.completion"}
	var content strings.Builder
	var reasoning strings.Builder
	hasContent := false
	type tc struct {
		id, name string
		args     strings.Builder
	}
	var tools []*tc
	finish := ""
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64<<10), 16<<20)
	for sc.Scan() {
		line := sc.Bytes()
		if !bytes.HasPrefix(line, []byte("data:")) {
			continue
		}
		d := bytes.TrimSpace(line[5:])
		if bytes.Equal(d, []byte("[DONE]")) {
			break
		}
		var ch ChatChunk
		if err := json.Unmarshal(d, &ch); err != nil {
			return nil, err
		}
		if out.ID == "" {
			out.ID = ch.ID
		}
		if ch.Model != "" {
			out.Model = ch.Model
		}
		if ch.Usage != nil {
			out.Usage = ch.Usage
		}
		for _, c := range ch.Choices {
			if c.Delta.Content != nil && *c.Delta.Content != "" {
				content.WriteString(*c.Delta.Content)
				hasContent = true
			}
			reasoning.WriteString(c.Delta.ReasoningContent)
			for _, t := range c.Delta.ToolCalls {
				for len(tools) <= t.Index {
					tools = append(tools, &tc{})
				}
				x := tools[t.Index]
				if t.ID != "" {
					x.id = t.ID
				}
				if t.Function.Name != "" {
					x.name = t.Function.Name
				}
				x.args.WriteString(t.Function.Arguments)
			}
			if c.FinishReason != nil {
				finish = *c.FinishReason
			}
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	msg := ResponseMessage{Role: "assistant", ReasoningContent: reasoning.String()}
	if hasContent {
		msg.Content = strPtr(content.String())
	}
	for _, t := range tools {
		msg.ToolCalls = append(msg.ToolCalls, ToolCall{ID: t.id, Type: "function", Function: FunctionCall{Name: t.name, Arguments: t.args.String()}})
	}
	out.Choices = []Choice{{Message: msg, FinishReason: finish}}
	return out, nil
}
