package protocol

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// OpenAI Responses wire types (minimum supported surface).
type ResponsesRequest struct {
	Model              string          `json:"model"`
	Input              json.RawMessage `json:"input"`
	Instructions       string          `json:"instructions,omitempty"`
	Tools              []ResponsesTool `json:"tools,omitempty"`
	ToolChoice         json.RawMessage `json:"tool_choice,omitempty"`
	ParallelToolCalls  *bool           `json:"parallel_tool_calls,omitempty"`
	MaxOutputTokens    *int            `json:"max_output_tokens,omitempty"`
	Temperature        *float64        `json:"temperature,omitempty"`
	TopP               *float64        `json:"top_p,omitempty"`
	Stream             bool            `json:"stream,omitempty"`
	PreviousResponseID string          `json:"previous_response_id,omitempty"`
	Store              *bool           `json:"store,omitempty"`
	Include            []string        `json:"include,omitempty"`
	Reasoning          json.RawMessage `json:"reasoning,omitempty"`
	Text               *ResponsesText  `json:"text,omitempty"`
	Truncation         string          `json:"truncation,omitempty"`
	Metadata           map[string]any  `json:"metadata,omitempty"`
	PromptCacheKey     string          `json:"prompt_cache_key,omitempty"`
	User               string          `json:"user,omitempty"`
}

type ResponsesText struct {
	Format *ResponsesTextFormat `json:"format,omitempty"`
}

type ResponsesTextFormat struct {
	Type        string          `json:"type"`
	Name        string          `json:"name,omitempty"`
	Description string          `json:"description,omitempty"`
	Schema      json.RawMessage `json:"schema,omitempty"`
	Strict      bool            `json:"strict,omitempty"`
}

type ResponsesTool struct {
	Type        string          `json:"type"`
	Name        string          `json:"name,omitempty"`
	Description string          `json:"description,omitempty"`
	Parameters  json.RawMessage `json:"parameters,omitempty"`
	Strict      bool            `json:"strict,omitempty"`
	Function    *struct {
		Name        string          `json:"name"`
		Description string          `json:"description"`
		Parameters  json.RawMessage `json:"parameters"`
		Strict      bool            `json:"strict"`
	} `json:"function,omitempty"`
}

func DecodeResponsesRequest(body []byte) (*ResponsesRequest, error) {
	dec := json.NewDecoder(strings.NewReader(string(body)))
	dec.DisallowUnknownFields()
	var r ResponsesRequest
	if err := dec.Decode(&r); err != nil {
		return nil, fmt.Errorf("invalid Responses request: %w", err)
	}
	if r.Model == "" || len(r.Input) == 0 {
		return nil, fmt.Errorf("model and input are required")
	}
	return &r, nil
}

func (r *ResponsesRequest) ToAgentIR() (*Request, error) {
	if r.PreviousResponseID != "" {
		return nil, &CapabilityError{Feature: "responses.previous_response_id", Detail: "stateful responses are not supported"}
	}
	if r.Store != nil && *r.Store {
		return nil, &CapabilityError{Feature: "responses.store", Detail: "server-side response storage is not supported"}
	}
	if len(r.Include) > 0 {
		return nil, &CapabilityError{Feature: "responses.include", Detail: strings.Join(r.Include, ",")}
	}
	if len(r.Reasoning) > 0 && string(r.Reasoning) != "null" && string(r.Reasoning) != "{}" {
		return nil, &CapabilityError{Feature: "responses.reasoning", Detail: "reasoning configuration is not supported"}
	}
	if r.Truncation != "" && r.Truncation != "disabled" {
		return nil, &CapabilityError{Feature: "responses.truncation", Detail: r.Truncation}
	}
	out := &Request{
		Protocol: ProtocolOpenAIResponses, Model: r.Model, Stream: r.Stream,
		Sampling: Sampling{MaxTokens: r.MaxOutputTokens, Temperature: r.Temperature, TopP: r.TopP},
	}
	if r.Instructions != "" {
		out.Messages = append(out.Messages, Message{Role: RoleSystem, Content: []ContentBlock{{Type: ContentText, Text: r.Instructions}}})
	}
	msgs, err := responsesInputToIR(r.Input)
	if err != nil {
		return nil, err
	}
	out.Messages = append(out.Messages, msgs...)
	for i, t := range r.Tools {
		name, desc, params, strict := t.Name, t.Description, t.Parameters, t.Strict
		if t.Function != nil {
			name, desc, params, strict = t.Function.Name, t.Function.Description, t.Function.Parameters, t.Function.Strict
		}
		if t.Type != "" && t.Type != "function" {
			return nil, &CapabilityError{Feature: "responses.tool.type", Detail: t.Type}
		}
		if name == "" {
			return nil, fmt.Errorf("tools[%d].name is required", i)
		}
		if len(params) == 0 {
			params = json.RawMessage(`{"type":"object","properties":{}}`)
		}
		out.Tools = append(out.Tools, Tool{Name: name, Description: desc, Parameters: params, Strict: strict})
	}
	if len(r.ToolChoice) > 0 {
		tc, err := responsesToolChoice(r.ToolChoice)
		if err != nil {
			return nil, err
		}
		out.ToolChoice = tc
	}
	if out.ToolChoice == nil && len(out.Tools) > 0 {
		out.ToolChoice = &ToolChoice{Mode: ToolChoiceAuto}
	}
	out.ParallelToolCalls = r.ParallelToolCalls
	if r.Text != nil && r.Text.Format != nil {
		f := r.Text.Format
		switch f.Type {
		case "text", "":
		case "json_schema":
			if len(f.Schema) == 0 {
				return nil, fmt.Errorf("text.format.schema is required")
			}
			out.ResponseFormat = &ResponseFormat{Mode: ResponseFormatJSONSchema, Name: f.Name, Description: f.Description, Schema: f.Schema, Strict: f.Strict}
		default:
			return nil, &CapabilityError{Feature: "responses.text.format", Detail: f.Type}
		}
	}
	if r.User != "" {
		if out.Metadata == nil {
			out.Metadata = map[string]string{}
		}
		out.Metadata["openai_user"] = r.User
	}
	return out, nil
}

func responsesInputToIR(raw json.RawMessage) ([]Message, error) {
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		return []Message{{Role: RoleUser, Content: []ContentBlock{{Type: ContentText, Text: s}}}}, nil
	}
	var items []struct {
		Type      string          `json:"type"`
		Role      string          `json:"role"`
		Content   json.RawMessage `json:"content"`
		CallID    string          `json:"call_id"`
		Name      string          `json:"name"`
		Arguments string          `json:"arguments"`
		Output    json.RawMessage `json:"output"`
	}
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, fmt.Errorf("input must be a string or item array: %w", err)
	}
	var out []Message
	for i, it := range items {
		switch it.Type {
		case "message", "":
			role := Role(it.Role)
			if role == "" {
				role = RoleUser
			}
			if role != RoleUser && role != RoleAssistant && role != RoleSystem && role != RoleDeveloper {
				return nil, fmt.Errorf("input[%d]: unsupported role %q", i, it.Role)
			}
			blocks, err := responsesContent(it.Content)
			if err != nil {
				return nil, fmt.Errorf("input[%d]: %w", i, err)
			}
			out = append(out, Message{Role: role, Content: blocks})
		case "function_call":
			if it.CallID == "" || it.Name == "" {
				return nil, fmt.Errorf("input[%d]: function_call requires call_id and name", i)
			}
			args := strings.TrimSpace(it.Arguments)
			if args == "" {
				args = "{}"
			}
			if !json.Valid([]byte(args)) {
				return nil, fmt.Errorf("input[%d]: function_call arguments are not valid JSON", i)
			}
			out = append(out, Message{Role: RoleAssistant, ToolCalls: []ToolCall{{ID: it.CallID, Name: it.Name, Arguments: json.RawMessage(args)}}})
		case "function_call_output":
			if it.CallID == "" {
				return nil, fmt.Errorf("input[%d]: function_call_output requires call_id", i)
			}
			var text string
			if len(it.Output) > 0 {
				if it.Output[0] == '"' {
					_ = json.Unmarshal(it.Output, &text)
				} else {
					text = string(it.Output)
				}
			}
			out = append(out, Message{Role: RoleTool, ToolCallID: it.CallID, Content: []ContentBlock{{Type: ContentText, Text: text}}})
		case "reasoning", "item_reference":
			return nil, &CapabilityError{Feature: "responses.item", Detail: it.Type}
		default:
			return nil, &CapabilityError{Feature: "responses.item.type", Detail: it.Type}
		}
	}
	return out, nil
}

func responsesContent(raw json.RawMessage) ([]ContentBlock, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return nil, nil
	}
	if raw[0] == '"' {
		var s string
		if err := json.Unmarshal(raw, &s); err != nil {
			return nil, err
		}
		return []ContentBlock{{Type: ContentText, Text: s}}, nil
	}
	var parts []struct {
		Type     string `json:"type"`
		Text     string `json:"text"`
		ImageURL string `json:"image_url"`
	}
	if err := json.Unmarshal(raw, &parts); err != nil {
		return nil, err
	}
	out := make([]ContentBlock, 0, len(parts))
	for _, p := range parts {
		switch p.Type {
		case "input_text", "output_text", "text":
			out = append(out, ContentBlock{Type: ContentText, Text: p.Text})
		case "input_image", "image_url":
			if p.ImageURL == "" {
				return nil, fmt.Errorf("image part requires image_url")
			}
			out = append(out, ContentBlock{Type: ContentImage, ImageURL: p.ImageURL})
		default:
			return nil, &CapabilityError{Feature: "responses.content.type", Detail: p.Type}
		}
	}
	return out, nil
}

func responsesToolChoice(raw json.RawMessage) (*ToolChoice, error) {
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		switch s {
		case "auto", "none", "required":
			return &ToolChoice{Mode: ToolChoiceMode(s)}, nil
		}
		return nil, &CapabilityError{Feature: "responses.tool_choice", Detail: s}
	}
	var obj struct {
		Type string `json:"type"`
		Name string `json:"name"`
	}
	if err := json.Unmarshal(raw, &obj); err != nil {
		return nil, err
	}
	if obj.Type != "function" || obj.Name == "" {
		return nil, &CapabilityError{Feature: "responses.tool_choice", Detail: string(raw)}
	}
	return &ToolChoice{Mode: ToolChoiceNamed, Name: obj.Name}, nil
}

type ResponsesResponse struct {
	ID        string            `json:"id"`
	Object    string            `json:"object"`
	CreatedAt int64             `json:"created_at"`
	Status    string            `json:"status"`
	Model     string            `json:"model"`
	Output    []ResponsesOutput `json:"output"`
	Usage     *ResponsesUsage   `json:"usage,omitempty"`
}

type ResponsesOutput struct {
	Type      string          `json:"type"`
	ID        string          `json:"id"`
	Status    string          `json:"status,omitempty"`
	Role      string          `json:"role,omitempty"`
	Content   []ResponsesPart `json:"content,omitempty"`
	CallID    string          `json:"call_id,omitempty"`
	Name      string          `json:"name,omitempty"`
	Arguments string          `json:"arguments,omitempty"`
}

type ResponsesPart struct {
	Type string `json:"type"`
	Text string `json:"text,omitempty"`
}

type ResponsesUsage struct {
	InputTokens  int `json:"input_tokens"`
	OutputTokens int `json:"output_tokens"`
	TotalTokens  int `json:"total_tokens"`
}

func AgentIRToResponses(resp *Response) *ResponsesResponse {
	now := resp.CreatedAt
	if now.IsZero() {
		now = time.Now()
	}
	out := &ResponsesResponse{
		ID: resp.ID, Object: "response", CreatedAt: now.Unix(), Status: "completed", Model: resp.Model,
		Usage: &ResponsesUsage{InputTokens: resp.Usage.PromptTokens, OutputTokens: resp.Usage.CompletionTokens, TotalTokens: resp.Usage.TotalTokens},
	}
	if out.Usage.TotalTokens == 0 {
		out.Usage.TotalTokens = out.Usage.InputTokens + out.Usage.OutputTokens
	}
	if t := resp.Message.Text(); t != "" {
		out.Output = append(out.Output, ResponsesOutput{
			Type: "message", ID: resp.ID + "_msg", Status: "completed", Role: "assistant",
			Content: []ResponsesPart{{Type: "output_text", Text: t}},
		})
	}
	for i, tc := range resp.Message.ToolCalls {
		out.Output = append(out.Output, ResponsesOutput{
			Type: "function_call", ID: resp.ID + "_fc" + fmt.Sprint(i), Status: "completed",
			CallID: tc.ID, Name: tc.Name, Arguments: string(tc.Arguments),
		})
	}
	return out
}

var _ = time.Now
