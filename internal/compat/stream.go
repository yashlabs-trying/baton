package compat

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
)

type Framing uint8

const (
	FrameSSE Framing = iota + 1
	FrameNDJSON
	FrameAWSEventStream
)

// Event is one upstream stream unit after de-framing.
type Event struct {
	Name string // SSE "event:" / AWS ":event-type"
	Data []byte // valid only during OnEvent
}

// StreamDecoder converts upstream events into canonical chunks.
type StreamDecoder interface {
	Framing() Framing
	OnEvent(ev Event, emit func(*ChatChunk) error) error
	Finish(emit func(*ChatChunk) error) error
}

// StreamResult is what Baton's accounting needs after the stream ends.
type StreamResult struct {
	Usage        *Usage
	FinishReason string
	Chunks       int
}

// TranslateStream reads a provider stream from r and writes OpenAI SSE to w,
// flushing after every upstream event so latency is not added by buffering.
// The usage chunk is always computed for accounting; it is written to the
// client only when includeUsage is set (OpenAI stream_options semantics).
func TranslateStream(dec StreamDecoder, r io.Reader, w io.Writer, flush func(), includeUsage bool) (StreamResult, error) {
	var res StreamResult
	out := bufio.NewWriterSize(w, 8<<10)
	enc := make([]byte, 0, 1024)
	emit := func(ch *ChatChunk) error {
		if ch.Usage != nil {
			u := *ch.Usage
			res.Usage = &u
		}
		for _, c := range ch.Choices {
			if c.FinishReason != nil {
				res.FinishReason = *c.FinishReason
			}
		}
		if len(ch.Choices) == 0 && ch.Usage != nil && !includeUsage {
			return nil
		}
		b, err := json.Marshal(ch)
		if err != nil {
			return err
		}
		enc = append(enc[:0], "data: "...)
		enc = append(enc, b...)
		enc = append(enc, '\n', '\n')
		_, err = out.Write(enc)
		res.Chunks++
		return err
	}
	afterEvent := func() error {
		if err := out.Flush(); err != nil {
			return err
		}
		if flush != nil {
			flush()
		}
		return nil
	}
	var err error
	err = pumpStream(dec, r, emit, afterEvent)
	if err != nil {
		return res, err
	}
	if err := dec.Finish(emit); err != nil {
		return res, err
	}
	if _, err := out.WriteString("data: [DONE]\n\n"); err != nil {
		return res, err
	}
	return res, afterEvent()
}

// DecodeStream reads a provider stream and emits each canonical chunk without
// re-serialising it. Baton uses this so the reliability engine, not a second
// SSE implementation, owns delivery decisions.
func DecodeStream(dec StreamDecoder, r io.Reader, emit func(*ChatChunk) error) (StreamResult, error) {
	var res StreamResult
	wrapped := func(ch *ChatChunk) error {
		if ch.Usage != nil {
			u := *ch.Usage
			res.Usage = &u
		}
		for _, c := range ch.Choices {
			if c.FinishReason != nil {
				res.FinishReason = *c.FinishReason
			}
		}
		res.Chunks++
		return emit(ch)
	}
	if err := pumpStream(dec, r, wrapped, func() error { return nil }); err != nil {
		return res, err
	}
	if err := dec.Finish(wrapped); err != nil {
		return res, err
	}
	return res, nil
}

// pumpStream centralises de-framing so TranslateStream and DecodeStream share
// exactly one SSE/NDJSON/AWS-event-stream implementation.
func pumpStream(dec StreamDecoder, r io.Reader, emit func(*ChatChunk) error, afterEvent func() error) error {
	switch dec.Framing() {
	case FrameSSE:
		return readSSE(r, func(ev Event) error {
			if e := dec.OnEvent(ev, emit); e != nil {
				return e
			}
			return afterEvent()
		})
	case FrameNDJSON:
		return readLines(r, func(line []byte) error {
			if e := dec.OnEvent(Event{Data: line}, emit); e != nil {
				return e
			}
			return afterEvent()
		})
	case FrameAWSEventStream:
		return readAWSEventStream(r, func(ev Event) error {
			if e := dec.OnEvent(ev, emit); e != nil {
				return e
			}
			return afterEvent()
		})
	default:
		return fmt.Errorf("unknown framing %d", dec.Framing())
	}
}

const maxLine = 8 << 20 // 8 MiB single SSE line guard

func readLines(r io.Reader, fn func([]byte) error) error {
	br := bufio.NewReaderSize(r, 32<<10)
	var long []byte
	for {
		line, err := br.ReadSlice('\n')
		if err == bufio.ErrBufferFull {
			long = append(long, line...)
			if len(long) > maxLine {
				return errors.New("stream line exceeds limit")
			}
			continue
		}
		if long != nil {
			line = append(long, line...)
			long = nil
		}
		line = bytes.TrimRight(line, "\r\n")
		if len(line) > 0 {
			if e := fn(line); e != nil {
				return e
			}
		}
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
	}
}

// readSSE implements the WHATWG event-stream parsing rules needed here, and
// additionally accepts bare JSON lines (one object per line) which some
// providers emit without SSE framing.
func readSSE(r io.Reader, fn func(Event) error) error {
	var name string
	var data []byte
	have := false
	dispatch := func() error {
		if !have {
			return nil
		}
		ev := Event{Name: name, Data: data}
		name, data, have = "", data[:0], false
		return fn(ev)
	}
	err := readLinesKeepEmpty(r, func(line []byte) error {
		if len(line) == 0 {
			return dispatch()
		}
		switch {
		case line[0] == ':':
			return nil
		case bytes.HasPrefix(line, []byte("data:")):
			v := bytes.TrimPrefix(line[5:], []byte(" "))
			if have {
				data = append(data, '\n')
			}
			data = append(data, v...)
			have = true
		case bytes.HasPrefix(line, []byte("event:")):
			name = string(bytes.TrimSpace(line[6:]))
		case line[0] == '{':
			if err := dispatch(); err != nil {
				return err
			}
			data, have = append(data[:0], line...), true
			return dispatch()
		}
		return nil
	})
	if err != nil {
		return err
	}
	return dispatch()
}

func readLinesKeepEmpty(r io.Reader, fn func([]byte) error) error {
	br := bufio.NewReaderSize(r, 32<<10)
	var long []byte
	for {
		line, err := br.ReadSlice('\n')
		if err == bufio.ErrBufferFull {
			long = append(long, line...)
			if len(long) > maxLine {
				return errors.New("stream line exceeds limit")
			}
			continue
		}
		if long != nil {
			line = append(long, line...)
			long = nil
		}
		if len(line) > 0 || err == nil {
			if e := fn(bytes.TrimRight(line, "\r\n")); e != nil {
				return e
			}
		}
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
	}
}

// readAWSEventStream decodes application/vnd.amazon.eventstream frames and
// verifies both CRCs.
func readAWSEventStream(r io.Reader, fn func(Event) error) error {
	br := bufio.NewReaderSize(r, 32<<10)
	prelude := make([]byte, 12)
	var msg []byte
	for {
		if _, err := io.ReadFull(br, prelude); err != nil {
			if err == io.EOF {
				return nil
			}
			return err
		}
		total := binary.BigEndian.Uint32(prelude[0:4])
		hlen := binary.BigEndian.Uint32(prelude[4:8])
		if crc32.ChecksumIEEE(prelude[:8]) != binary.BigEndian.Uint32(prelude[8:12]) {
			return errors.New("eventstream: prelude crc mismatch")
		}
		if total < 16 || total > 16<<20 || hlen > total-16 {
			return errors.New("eventstream: bad lengths")
		}
		if cap(msg) < int(total) {
			msg = make([]byte, total)
		}
		msg = msg[:total]
		copy(msg, prelude)
		if _, err := io.ReadFull(br, msg[12:]); err != nil {
			return err
		}
		if crc32.ChecksumIEEE(msg[:total-4]) != binary.BigEndian.Uint32(msg[total-4:]) {
			return errors.New("eventstream: message crc mismatch")
		}
		headers := msg[12 : 12+hlen]
		payload := msg[12+hlen : total-4]
		var evType, msgType, excType string
		for i := 0; i < len(headers); {
			nl := int(headers[i])
			i++
			name := string(headers[i : i+nl])
			i += nl
			typ := headers[i]
			i++
			if typ != 7 { // only string headers are used by Bedrock
				return fmt.Errorf("eventstream: unsupported header type %d", typ)
			}
			vl := int(binary.BigEndian.Uint16(headers[i : i+2]))
			i += 2
			val := string(headers[i : i+vl])
			i += vl
			switch name {
			case ":event-type":
				evType = val
			case ":message-type":
				msgType = val
			case ":exception-type":
				excType = val
			}
		}
		if msgType == "exception" || msgType == "error" {
			return &UpstreamError{Kind: ErrServer, Status: 500, ProviderType: excType, Message: string(payload), Retryable: true}
		}
		if err := fn(Event{Name: evType, Data: payload}); err != nil {
			return err
		}
	}
}

// ---------------------------------------------------------------- passthrough

// PassthroughStream relays an OpenAI-format SSE stream byte-for-byte while
// sniffing the usage object for accounting. It does not parse chunks that do
// not contain the substring "usage".
func PassthroughStream(r io.Reader, w io.Writer, flush func()) (StreamResult, error) {
	var res StreamResult
	br := bufio.NewReaderSize(r, 32<<10)
	for {
		line, err := br.ReadSlice('\n')
		if len(line) > 0 {
			if _, werr := w.Write(line); werr != nil {
				return res, werr
			}
			if len(line) > 6 && bytes.HasPrefix(line, []byte("data: {")) && bytes.Contains(line, []byte(`"usage":{`)) {
				if raw, ok := TopLevelValue(bytes.TrimSpace(line[6:]), "usage"); ok {
					var u Usage
					if json.Unmarshal(raw, &u) == nil {
						res.Usage = &u
					}
				}
			}
			if len(line) == 1 && flush != nil { // blank line ends an SSE event
				flush()
			}
		}
		if err == bufio.ErrBufferFull {
			continue
		}
		if err == io.EOF {
			if flush != nil {
				flush()
			}
			return res, nil
		}
		if err != nil {
			return res, err
		}
	}
}
