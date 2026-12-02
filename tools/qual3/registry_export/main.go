// registry_export freezes the compiled provider catalog as machine-readable
// facts plus a digest. It reads no configuration and performs no I/O beyond
// writing stdout.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"sort"

	"github.com/yashlabs-opensource/baton/internal/compat"
)

type row struct {
	Name           string   `json:"name"`
	Canonical      string   `json:"canonical"`
	Protocol       string   `json:"protocol"`
	BaseURL        string   `json:"base_url"`
	Auth           string   `json:"auth"`
	Classification string   `json:"classification"`
	Verification   string   `json:"verification"`
	Source         string   `json:"source,omitempty"`
	DropParams     []string `json:"drop_params,omitempty"`
	Renames        []string `json:"renames,omitempty"`
}

func main() {
	cat, err := compat.NewCatalog()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	rows := make([]row, 0, cat.Definitions)
	for _, name := range cat.Registry.Names() {
		p, _ := cat.Registry.Get(name)
		r := row{
			Name: name, Canonical: compat.CanonicalProvider(name), Protocol: p.Protocol.String(),
			BaseURL: p.BaseURL, Auth: fmt.Sprint(p.Auth.Kind), Classification: p.Classification,
			Verification: p.Verification, Source: p.Source, DropParams: p.DropParams,
		}
		for _, rn := range p.RenameParams {
			r.Renames = append(r.Renames, rn.From+"->"+rn.To)
		}
		rows = append(rows, r)
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].Name < rows[j].Name })
	canon, _ := json.Marshal(rows)
	sum := sha256.Sum256(canon)
	out := map[string]any{
		"schema": 1, "definitions": cat.Definitions, "unique_providers": cat.UniqueProviders,
		"aliases": cat.Aliases, "registry_sha256": hex.EncodeToString(sum[:]), "providers": rows,
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", " ")
	_ = enc.Encode(out)
}
