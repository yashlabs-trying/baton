package protocol

import "encoding/json"

// BuildOpenAIChatBody renders AgentIR as an OpenAI Chat Completions request.
// It is the single serialiser used by both the direct OpenAI backend and the
// universal provider backend; callers must not maintain a second copy.
//
// includeResponseFormat is false for backends/providers whose capability
// configuration says structured output is unavailable. It is never inferred
// from the client request.
func BuildOpenAIChatBody(r *Request, stream bool, model string, includeResponseFormat bool) ([]byte, error) {
	msgs, err := ToOpenAIMessages(r.Messages)
	if err != nil {
		return nil, err
	}
	body := map[string]any{"model": model, "messages": msgs}
	if len(r.Tools) > 0 {
		body["tools"] = r.OpenAITools()
		if tc := r.OpenAIToolChoiceJSON(); len(tc) > 0 {
			body["tool_choice"] = json.RawMessage(tc)
		}
		if r.ParallelToolCalls != nil {
			body["parallel_tool_calls"] = *r.ParallelToolCalls
		}
	}
	s := r.Sampling
	put := func(k string, v any) { body[k] = v }
	if s.Temperature != nil {
		put("temperature", *s.Temperature)
	}
	if s.TopP != nil {
		put("top_p", *s.TopP)
	}
	if s.TopK != nil {
		put("top_k", *s.TopK)
	}
	if s.MinP != nil {
		put("min_p", *s.MinP)
	}
	if s.MaxTokens != nil {
		put("max_tokens", *s.MaxTokens)
	}
	if s.MinTokens != nil {
		put("min_tokens", *s.MinTokens)
	}
	if len(s.Stop) > 0 {
		if len(s.Stop) == 1 {
			put("stop", s.Stop[0])
		} else {
			put("stop", s.Stop)
		}
	}
	if s.Seed != nil {
		put("seed", *s.Seed)
	}
	if s.PresencePenalty != nil {
		put("presence_penalty", *s.PresencePenalty)
	}
	if s.FrequencyPenalty != nil {
		put("frequency_penalty", *s.FrequencyPenalty)
	}
	if s.RepetitionPenalty != nil {
		put("repetition_penalty", *s.RepetitionPenalty)
	}
	if includeResponseFormat && r.ResponseFormat != nil {
		rf := map[string]any{}
		switch r.ResponseFormat.Mode {
		case ResponseFormatJSONObject:
			rf["type"] = "json_object"
		case ResponseFormatJSONSchema:
			inner := map[string]any{"name": r.ResponseFormat.Name, "schema": json.RawMessage(r.ResponseFormat.Schema), "strict": r.ResponseFormat.Strict}
			if r.ResponseFormat.Description != "" {
				inner["description"] = r.ResponseFormat.Description
			}
			rf["type"] = "json_schema"
			rf["json_schema"] = inner
		}
		if len(rf) > 0 {
			body["response_format"] = rf
		}
	}
	if stream {
		body["stream"] = true
		if r.StreamOptions.IncludeUsage {
			body["stream_options"] = map[string]bool{"include_usage": true}
		}
	}
	return json.Marshal(body)
}
