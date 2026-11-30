package gateway

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/yashlabs-opensource/baton/internal/protocol"
)

// streamEncoder is the protocol-neutral output side of the reliability engine.
// It receives only validated/committed canonical events.
type streamEncoder interface {
	Emit(ctx context.Context, ev protocol.StreamEvent) error
	Finish(ctx context.Context) error
}

type protocolAdapter struct {
	name       string
	newStream  func(w http.ResponseWriter, id string, includeUsage bool) streamEncoder
	writeError func(w http.ResponseWriter, status int, e protocol.StreamError)
	encode     func(w http.ResponseWriter, resp *protocol.Response) error
}

func openAIAdapter(model string) *protocolAdapter {
	return &protocolAdapter{
		name: "openai.chat_completions",
		newStream: func(w http.ResponseWriter, id string, includeUsage bool) streamEncoder {
			wr := protocol.NewOpenAISSEWriter(w, id, model, includeUsage)
			wr.WriteHeader()
			return wr
		},
		writeError: protocol.WriteOpenAIError,
		encode: func(w http.ResponseWriter, resp *protocol.Response) error {
			w.Header().Set("Content-Type", "application/json")
			return json.NewEncoder(w).Encode(protocol.AgentIRToOpenAIChatResponse(resp))
		},
	}
}

func (g *Gateway) adapterFor(p protocol.Protocol) (*protocolAdapter, error) {
	switch p {
	case protocol.ProtocolOpenAIChat, "":
		return openAIAdapter(g.profile.ID), nil
	case protocol.ProtocolAnthropic:
		return anthropicAdapter(g.profile.ID), nil
	case protocol.ProtocolOpenAIResponses:
		return responsesAdapter(g.profile.ID), nil
	default:
		return nil, fmt.Errorf("unsupported protocol %q", p)
	}
}
