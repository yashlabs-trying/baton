package compat

import (
	"bytes"
	"encoding/json"
)

// openAIEngine is used for OpenAI-wire providers only when a request must be
// fully materialised (it is not on the fast path). Same-protocol traffic goes
// through openAIFastPath and PassthroughStream instead.
type openAIEngine struct{}

func init() { registerEngine(openAIEngine{}) }

func (openAIEngine) Protocol() Protocol { return ProtoOpenAIChat }
func (openAIEngine) DefaultPath(stream bool) string {
	return "/chat/completions"
}
func (openAIEngine) ProtocolHeaders() []Header { return nil }

func (openAIEngine) EncodeRequest(dst []byte, req *ChatRequest, p *Provider, model string) ([]byte, error) {
	type plain ChatRequest
	r := *req
	r.Model = model
	b, err := json.Marshal((*plain)(&r))
	if err != nil {
		return nil, err
	}
	if len(r.Extra) == 0 {
		return append(dst, b...), nil
	}
	ops := make([]PatchOp, 0, len(r.Extra))
	for k, v := range r.Extra {
		ops = append(ops, PatchOp{Key: k, Value: v})
	}
	return PatchTopLevel(b, ops, dst)
}

func (openAIEngine) DecodeResponse(body []byte, p *Provider, model string) (*ChatResponse, error) {
	var r ChatResponse
	err := json.Unmarshal(body, &r)
	return &r, err
}

func (openAIEngine) NewStreamDecoder(p *Provider, model string) StreamDecoder {
	return &openAIStreamDecoder{}
}

type openAIStreamDecoder struct{}

func (*openAIStreamDecoder) Framing() Framing { return FrameSSE }
func (*openAIStreamDecoder) OnEvent(ev Event, emit func(*ChatChunk) error) error {
	d := bytes.TrimSpace(ev.Data)
	if len(d) == 0 || bytes.Equal(d, []byte("[DONE]")) {
		return nil
	}
	var ch ChatChunk
	if err := json.Unmarshal(d, &ch); err != nil {
		return err
	}
	return emit(&ch)
}
func (*openAIStreamDecoder) Finish(func(*ChatChunk) error) error { return nil }
