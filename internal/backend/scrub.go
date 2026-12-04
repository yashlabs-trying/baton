package backend

import (
	"net/http"
	"strings"
)

// minSecret is the shortest credential value scrubbed literally; shorter
// values would match ordinary text.
const minSecret = 8

// credentialValues returns the credential values a request carries:
// bearer/basic tokens and the values of key, token, secret or auth headers.
func credentialValues(h http.Header) []string {
	var out []string
	add := func(v string) {
		if v = strings.TrimSpace(v); len(v) >= minSecret {
			out = append(out, v)
		}
	}
	for name, vs := range h {
		n := strings.ToLower(name)
		for _, v := range vs {
			switch {
			case n == "authorization" || n == "proxy-authorization":
				if scheme, tok, ok := strings.Cut(v, " "); ok && (strings.EqualFold(scheme, "bearer") || strings.EqualFold(scheme, "basic")) {
					add(tok)
				}
			case strings.Contains(n, "key") || strings.Contains(n, "token") || strings.Contains(n, "secret"):
				add(v)
			}
		}
	}
	return out
}

// scrub replaces every literal occurrence of a credential in msg. Upstream
// error bodies and stream error events are client-visible after mapping, and
// a careless upstream may echo the credential it received; pattern-based
// redaction (security.Redact) only catches it in recognizable shapes.
func scrub(msg string, secrets []string) string {
	for _, s := range secrets {
		if s != "" && strings.Contains(msg, s) {
			msg = strings.ReplaceAll(msg, s, "[REDACTED]")
		}
	}
	return msg
}

// scrubErr scrubs the message of a backend *Error in place and returns err.
func scrubErr(err error, secrets []string) error {
	if be, ok := err.(*Error); ok && be != nil && len(secrets) > 0 {
		be.Message = scrub(be.Message, secrets)
	}
	return err
}
