package gateway

import (
	"errors"
	"io"
	"sync/atomic"
)

// smallBody is the size below which request bodies are not charged to the
// in-flight body budget.
const smallBody = 64 << 10

var (
	errBodyTooLarge  = errors.New("request body exceeds limit")
	errBodyBudget    = errors.New("in-flight request body budget exhausted")
	errBodyTruncated = errors.New("request body shorter than Content-Length")
)

// bodyBudget is a lock-free counter of request-body bytes held by in-flight
// requests. A nil *bodyBudget never refuses.
type bodyBudget struct {
	limit int64
	used  atomic.Int64
}

func newBodyBudget(limit int64) *bodyBudget {
	if limit <= 0 {
		return nil
	}
	return &bodyBudget{limit: limit}
}

func (b *bodyBudget) reserve(n int64) bool {
	if b == nil || n <= 0 {
		return true
	}
	for {
		cur := b.used.Load()
		if cur+n > b.limit {
			return false
		}
		if b.used.CompareAndSwap(cur, cur+n) {
			return true
		}
	}
}

func (b *bodyBudget) release(n int64) {
	if b != nil && n > 0 {
		b.used.Add(-n)
	}
}

// readBody reads a request body of at most max bytes.
//
// io.ReadAll grows its buffer by 1.25x once large, so a 1 MiB body costs about
// 5 MiB of allocation and as many copies. Here, with a declared
// Content-Length, the buffer grows 4x and its last step lands exactly on the
// declared length (about 4n/3 of allocation for an n-byte body; exactly n up
// to 64 KiB); without one it doubles (at most 2n). Capacity is only added
// after bytes arrive, never beyond 8x the bytes received, so a client that
// declares a large Content-Length and then stalls cannot make the gateway
// commit the declared size up front.
//
// Bytes above smallBody are charged to budget as the buffer grows; the caller
// releases the returned charge when the request ends, including on error.
// bodyCharger is charged as the body buffer grows beyond smallBody.
type bodyCharger interface {
	reserve(n int64) bool
	release(n int64)
}

func readBody(r io.Reader, contentLength, max int64, budget bodyCharger) (body []byte, charged int64, err error) {
	if contentLength > max {
		return nil, 0, errBodyTooLarge
	}
	initial := int64(512)
	if contentLength > 0 {
		initial = min(contentLength, smallBody)
	}
	buf := make([]byte, 0, initial)
	grow := func(want int64) error {
		if budget != nil && want > smallBody {
			from := max64(int64(cap(buf)), smallBody)
			if want > from {
				if !budget.reserve(want - from) {
					return errBodyBudget
				}
				charged += want - from
			}
		}
		// Exact capacity on purpose: the size limit and the budget charge
		// both rely on cap(buf) == want (append would round up to a size
		// class).
		nb := make([]byte, len(buf), want)
		copy(nb, buf)
		buf = nb
		return nil
	}
	for {
		if len(buf) == cap(buf) {
			// Buffer full: probe one byte before growing, so a body that ends
			// exactly at the boundary (or at its declared length) never
			// triggers a growth step.
			var probe [1]byte
			n, rerr := r.Read(probe[:])
			if n == 0 {
				switch {
				case rerr == io.EOF:
					if contentLength > 0 && int64(len(buf)) < contentLength {
						return nil, charged, errBodyTruncated
					}
					return buf, charged, nil
				case rerr != nil:
					return nil, charged, rerr
				default:
					continue
				}
			}
			if int64(len(buf)) >= max || (contentLength >= 0 && int64(len(buf)) >= contentLength) {
				return nil, charged, errBodyTooLarge
			}
			want := nextBodyCap(int64(cap(buf)), contentLength)
			want = min(max64(want, int64(len(buf))+1), max)
			if err := grow(want); err != nil {
				return nil, charged, err
			}
			buf = append(buf, probe[0])
			if rerr == io.EOF {
				if contentLength > 0 && int64(len(buf)) < contentLength {
					return nil, charged, errBodyTruncated
				}
				return buf, charged, nil
			}
			if rerr != nil {
				return nil, charged, rerr
			}
			continue
		}
		n, rerr := r.Read(buf[len(buf):cap(buf)])
		buf = buf[:len(buf)+n]
		if rerr == io.EOF {
			if contentLength > 0 && int64(len(buf)) < contentLength {
				return nil, charged, errBodyTruncated
			}
			return buf, charged, nil
		}
		if rerr != nil {
			return nil, charged, rerr
		}
	}
}

// nextBodyCap is the growth schedule. With a declared length the buffer
// grows 4x and snaps to exactly the declared length once that is within 2x
// of the next step, so total allocation stays near 4/3 of the body and the
// buffer never exceeds 8x the bytes actually received (a stalled client that
// declared a huge length cannot make the gateway commit it). Without a
// declared length it doubles.
func nextBodyCap(cur, contentLength int64) int64 {
	if contentLength <= cur {
		return cur * 2
	}
	next := cur * 4
	if next*2 >= contentLength {
		return contentLength
	}
	return next
}

func max64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}
