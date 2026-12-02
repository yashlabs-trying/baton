package affinity

import (
	"hash/maphash"

	"github.com/yashlabs-opensource/baton/internal/protocol"
)

// Process-local seeds. Fingerprints are routing and diagnostic keys only:
// they are never persisted, never cross a process boundary and never decide
// authorization, so a fast non-cryptographic hash with a random per-process
// seed is sufficient and resists offline collision precomputation.
var (
	seedA = maphash.MakeSeed()
	seedB = maphash.MakeSeed()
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
	// PrefixHash covers the tool catalog plus every leading system/developer
	// message: the content agents intend to keep stable across turns.
	PrefixHash uint64
	// Messages is the message count.
	Messages int
}

func writeStr(h *maphash.Hash, s string) {
	var n [4]byte
	l := len(s)
	n[0], n[1], n[2], n[3] = byte(l), byte(l>>8), byte(l>>16), byte(l>>24)
	h.Write(n[:])
	h.WriteString(s)
}

func writeBytes(h *maphash.Hash, b []byte) {
	var n [4]byte
	l := len(b)
	n[0], n[1], n[2], n[3] = byte(l), byte(l>>8), byte(l>>16), byte(l>>24)
	h.Write(n[:])
	h.Write(b)
}

// ShapeOf computes the request shape.
func ShapeOf(ir *protocol.Request) Shape {
	var sh Shape
	var th maphash.Hash
	th.SetSeed(seedA)
	for _, t := range ir.Tools {
		writeStr(&th, t.Name)
		writeStr(&th, t.Description)
		writeBytes(&th, t.Parameters)
		sh.ToolBytes += len(t.Name) + len(t.Description) + len(t.Parameters)
	}
	sh.ToolsHash = th.Sum64()
	var ph maphash.Hash
	ph.SetSeed(seedA)
	var tb [8]byte
	for i := 0; i < 8; i++ {
		tb[i] = byte(sh.ToolsHash >> (8 * i))
	}
	ph.Write(tb[:])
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
			writeStr(&ph, string(m.Role))
			for _, c := range m.Content {
				writeStr(&ph, c.Text)
			}
		} else {
			leading = false
		}
	}
	sh.InputBytes += sh.ToolBytes
	sh.PrefixHash = ph.Sum64()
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
	var h maphash.Hash
	h.SetSeed(seedA)
	writeStr(&h, tenant)
	writeStr(&h, model)
	for _, m := range ir.Messages {
		if m.Role == protocol.RoleSystem || m.Role == protocol.RoleDeveloper {
			continue
		}
		writeStr(&h, string(m.Role))
		for _, c := range m.Content {
			writeStr(&h, c.Text)
		}
		break
	}
	return key128("p", tenant+"\x00"+model, h.Sum64()^sh.PrefixHash)
}

func key128(kind, s string, extra uint64) Key {
	var k Key
	var h maphash.Hash
	h.SetSeed(seedA)
	h.WriteString(kind)
	writeStr(&h, s)
	a := h.Sum64() ^ extra
	h.SetSeed(seedB)
	h.WriteString(kind)
	writeStr(&h, s)
	b := h.Sum64() ^ (extra * 0x9e3779b97f4a7c15)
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
