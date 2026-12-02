package affinity

import (
	"github.com/yashlabs-opensource/baton/internal/protocol"
)

// Fingerprints are routing and diagnostic keys only. They are deterministic
// across processes so independent gateways make the same placement decision
// for the same tenant/session/model. They are not authorization tokens.
const (
	fnvOffset = uint64(14695981039346656037)
	fnvPrime  = uint64(1099511628211)
)

// Shape summarizes the parts of a request that determine prefix reuse. It is
// computed in one pass over the IR and allocates nothing.
type Shape struct {
	// InputBytes counts every byte that reaches the model through messages
	// and tool definitions (the same quantity as the gateway's context
	// observation). It is not a token count.
	InputBytes int
	// ToolBytes is the tool-definition share of InputBytes.
	ToolBytes int
	// ToolsHash covers tool names, descriptions and parameter bytes in order.
	ToolsHash uint64
	// PrefixHash covers the tool catalog, every leading system/developer
	// message, and the first non-system message: the content agents intend to
	// keep stable across turns.
	PrefixHash uint64
	// Messages is the message count.
	Messages int
}

func hashStr(h uint64, s string) uint64 {
	var n [4]byte
	l := len(s)
	n[0], n[1], n[2], n[3] = byte(l), byte(l>>8), byte(l>>16), byte(l>>24)
	for _, c := range n {
		h ^= uint64(c)
		h *= fnvPrime
	}
	for i := 0; i < len(s); i++ {
		h ^= uint64(s[i])
		h *= fnvPrime
	}
	return h
}

func hashBytes(h uint64, b []byte) uint64 {
	var n [4]byte
	l := len(b)
	n[0], n[1], n[2], n[3] = byte(l), byte(l>>8), byte(l>>16), byte(l>>24)
	for _, c := range n {
		h ^= uint64(c)
		h *= fnvPrime
	}
	for _, c := range b {
		h ^= uint64(c)
		h *= fnvPrime
	}
	return h
}

func hashU64(h uint64, v uint64) uint64 {
	for i := 0; i < 8; i++ {
		h ^= (v >> (8 * i)) & 0xff
		h *= fnvPrime
	}
	return h
}

// ShapeOf computes the request shape.
func ShapeOf(ir *protocol.Request) Shape {
	var sh Shape
	th := fnvOffset
	for _, t := range ir.Tools {
		th = hashStr(th, t.Name)
		th = hashStr(th, t.Description)
		th = hashBytes(th, t.Parameters)
		sh.ToolBytes += len(t.Name) + len(t.Description) + len(t.Parameters)
	}
	sh.ToolsHash = th
	ph := hashU64(fnvOffset, sh.ToolsHash)
	leading := true
	for _, m := range ir.Messages {
		n := len(m.Role) + len(m.ToolCallID)
		for _, c := range m.Content {
			n += len(c.Text) + len(c.Refusal)
		}
		for _, tc := range m.ToolCalls {
			n += len(tc.Name) + len(tc.Arguments)
		}
		sh.InputBytes += n
		if leading && (m.Role == protocol.RoleSystem || m.Role == protocol.RoleDeveloper) {
			ph = hashStr(ph, string(m.Role))
			for _, c := range m.Content {
				ph = hashStr(ph, c.Text)
			}
		} else if leading {
			// The first non-system message is part of the reusable prefix
			// boundary. Changing it changes the task, not just append-only
			// conversation history.
			ph = hashStr(ph, string(m.Role))
			for _, c := range m.Content {
				ph = hashStr(ph, c.Text)
			}
			leading = false
		} else {
			leading = false
		}
	}
	sh.InputBytes += sh.ToolBytes
	sh.PrefixHash = ph
	sh.Messages = len(ir.Messages)
	return sh
}

// SessionKey derives the table key for an explicit, already tenant-scoped
// session identifier.
func SessionKey(scopedID string) Key {
	return key128("s", scopedID, 0)
}

// PrefixGroupKey derives a key for requests without a session identifier:
// tenant, model, stable prefix and the first non-system message. Turns of
// one agent task share it; different tasks with the same system prompt do
// not. It is an estimate of session identity and is labeled as such.
func PrefixGroupKey(tenant, model string, sh Shape, ir *protocol.Request) Key {
	h := hashStr(fnvOffset, tenant)
	h = hashStr(h, model)
	for _, m := range ir.Messages {
		if m.Role == protocol.RoleSystem || m.Role == protocol.RoleDeveloper {
			continue
		}
		h = hashStr(h, string(m.Role))
		for _, c := range m.Content {
			h = hashStr(h, c.Text)
		}
		break
	}
	return key128("p", tenant+"\x00"+model, h^sh.PrefixHash)
}

func key128(kind, s string, extra uint64) Key {
	var k Key
	a := hashStr(fnvOffset, kind)
	a = hashStr(a, s)
	a ^= extra
	b := hashStr(fnvOffset^0x9e3779b97f4a7c15, kind)
	b = hashStr(b, s)
	b ^= extra * 0x9e3779b97f4a7c15
	for i := 0; i < 8; i++ {
		k[i] = byte(a >> (8 * i))
		k[8+i] = byte(b >> (8 * i))
	}
	return k
}

// Route64 folds a key to the 64-bit value used for rendezvous hashing.
func (k Key) Route64() uint64 {
	var v uint64
	for i := 0; i < 8; i++ {
		v |= uint64(k[i]) << (8 * i)
	}
	return v ^ uint64(k[8]) ^ uint64(k[15])<<56
}
