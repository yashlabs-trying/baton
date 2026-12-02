package gateway

import (
	"bytes"
	"errors"
	"io"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"testing/iotest"

	"github.com/yashlabs-opensource/baton/internal/controlplane"
)

type recordingReader struct {
	r        io.Reader
	got      int
	maxOffer int // largest len(p) offered relative to bytes received
	worst    float64
}

func (rr *recordingReader) Read(p []byte) (int, error) {
	if rr.got > 0 {
		if ratio := float64(len(p)+rr.got) / float64(rr.got); ratio > rr.worst {
			rr.worst = ratio
		}
	}
	if len(p) > rr.maxOffer {
		rr.maxOffer = len(p)
	}
	n, err := rr.r.Read(p)
	rr.got += n
	return n, err
}

func TestReadBodyMatchesReadAll(t *testing.T) {
	rng := rand.New(rand.NewSource(13))
	sizes := []int{0, 1, 511, 512, 513, smallBody - 1, smallBody, smallBody + 1, 200_000, 1 << 20, 3<<20 + 7}
	wraps := map[string]func(io.Reader) io.Reader{
		"plain": func(r io.Reader) io.Reader { return r },
		"one":   iotest.OneByteReader,
		"half":  iotest.HalfReader,
		"eof":   iotest.DataErrReader,
	}
	for _, n := range sizes {
		data := make([]byte, n)
		rng.Read(data)
		for wn, wrap := range wraps {
			if wn == "one" && n > 1<<20 {
				continue
			}
			for _, cl := range []int64{int64(n), -1} {
				got, charged, err := readBody(wrap(bytes.NewReader(data)), cl, 4<<20, nil)
				if err != nil || !bytes.Equal(got, data) {
					t.Fatalf("n=%d wrap=%s cl=%d: err=%v equal=%v", n, wn, cl, err, bytes.Equal(got, data))
				}
				if cl >= 0 && int64(cap(got)) > max64(cl, 512) {
					t.Fatalf("n=%d: cap %d exceeds declared length", n, cap(got))
				}
				if charged != 0 {
					t.Fatalf("nil budget charged %d", charged)
				}
			}
		}
	}
}

func TestReadBodyLimits(t *testing.T) {
	const max = 100_000
	ok := bytes.Repeat([]byte("a"), max)
	over := bytes.Repeat([]byte("a"), max+1)
	if _, _, err := readBody(bytes.NewReader(ok), max, max, nil); err != nil {
		t.Fatalf("exact max with CL: %v", err)
	}
	if _, _, err := readBody(bytes.NewReader(ok), -1, max, nil); err != nil {
		t.Fatalf("exact max chunked: %v", err)
	}
	for _, cl := range []int64{-1, max + 1, max} { // max: body longer than declared
		if _, _, err := readBody(bytes.NewReader(over), cl, max, nil); !errors.Is(err, errBodyTooLarge) {
			t.Fatalf("cl=%d over max: %v", cl, err)
		}
	}
	if _, _, err := readBody(bytes.NewReader(ok[:10]), 20, max, nil); !errors.Is(err, errBodyTruncated) {
		t.Fatalf("short body: %v", err)
	}
}

// A client that declares a huge Content-Length and sends a trickle must not
// make the reader offer (allocate) far more than it has received.
func TestReadBodyDoesNotTrustDeclaredLength(t *testing.T) {
	data := bytes.Repeat([]byte("x"), 300_000)
	rr := &recordingReader{r: iotest.HalfReader(bytes.NewReader(data))}
	_, _, err := readBody(rr, 64<<20, 64<<20, nil)
	if !errors.Is(err, errBodyTruncated) {
		t.Fatalf("want truncated, got %v", err)
	}
	if rr.maxOffer > 8*len(data)+smallBody {
		t.Fatalf("offered %d bytes after receiving at most %d", rr.maxOffer, len(data))
	}
	if rr.worst > 9 {
		t.Fatalf("buffer grew to %.1fx bytes received", rr.worst)
	}
}

func TestBodyBudgetAccounting(t *testing.T) {
	b := newBodyBudget(1 << 20)
	body := bytes.Repeat([]byte("y"), 600<<10)
	_, c1, err := readBody(bytes.NewReader(body), int64(len(body)), 8<<20, b)
	if err != nil || c1 != int64(len(body))-smallBody {
		t.Fatalf("first: charged=%d err=%v", c1, err)
	}
	if _, c2, err := readBody(bytes.NewReader(body), int64(len(body)), 8<<20, b); !errors.Is(err, errBodyBudget) {
		t.Fatalf("second should exceed budget: %v", err)
	} else {
		b.release(c2)
	}
	// Small bodies are never refused.
	small := bytes.Repeat([]byte("z"), smallBody)
	if _, c, err := readBody(bytes.NewReader(small), -1, 8<<20, b); err != nil || c != 0 {
		t.Fatalf("small body: charged=%d err=%v", c, err)
	}
	b.release(c1)
	if u := b.used.Load(); u != 0 {
		t.Fatalf("budget leaked %d bytes", u)
	}
	var wg sync.WaitGroup
	for i := 0; i < 64; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			cl := int64(len(body))
			if i%2 == 1 {
				cl = -1
			}
			_, c, _ := readBody(bytes.NewReader(body), cl, 8<<20, b)
			b.release(c)
		}(i)
	}
	wg.Wait()
	if u := b.used.Load(); u != 0 {
		t.Fatalf("budget leaked %d bytes under concurrency", u)
	}
}

func TestHandlerBodyLimitsAndBudget(t *testing.T) {
	var gw *Gateway
	h := p13Gateway(t, false, func(c *controlplane.Config) {
		c.Server.MaxBodyBytes = 1 << 20
		c.Server.MaxInflightBodyBytes = 1 << 20
	})
	_ = gw
	big := agentPayload(900<<10, false)
	post := func(body []byte, cl int64) int {
		req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", bytes.NewReader(body))
		req.ContentLength = cl
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code
	}
	if c := post(big, int64(len(big))); c != 200 {
		t.Fatalf("900 KiB request: %d", c)
	}
	if c := post(big, -1); c != 200 {
		t.Fatalf("900 KiB chunked request: %d", c)
	}
	if c := post(agentPayload(2<<20, false), 2<<20); c != http.StatusRequestEntityTooLarge {
		t.Fatalf("oversized: %d", c)
	}
	if c := post(agentPayload(2<<20, false), -1); c != http.StatusRequestEntityTooLarge {
		t.Fatalf("oversized chunked: %d", c)
	}
	// Sequential requests release their charge: many in a row must succeed.
	for i := 0; i < 20; i++ {
		if c := post(big, int64(len(big))); c != 200 {
			t.Fatalf("iteration %d: %d (budget leak?)", i, c)
		}
	}
}

type chunkReader struct {
	data   []byte
	chunks []byte
	i      int
}

func (c *chunkReader) Read(p []byte) (int, error) {
	if len(c.data) == 0 {
		return 0, io.EOF
	}
	n := 1
	if len(c.chunks) > 0 {
		n = int(c.chunks[c.i%len(c.chunks)]) + 1
		c.i++
	}
	n = min(n, len(p), len(c.data))
	copy(p, c.data[:n])
	c.data = c.data[n:]
	return n, nil
}

func FuzzReadBody(f *testing.F) {
	f.Add(1000, []byte{3, 200, 7}, int64(-1), int64(2000), true)
	f.Add(70000, []byte{255}, int64(70000), int64(70000), false)
	f.Fuzz(func(t *testing.T, n int, chunks []byte, cl, max int64, useBudget bool) {
		if n < 0 || n > 300_000 || max <= 0 || max > 400_000 {
			t.Skip()
		}
		data := bytes.Repeat([]byte{'q'}, n)
		var b *bodyBudget
		if useBudget {
			b = newBodyBudget(200_000)
		}
		got, charged, err := readBody(&chunkReader{data: data, chunks: chunks}, cl, max, b)
		b.release(charged)
		if b != nil && b.used.Load() != 0 {
			t.Fatalf("budget leak")
		}
		tooLarge := int64(n) > max || (cl >= 0 && int64(n) > cl) || cl > max
		switch {
		case tooLarge:
			if !errors.Is(err, errBodyTooLarge) {
				t.Fatalf("n=%d cl=%d max=%d: want too large, got %v", n, cl, max, err)
			}
		case cl > 0 && int64(n) < cl:
			if !errors.Is(err, errBodyTruncated) {
				t.Fatalf("want truncated, got %v", err)
			}
		case errors.Is(err, errBodyBudget):
			if !useBudget || int64(n) <= smallBody {
				t.Fatalf("unexpected budget refusal n=%d", n)
			}
		case err != nil:
			t.Fatalf("n=%d cl=%d max=%d: %v", n, cl, max, err)
		default:
			if !bytes.Equal(got, data) {
				t.Fatalf("content mismatch")
			}
			if int64(cap(got)) > max64(max64(2*int64(n), 512), smallBody) {
				t.Fatalf("cap %d for %d bytes", cap(got), n)
			}
		}
	})
}

// Total allocation for a declared length stays near 4n/3 for every size,
// including sizes just past a power of two.
func TestReadBodyAllocationBound(t *testing.T) {
	for _, n := range []int{100, smallBody, smallBody + 1, 1<<20 + 24, 4<<20 + 1, 32 << 20} {
		data := bytes.Repeat([]byte("k"), n)
		allocs := testing.AllocsPerRun(1, func() {})
		_ = allocs
		var total int64
		cur := min(int64(n), smallBody)
		total += cur
		for cur < int64(n) {
			cur = min(nextBodyCap(cur, int64(n)), int64(n))
			total += cur
		}
		if float64(total) > 1.4*float64(n)+smallBody {
			t.Fatalf("n=%d: schedule allocates %d bytes (%.2fx)", n, total, float64(total)/float64(n))
		}
		got, _, err := readBody(bytes.NewReader(data), int64(n), 64<<20, nil)
		if err != nil || len(got) != n || cap(got) != n {
			t.Fatalf("n=%d: len=%d cap=%d err=%v", n, len(got), cap(got), err)
		}
	}
}
