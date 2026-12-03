package model

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

type templateCaseFile struct {
	Model string `json:"model"`
	Cases []struct {
		Name  string `json:"name"`
		Tools []struct {
			Type     string `json:"type"`
			Function struct {
				Name        string          `json:"name"`
				Description string          `json:"description"`
				Parameters  json.RawMessage `json:"parameters"`
				Strict      bool            `json:"strict"`
			} `json:"function"`
		} `json:"tools"`
		Messages []struct {
			Role      string  `json:"role"`
			Content   *string `json:"content"`
			ToolCalls []struct {
				Function struct {
					Name      string          `json:"name"`
					Arguments json.RawMessage `json:"arguments"`
				} `json:"function"`
			} `json:"tool_calls"`
		} `json:"messages"`
		AddGenerationPrompt bool   `json:"add_generation_prompt"`
		Expected            string `json:"expected"`
		Error               string `json:"error"`
	} `json:"cases"`
}

func loadTemplateCases(t *testing.T) templateCaseFile {
	t.Helper()
	path := filepath.Join("..", "..", "tests", "fixtures", "template", "cases.json")
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read template fixtures: %v", err)
	}
	var f templateCaseFile
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	return f
}

// TestTemplateEquivalence compares the gateway-owned Qwen2.5 renderer with
// transformers' apply_chat_template byte-for-byte. The expected strings were
// produced by tools/reference/template_equiv.py.
func TestTemplateEquivalence(t *testing.T) {
	f := loadTemplateCases(t)
	reg, err := LoadRegistry(filepath.Join("..", "..", "profiles", "models"))
	if err != nil {
		t.Fatal(err)
	}
	p, ok := reg.Get("qwen2.5-0.5b-instruct")
	if !ok {
		t.Fatal("profile not found")
	}
	rend, err := NewRenderer(p)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range f.Cases {
		if c.Error != "" {
			continue
		}
		msgs := make([]ChatMessage, 0, len(c.Messages))
		for _, m := range c.Messages {
			cm := ChatMessage{Role: m.Role}
			if m.Content != nil {
				cm.Content = *m.Content
			}
			for _, tc := range m.ToolCalls {
				cm.ToolCalls = append(cm.ToolCalls, RenderedToolCall{Name: tc.Function.Name, Arguments: tc.Function.Arguments})
			}
			msgs = append(msgs, cm)
		}
		tools := make([]ToolSpec, 0, len(c.Tools))
		for _, tl := range c.Tools {
			tools = append(tools, ToolSpec{
				Name: tl.Function.Name, Description: tl.Function.Description,
				Parameters: tl.Function.Parameters, Strict: tl.Function.Strict,
			})
		}
		got, err := rend.RenderRequest(msgs, tools, c.AddGenerationPrompt)
		if err != nil {
			t.Fatalf("%s: %v", c.Name, err)
		}
		if got != c.Expected {
			t.Fatalf("%s: rendered bytes differ\n--- got ---\n%q\n--- want ---\n%q", c.Name, got, c.Expected)
		}
	}
}

func TestProfileDigest(t *testing.T) {
	reg, err := LoadRegistry(filepath.Join("..", "..", "profiles", "models"))
	if err != nil {
		t.Fatal(err)
	}
	p, _ := reg.Get("qwen2.5-0.5b-instruct")
	if p.ChatTemplateSHA == "" {
		t.Fatal("missing template digest")
	}
	if err := p.VerifyTemplate(); err != nil {
		t.Fatal(err)
	}
}

func TestPyFloat(t *testing.T) {
	cases := map[float64]string{
		0: "0.0", 1.5: "1.5", 1e10: "10000000000.0", 1e15: "1000000000000000.0",
		1e16: "1e+16", 0.0001: "0.0001", 0.00001: "1e-05", -2.5: "-2.5", 123456.789: "123456.789",
	}
	for in, want := range cases {
		if got := pyFloat(in); got != want {
			t.Errorf("pyFloat(%v)=%q want %q", in, got, want)
		}
	}
}
