package main

import (
	"encoding/hex"
	"fmt"

	"github.com/yashlabs-opensource/baton/internal/affinity"
	"github.com/yashlabs-opensource/baton/internal/protocol"
)

func main() {
	req := &protocol.Request{Model: "qwen2.5-7b-instruct-awq",
		Messages: []protocol.Message{{Role: protocol.RoleSystem, Content: []protocol.ContentBlock{{Type: protocol.ContentText, Text: "system"}}}, {Role: protocol.RoleUser, Content: []protocol.ContentBlock{{Type: protocol.ContentText, Text: "hello"}}}},
		Tools:    []protocol.Tool{{Name: "f", Description: "d", Parameters: []byte(`{"type":"object","additionalProperties":false}`)}},
	}
	sh := affinity.ShapeOf(req)
	s := affinity.SessionKey("tenant/session")
	p := affinity.PrefixGroupKey("tenant", req.Model, sh, req)
	fmt.Println(hex.EncodeToString(s[:]))
	fmt.Println(hex.EncodeToString(p[:]))
	fmt.Printf("%d %d\n", sh.ToolsHash, sh.PrefixHash)
}
