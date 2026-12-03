package backend

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"sync/atomic"
	"testing"
	"time"
)

// TestLabReplayCanDuplicateExecution: a backend that receives the complete
// request on a reused connection, starts executing it (observable counter),
// and closes the connection without response headers before the replay
// window expires. A rapid EOF does not prove inference never began.
func TestLabReplayCanDuplicateExecution(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	var executed atomic.Int64
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				br := bufio.NewReader(c)
				for n := 1; ; n++ {
					req, err := http.ReadRequest(br)
					if err != nil {
						return
					}
					io.Copy(io.Discard, req.Body)
					executed.Add(1) // execution started
					if n == 2 {
						time.Sleep(20 * time.Millisecond) // crash shortly after starting
						return
					}
					fmt.Fprintf(c, "HTTP/1.1 200 OK\r\nContent-Length: 2\r\n\r\n{}")
				}
			}(c)
		}
	}()
	tr := NewTransport(TransportOptions{Timeout: 5 * time.Second}) // 13.7 defaults
	url := "http://" + ln.Addr().String()
	post := func() (int, error) {
		var ac AttemptCounter
		resp, err := tr.Post(WithRequest(context.Background(), "t", &ac), url, http.Header{}, []byte(`{}`))
		if err == nil {
			io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
		}
		return ac.Load(), err
	}
	post()
	before := executed.Load()
	phys, err := post()
	t.Logf("logical request 2: physical=%d executions=%d err=%v", phys, executed.Load()-before, err)
	if executed.Load()-before > 1 {
		t.Fatalf("UNSAFE: one logical request executed %d times upstream", executed.Load()-before)
	}
	var be *Error
	if !errors.As(err, &be) || be.Dispatch != DispatchUnknown || phys != 1 {
		t.Fatalf("default must surface dispatched_unknown without replay: phys=%d err=%v", phys, err)
	}
	// The opt-in replay still duplicates here; that is why it is opt-in.
	tr2 := NewTransport(TransportOptions{Timeout: 5 * time.Second, StaleReplays: 1})
	tr = tr2
	post()
	before = executed.Load()
	post()
	if got := executed.Load() - before; got != 2 {
		t.Fatalf("opt-in replay documented to duplicate in this case, got %d executions", got)
	}
}
