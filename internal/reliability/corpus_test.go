package reliability

import (
	"compress/gzip"
	"io"
	"os"
)

// openComposioCorpus opens the first 200 real-world Composio tool schemas
// (sampled in Phase 12; the full corpus lives in the history archive).
func openComposioCorpus() (io.ReadCloser, error) {
	f, err := os.Open("testdata/composio_schemas_200.jsonl.gz")
	if err != nil {
		return nil, err
	}
	zr, err := gzip.NewReader(f)
	if err != nil {
		f.Close()
		return nil, err
	}
	return struct {
		io.Reader
		io.Closer
	}{zr, f}, nil
}
