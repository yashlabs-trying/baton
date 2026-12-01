package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/yashlabs-opensource/baton/internal/compat"
)

func fixtureFamily(p compat.Protocol) string {
	switch p {
	case compat.ProtoOpenAIChat:
		return "openai"
	case compat.ProtoOpenAIResponses:
		return "responses"
	case compat.ProtoAnthropicMessages:
		return "anthropic"
	case compat.ProtoGeminiGenerateContent:
		return "gemini"
	case compat.ProtoBedrockConverse:
		return "bedrock"
	case compat.ProtoCohereV2Chat:
		return "cohere_v2"
	case compat.ProtoOllamaChat:
		return "ollama"
	}
	return ""
}

func serveMock(cat *compat.Catalog, state *mockState, w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/"), "/")
	if len(parts) < 2 {
		http.Error(w, "bad mock path", http.StatusNotFound)
		return
	}
	name, sc := parts[0], parts[1]
	p, ok := cat.Registry.Get(name)
	if !ok {
		http.Error(w, "unknown provider", http.StatusNotFound)
		return
	}
	key := name + "|" + sc
	raw, _ := io.ReadAll(io.LimitReader(r.Body, 32<<20))
	var body map[string]any
	if err := json.Unmarshal(raw, &body); err != nil {
		state.add(key, "request body is not a JSON object: "+err.Error())
	}
	state.add(key, checkContract(p, sc, body, r.Header, r.URL.Path, r.URL.RawQuery, raw)...)

	if sc == "error" {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Retry-After", "1")
		w.WriteHeader(http.StatusTooManyRequests)
		io.WriteString(w, `{"error":{"message":"synthetic rate limit","type":"rate_limit_exceeded","code":"rate_limit"}}`)
		return
	}

	family := fixtureFamily(p.Protocol)
	kind := "text"
	if sc == "tools" || sc == "multiturn" || sc == "stream_tools" {
		kind = "tool"
	}
	mode := "json"
	stream := strings.HasPrefix(sc, "stream")
	if stream {
		mode = "stream"
	}
	data, err := os.ReadFile(filepath.Join(fixturesDir, fmt.Sprintf("%s_%s_%s.bin", family, kind, mode)))
	if err != nil {
		state.add(key, "fixture missing: "+err.Error())
		http.Error(w, "fixture missing", http.StatusInternalServerError)
		return
	}
	switch {
	case p.Protocol == compat.ProtoBedrockConverse:
		w.Header().Set("Content-Type", "application/vnd.amazon.eventstream")
	case stream:
		w.Header().Set("Content-Type", "text/event-stream")
	default:
		w.Header().Set("Content-Type", "application/json")
	}
	_, _ = w.Write(data)
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}
}

func checkContract(p *compat.Provider, sc string, body map[string]any, h http.Header, path, query string, raw []byte) []string {
	var fails []string
	add := func(cond bool, msg string) {
		if !cond {
			fails = append(fails, msg)
		}
	}
	stream := strings.HasPrefix(sc, "stream")
	tools := sc == "tools" || sc == "multiturn" || sc == "stream_tools"
	structured := sc == "structured"

	// Credentials must never appear in a request body.
	add(!bytes.Contains(raw, []byte("sk-SENTINEL-KEY")), "api key leaked into body")
	add(!bytes.Contains(raw, []byte("wJalrXUtnFEMI")), "AWS secret leaked into body")

	// Authentication contract.
	switch p.Auth.Kind {
	case compat.AuthBearer:
		add(h.Get("Authorization") == "Bearer sk-SENTINEL-KEY", "missing bearer auth")
	case compat.AuthAzureKey:
		add(h.Get("api-key") == "sk-SENTINEL-KEY", "missing api-key header")
	case compat.AuthHeader:
		want := strings.ReplaceAll(p.Auth.Template, "{api_key}", "sk-SENTINEL-KEY")
		add(h.Get(p.Auth.Header) == want, "missing custom auth header "+p.Auth.Header)
	case compat.AuthSigV4:
		add(strings.HasPrefix(h.Get("Authorization"), "AWS4-HMAC-SHA256 "), "missing SigV4 authorization")
	}

	switch p.Protocol {
	case compat.ProtoOpenAIResponses:
		add(strings.HasSuffix(path, "/responses"), "wrong Responses path "+path)
		add(body["input"] != nil, "missing Responses input")
		if tools {
			tv, _ := body["tools"].([]any)
			add(len(tv) > 0, "tools lost")
		}
		if structured {
			add(body["text"] != nil, "structured text dropped")
		}
		if stream {
			add(body["stream"] == true, "stream flag not set")
		}
	case compat.ProtoOpenAIChat:
		add(body["model"] == "bench-model", fmt.Sprintf("model=%v want bench-model", body["model"]))
		msgs, _ := body["messages"].([]any)
		add(len(msgs) > 0, "missing messages")
		if tools {
			tv, _ := body["tools"].([]any)
			add(len(tv) > 0, "tools scenario lost tools")
		}
		if structured {
			add(body["response_format"] != nil, "structured response_format dropped")
		}
		if stream {
			add(body["stream"] == true, "stream flag not set")
		}
		if !hasDrop(p, "temperature") {
			add(body["temperature"] != nil, "temperature dropped")
		}
		if !hasDrop(p, "max_tokens") && !hasDrop(p, "max_completion_tokens") {
			add(body["max_tokens"] != nil || body["max_completion_tokens"] != nil, "max_tokens dropped")
		}

	case compat.ProtoAnthropicMessages:
		add(strings.HasSuffix(path, "/v1/messages"), "wrong Anthropic path "+path)
		add(h.Get("anthropic-version") != "", "missing anthropic-version")
		add(body["max_tokens"] != nil, "Anthropic max_tokens is required")
		msgs, _ := body["messages"].([]any)
		add(len(msgs) > 0, "missing Anthropic messages")
		if tools {
			tv, _ := body["tools"].([]any)
			add(len(tv) > 0, "tools lost")
			if len(tv) > 0 {
				m, _ := tv[0].(map[string]any)
				add(m["input_schema"] != nil, "Anthropic tool missing input_schema")
			}
		}
		if stream {
			add(body["stream"] == true, "stream flag not set")
		}

	case compat.ProtoGeminiGenerateContent:
		add(strings.Contains(path, ":generateContent") || strings.Contains(path, ":streamGenerateContent"), "wrong Gemini path "+path)
		add(body["contents"] != nil, "missing contents")
		if tools {
			tv, _ := body["tools"].([]any)
			add(len(tv) > 0, "tools lost")
			if len(tv) > 0 {
				m, _ := tv[0].(map[string]any)
				add(m["function_declarations"] != nil || m["functionDeclarations"] != nil, "Gemini tool missing function declarations")
			}
		}
		if structured {
			gc, _ := body["generationConfig"].(map[string]any)
			add(gc["response_mime_type"] == "application/json", "Gemini structured mime type missing")
			add(gc["response_schema"] != nil, "Gemini response_schema dropped")
		}
		if stream {
			add(strings.Contains(query, "alt=sse"), "Gemini stream missing alt=sse")
		}

	case compat.ProtoBedrockConverse:
		add(strings.Contains(path, "/converse"), "wrong Bedrock path "+path)
		add(body["messages"] != nil, "missing Bedrock messages")
		add(body["inferenceConfig"] != nil, "missing inferenceConfig")
		if tools {
			tc, _ := body["toolConfig"].(map[string]any)
			add(tc["tools"] != nil, "Bedrock toolConfig missing tools")
		}
		if stream {
			add(strings.Contains(path, "converse-stream"), "stream did not use converse-stream")
		}

	case compat.ProtoCohereV2Chat:
		add(strings.HasSuffix(path, "/v2/chat"), "wrong Cohere path "+path)
		add(body["messages"] != nil, "missing Cohere messages")
		if tools {
			tv, _ := body["tools"].([]any)
			add(len(tv) > 0, "tools lost")
		}
		if structured {
			add(body["response_format"] != nil, "Cohere response_format dropped")
		}
		if stream {
			add(body["stream"] == true, "stream flag not set")
		}

	case compat.ProtoOllamaChat:
		add(strings.HasSuffix(path, "/api/chat"), "wrong Ollama path "+path)
		add(body["messages"] != nil, "missing Ollama messages")
		if tools {
			tv, _ := body["tools"].([]any)
			add(len(tv) > 0, "tools lost")
		}
		if structured {
			add(body["format"] != nil, "Ollama structured format dropped")
		}
		if stream {
			add(body["stream"] == true, "stream flag not set")
		}
	}
	return fails
}

func hasDrop(p *compat.Provider, name string) bool {
	for _, d := range p.DropParams {
		if d == name {
			return true
		}
	}
	return false
}
