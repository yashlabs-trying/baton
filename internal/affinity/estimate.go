package affinity

// Estimate sources. Every token figure Baton reports carries one of these;
// none is a tokenizer result.
const (
	// EstSessionCalibrated: anchored to the backend's own prompt_tokens for
	// the session's previous turn, plus the byte delta at the session's
	// learned marginal rate.
	EstSessionCalibrated = "session_calibrated"
	// EstSessionAnchored: anchored to the backend's count, with the delta at
	// the default rate (marginal rate not yet learned).
	EstSessionAnchored = "session_anchored"
	// EstByteHeuristic: no backend observation yet; 4 bytes/token.
	EstByteHeuristic = "byte_heuristic"
)

// DefaultBytesPerTokenX100 is the fallback marginal rate (4 bytes/token).
const DefaultBytesPerTokenX100 = 400

// EstimateInputTokens returns an input-token estimate and its source. Prompt
// tokens are close to affine in content bytes: a fixed chat-template and
// tool-rendering overhead plus a marginal rate. The estimate anchors on the
// last backend-reported count for the session and adds only the byte delta,
// at the session's learned marginal rate when known.
func EstimateInputTokens(bytes int, e Entry, known bool) (int, string) {
	if !known || e.ObservedPromptTokens <= 0 {
		return (bytes*100 + DefaultBytesPerTokenX100 - 1) / DefaultBytesPerTokenX100, EstByteHeuristic
	}
	rate, src := int64(DefaultBytesPerTokenX100), EstSessionAnchored
	if e.BytesPerTokenX100 > 0 {
		rate, src = int64(e.BytesPerTokenX100), EstSessionCalibrated
	}
	t := int64(e.ObservedPromptTokens) + (int64(bytes)-int64(e.ObservedInputBytes))*100/rate
	if t < 0 {
		t = 0
	}
	return int(t), src
}

// Observe records one backend-reported turn: the prompt token count for an
// input of the given byte size. Two consecutive observations teach the
// session's marginal bytes-per-token rate (clamped to 1..16 B/token).
func Observe(e *Entry, bytes, promptTokens, cachedTokens int, cacheObserved bool) {
	db := int64(bytes) - int64(e.ObservedInputBytes)
	dt := int64(promptTokens) - int64(e.ObservedPromptTokens)
	if e.ObservedPromptTokens > 0 && db >= 64 && dt > 0 {
		r := db * 100 / dt
		if r < 100 {
			r = 100
		}
		if r > 1600 {
			r = 1600
		}
		e.BytesPerTokenX100 = uint16(r)
	}
	e.ObservedPromptTokens = clamp32(promptTokens)
	e.ObservedInputBytes = clamp32(bytes)
	e.CacheObserved = cacheObserved
	e.ObservedCachedTokens = clamp32(cachedTokens)
}

func clamp32(n int) int32 {
	if n > 1<<31-1 {
		return 1<<31 - 1
	}
	if n < 0 {
		return 0
	}
	return int32(n)
}
