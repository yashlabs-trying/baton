package parser

import (
	"bytes"
	"fmt"
)

// ToolEventKind classifies parser output.
type ToolEventKind int

const (
	TextDelta ToolEventKind = iota + 1
	ToolStart
	ToolArgsDelta
	ToolEnd
	ToolParseError
)

// ToolEvent is emitted by the Hermes parser. In strict mode the reliability
// engine buffers ToolArgsDelta and only delivers a call after ToolEnd has
// been validated. ArgumentsDelta and Envelope/Arguments are exact model bytes
// and are never rewritten by the parser.
type ToolEvent struct {
	Kind ToolEventKind

	Text string

	Index          int
	Name           string
	ArgumentsDelta string

	// Populated on ToolEnd.
	Envelope   []byte
	Arguments  []byte
	Complete   bool
	Truncated  bool
	ClosedTag  bool
	ParseError *ScanError
}

// HermesParser implements the Qwen/Hermes tool-call syntax:
//
//	<tool_call>{"name": "...", "arguments": {...}}</tool_call>
//
// It does not use regular expressions for extraction. The envelope is parsed
// by the byte-level Scanner, which validates JSON structure, rejects duplicate
// keys, and tracks exact byte spans. A closing tag that appears inside a JSON
// string cannot terminate the block because marker search is disabled while
// the envelope scanner is inside a string.
type HermesParser struct {
	lim Limits

	buf   []byte
	state parseState

	// block state
	block       []byte
	blockStart  int64
	scan        *Scanner
	envelopeEnd int
	scanErr     *ScanError
	argsStart   int
	argsEnd     int
	argsSent    int
	name        string
	nameSent    bool
	argsKey     string
	sawArgs     bool
	sawName     bool
	extraKeys   []string
	closedTag   bool
	blockIndex  int
	toolCount   int
	totalBytes  int64
	feedBuf     [1]byte
	skipTagBuf  []byte
	skipTagScan int
	// expected closing-tag matcher
	tagBuf      []byte
	tagMatch    int
	safeArgsEnd int
}

type parseState int

const (
	stText parseState = iota
	stEnvelope
	stClosingTag
	stSkipToTag
)

const (
	startTag = "<tool_call>"
	endTag   = "</tool_call>"
)

func NewHermesParser(lim Limits) *HermesParser {
	return &HermesParser{lim: lim.normalized()}
}

// Write consumes a delta and emits zero or more events. Events are delivered
// in order; text is never held for more than len(startTag)-1 bytes plus the
// current block.
func (p *HermesParser) Write(chunk []byte, emit func(ToolEvent) error) error {
	if len(chunk) == 0 {
		return nil
	}
	p.totalBytes += int64(len(chunk))
	if p.totalBytes > int64(p.lim.MaxBytes) {
		return &ScanError{Code: "input_too_large", Offset: p.totalBytes, Detail: fmt.Sprintf("limit %d bytes", p.lim.MaxBytes)}
	}
	p.buf = append(p.buf, chunk...)
	return p.pump(emit, false)
}

// Finish flushes held text and terminates an in-progress block. A block whose
// envelope JSON is complete but whose closing tag is absent is reported as
// Complete=true, ClosedTag=false: the JSON is unambiguous and the tag may
// simply have been cut by the token budget.
func (p *HermesParser) Finish(emit func(ToolEvent) error) error {
	if err := p.pump(emit, true); err != nil {
		return err
	}
	switch p.state {
	case stEnvelope, stClosingTag:
		if err := p.finishBlock(emit, true); err != nil {
			return err
		}
	case stSkipToTag:
		// A malformed block that never closed: classify as truncated.
		p.emitBlockError(emit, &ScanError{Code: "truncated_tool_block", Detail: "no closing tag after malformed envelope"})
		p.state = stText
		p.resetBlock()
	case stText:
		if len(p.buf) > 0 {
			text := string(p.buf)
			p.buf = nil
			if err := emit(ToolEvent{Kind: TextDelta, Text: text}); err != nil {
				return err
			}
		}
	}
	return nil
}

func (p *HermesParser) pump(emit func(ToolEvent) error, finishing bool) error {
	for {
		switch p.state {
		case stText:
			idx := bytes.Index(p.buf, []byte(startTag))
			if idx < 0 {
				held := partialSuffixLen(p.buf, startTag)
				if held == len(p.buf) {
					return nil
				}
				text := string(p.buf[:len(p.buf)-held])
				p.buf = append(p.buf[:0], p.buf[len(p.buf)-held:]...)
				if len(text) > 0 {
					if err := emit(ToolEvent{Kind: TextDelta, Text: text}); err != nil {
						return err
					}
				}
				return nil
			}
			if idx > 0 {
				text := string(p.buf[:idx])
				if err := emit(ToolEvent{Kind: TextDelta, Text: text}); err != nil {
					return err
				}
			}
			p.buf = p.buf[idx+len(startTag):]
			if err := p.startBlock(); err != nil {
				return err
			}
		case stEnvelope:
			if len(p.buf) == 0 {
				return nil
			}
			// Feed byte-by-byte until the envelope is complete. This keeps
			// chunk handling independent of how the backend fragments tokens.
			c := p.buf[0]
			p.buf = p.buf[1:]
			if len(p.block) >= p.lim.MaxCallBytes {
				p.scanErr = &ScanError{Code: "tool_call_too_large", Detail: fmt.Sprintf("limit %d bytes", p.lim.MaxCallBytes)}
				p.state = stSkipToTag
				continue
			}
			pos := int64(len(p.block))
			p.block = append(p.block, c)
			if p.scanErr == nil {
				p.feedBuf[0] = c
				if err := p.scan.Feed(p.feedBuf[:], func(ev Event) error {
					return p.onScanEvent(ev, emit)
				}); err != nil {
					if se, ok := err.(*ScanError); ok {
						p.scanErr = se
						p.state = stSkipToTag
						p.skipTagBuf = p.skipTagBuf[:0]
						return nil
					}
					return err
				}
			}
			if p.scanErr == nil && p.argsStart >= 0 {
				if err := p.emitArgsDelta(emit); err != nil {
					return err
				}
			}
			if p.scan.Complete() && p.scanErr == nil {
				p.envelopeEnd = len(p.block)
				p.state = stClosingTag
				p.tagBuf = p.tagBuf[:0]
				p.tagMatch = 0
				p.emitArgsDelta(emit)
			}
			_ = pos
		case stClosingTag:
			if len(p.buf) == 0 {
				// Wait for more bytes; at Finish the block is accepted if the
				// envelope is complete.
				return nil
			}
			c := p.buf[0]
			if isSpace(c) {
				p.buf = p.buf[1:]
				continue
			}
			p.buf = p.buf[1:]
			p.tagBuf = append(p.tagBuf, c)
			if !bytes.HasPrefix([]byte(endTag), p.tagBuf) {
				p.scanErr = &ScanError{Code: "unexpected_after_envelope", Detail: fmt.Sprintf("expected closing tag, found %q", string(p.tagBuf))}
				p.state = stSkipToTag
				p.skipTagBuf = append(p.skipTagBuf, p.tagBuf...)
				continue
			}
			if len(p.tagBuf) == len(endTag) {
				p.closedTag = true
				if err := p.finishBlock(emit, false); err != nil {
					return err
				}
			}
		case stSkipToTag:
			// Consume bytes until the closing tag is found. The malformed block
			// is retained (bounded) so a deterministic repair can examine the
			// complete envelope instead of only the prefix that parsed.
			idx := bytes.Index(p.buf, []byte(endTag))
			if idx < 0 {
				held := partialSuffixLen(p.buf, endTag)
				consume := len(p.buf) - held
				p.appendBlockPart(p.buf[:consume])
				if held > 0 {
					p.buf = append(p.buf[:0], p.buf[consume:]...)
				} else {
					p.buf = p.buf[:0]
				}
				return nil
			}
			p.appendBlockPart(p.buf[:idx])
			p.buf = p.buf[idx+len(endTag):]
			err := p.scanErr
			if err == nil {
				err = &ScanError{Code: "malformed_tool_block"}
			}
			p.emitBlockError(emit, err)
			p.state = stText
			p.resetBlock()
		}
	}
}

func (p *HermesParser) startBlock() error {
	if p.toolCount >= p.lim.MaxToolCalls {
		return &ScanError{Code: "too_many_tool_calls", Detail: fmt.Sprintf("limit %d", p.lim.MaxToolCalls)}
	}
	p.blockIndex = p.toolCount
	p.toolCount++
	if cap(p.block) < 512 {
		p.block = make([]byte, 0, 512)
	} else {
		p.block = p.block[:0]
	}
	p.blockStart = p.totalBytes
	p.scan = NewScanner(Limits{MaxDepth: p.lim.MaxDepth, MaxBytes: p.lim.MaxCallBytes})
	p.scanErr = nil
	p.argsStart = -1
	p.argsEnd = -1
	p.argsSent = 0
	p.name = ""
	p.nameSent = false
	p.argsKey = ""
	p.sawArgs = false
	p.sawName = false
	p.extraKeys = p.extraKeys[:0]
	p.closedTag = false
	p.envelopeEnd = -1
	p.tagBuf = p.tagBuf[:0]
	p.state = stEnvelope
	return nil
}

func (p *HermesParser) resetBlock() {
	p.block = p.block[:0]
	p.scan = nil
	p.scanErr = nil
	p.argsStart = -1
	p.argsEnd = -1
	p.argsSent = 0
	p.safeArgsEnd = 0
	p.name = ""
	p.nameSent = false
	p.sawArgs = false
	p.sawName = false
	p.extraKeys = p.extraKeys[:0]
	p.tagBuf = p.tagBuf[:0]
	p.envelopeEnd = -1
}

func (p *HermesParser) onScanEvent(ev Event, emit func(ToolEvent) error) error {
	switch ev.Kind {
	case EvObjectStart:
		if ev.Depth == 1 && ev.Key == "" {
			return nil
		}
		if ev.Depth == 2 && !p.sawArgs && (ev.Key == "arguments" || ev.Key == "parameters") {
			p.argsStart = int(ev.Start)
			p.argsSent = p.argsStart
			p.argsKey = ev.Key
			p.sawArgs = true
		}
	case EvValueEnd:
		if p.argsStart >= 0 && ev.Depth == 3 && ev.End > int64(p.safeArgsEnd) {
			p.safeArgsEnd = int(ev.End)
		}
		if ev.Depth != 2 {
			return nil
		}
		switch ev.Key {
		case "name":
			p.sawName = true
			if ev.End-ev.Start < 2 {
				return nil
			}
			raw := p.block[ev.Start:ev.End]
			var sv Value
			v, err := DecodeStrict(raw, 4)
			if err != nil {
				return err
			}
			sv = *v
			if sv.Kind != VString {
				return &ScanError{Code: "name_not_string", Offset: ev.Start, Detail: sv.KindName()}
			}
			p.name = sv.Str
			if p.name == "" {
				return &ScanError{Code: "empty_tool_name", Offset: ev.Start}
			}
			if !p.nameSent {
				p.nameSent = true
				if err := emit(ToolEvent{Kind: ToolStart, Index: p.blockIndex, Name: p.name}); err != nil {
					return err
				}
			}
		case "arguments", "parameters":
			p.sawArgs = true
			if p.argsStart < 0 {
				p.argsStart = int(ev.Start)
				p.argsSent = p.argsStart
				p.argsKey = ev.Key
			}
			p.argsEnd = int(ev.End)
		default:
			p.extraKeys = append(p.extraKeys, ev.Key)
		}
	}
	return nil
}

// emitArgsDelta emits the raw argument bytes that are structurally safe: a
// complete member has been parsed, so the prefix cannot be retracted by later
// syntax errors inside a value. The closing brace is emitted only when the
// arguments container is complete.
func (p *HermesParser) emitArgsDelta(emit func(ToolEvent) error) error {
	if p.argsStart < 0 {
		return nil
	}
	safeEnd := p.argsStart + 1
	if p.safeArgsEnd > safeEnd {
		safeEnd = p.safeArgsEnd
	}
	if p.argsEnd > 0 {
		safeEnd = p.argsEnd
	}
	if safeEnd > len(p.block) {
		safeEnd = len(p.block)
	}
	if safeEnd > p.argsSent {
		delta := string(p.block[p.argsSent:safeEnd])
		p.argsSent = safeEnd
		return emit(ToolEvent{Kind: ToolArgsDelta, Index: p.blockIndex, ArgumentsDelta: delta})
	}
	return nil
}

func (p *HermesParser) finishBlock(emit func(ToolEvent) error, atEOF bool) error {
	complete := p.scan != nil && p.scan.Complete() && p.scanErr == nil
	truncated := !complete
	var args []byte
	if p.argsStart >= 0 && p.argsEnd > p.argsStart {
		args = append([]byte(nil), p.block[p.argsStart:p.argsEnd]...)
	}
	// Emit any arguments not yet streamed (strict mode ignores these until
	if complete && p.argsStart >= 0 {
		if err := p.emitArgsDelta(emit); err != nil {
			return err
		}
	}
	ev := ToolEvent{
		Kind:       ToolEnd,
		Index:      p.blockIndex,
		Name:       p.name,
		Arguments:  args,
		Complete:   complete,
		Truncated:  truncated,
		ClosedTag:  p.closedTag,
		Envelope:   append([]byte(nil), p.block[:max(0, p.envelopeEnd)]...),
		ParseError: p.scanErr,
	}
	if !p.sawName && complete {
		ev.ParseError = &ScanError{Code: "missing_name"}
		ev.Complete = false
	}
	if !p.sawArgs && complete {
		ev.ParseError = &ScanError{Code: "missing_arguments"}
		ev.Complete = false
	}
	if len(p.extraKeys) > 0 && complete {
		ev.ParseError = &ScanError{Code: "unexpected_envelope_key", Detail: fmt.Sprintf("%q", p.extraKeys)}
		ev.Complete = false
	}
	if p.scanErr != nil {
		ev.Complete = false
		ev.Truncated = true
	}
	if ev.ParseError == nil && !ev.Complete {
		ev.Truncated = true
		switch {
		case p.scan == nil:
			ev.ParseError = &ScanError{Code: "truncated"}
		case !p.sawName:
			ev.ParseError = &ScanError{Code: "truncated_before_name"}
		case !p.sawArgs:
			ev.ParseError = &ScanError{Code: "truncated_before_arguments"}
		default:
			ev.ParseError = &ScanError{Code: "truncated_arguments"}
		}
	}
	if err := emit(ev); err != nil {
		return err
	}
	p.state = stText
	p.resetBlock()
	_ = atEOF
	return nil
}

func (p *HermesParser) appendBlockPart(b []byte) {
	if len(b) == 0 || len(p.block) >= p.lim.MaxCallBytes {
		return
	}
	remain := p.lim.MaxCallBytes - len(p.block)
	if len(b) > remain {
		b = b[:remain]
	}
	p.block = append(p.block, b...)
}

func (p *HermesParser) emitBlockError(emit func(ToolEvent) error, err *ScanError) {
	_ = emit(ToolEvent{
		Kind: ToolEnd, Index: p.blockIndex, Name: p.name,
		Envelope: append([]byte(nil), p.block...),
		Complete: false, Truncated: true, ParseError: err,
	})
}

func partialSuffixLen(buf []byte, tag string) int {
	max := len(tag) - 1
	if len(buf) < max {
		max = len(buf)
	}
	for n := max; n > 0; n-- {
		if bytes.Equal(buf[len(buf)-n:], []byte(tag[:n])) {
			return n
		}
	}
	return 0
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
