// Command masi_registry prints the compiled-in MASI profile registry as JSON.
package main

import (
	"encoding/json"
	"os"

	"github.com/yashlabs-opensource/baton/internal/schemaintel"
)

func main() {
	var out []schemaintel.Profile
	for _, id := range schemaintel.IDs() {
		p, _ := schemaintel.Lookup(id)
		out = append(out, p)
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", " ")
	_ = enc.Encode(map[string]any{"modes": []string{schemaintel.ModeOff, schemaintel.ModeExperimental, schemaintel.ModeAuto + " (reserved, rejected)"}, "profiles": out})
}
