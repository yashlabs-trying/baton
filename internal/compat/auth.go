package compat

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

// Credentials are resolved by Baton (env, secret store, per-tenant keys) and
// handed to the engine; the engine never reads the environment itself.
type Credentials struct {
	APIKey string
	// AWS
	AccessKeyID     string
	SecretAccessKey string
	SessionToken    string
	Region          string
	// Azure
	APIVersion string
	// Cloud project/account, resolved by Baton's credential boundary.
	Project string
	// Optional per-request base URL override (self-hosted, regional, mock)
	BaseURL string
}

// applyAuth decorates headers for every non-signing scheme. SigV4 is applied
// after the body is final (see SignSigV4).
func applyAuth(h http.Header, a AuthSpec, c *Credentials) error {
	switch a.Kind {
	case AuthNone:
		if c.APIKey != "" { // e.g. Ollama behind an authenticating proxy
			h.Set("Authorization", "Bearer "+c.APIKey)
		}
	case AuthBearer:
		if c.APIKey == "" {
			return fmt.Errorf("missing api key")
		}
		h.Set("Authorization", "Bearer "+c.APIKey)
	case AuthHeader:
		if c.APIKey == "" {
			return fmt.Errorf("missing api key")
		}
		h.Set(a.Header, strings.ReplaceAll(a.Template, "{api_key}", c.APIKey))
	case AuthAzureKey:
		if c.APIKey == "" {
			return fmt.Errorf("missing api key")
		}
		h.Set("api-key", c.APIKey)
	case AuthSigV4:
		if c.AccessKeyID == "" || c.SecretAccessKey == "" || c.Region == "" {
			return fmt.Errorf("missing AWS credentials or region")
		}
	}
	return nil
}

// ---------------------------------------------------------------- SigV4

func sha256hex(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

func hmacSHA256(key []byte, data string) []byte {
	m := hmac.New(sha256.New, key)
	m.Write([]byte(data))
	return m.Sum(nil)
}

// awsURIEncode implements AWS' URI-encoding (RFC 3986 unreserved set kept).
func awsURIEncode(s string, encodeSlash bool) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') ||
			c == '-' || c == '_' || c == '.' || c == '~' || (c == '/' && !encodeSlash) {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}

// SignSigV4 signs a request with AWS Signature V4 (header-based, signed
// headers: content-type, host, x-amz-date[, x-amz-security-token]).
// For non-S3 services AWS requires the already-escaped path to be encoded
// again for the canonical request; botocore does the same.
func SignSigV4(h http.Header, method, rawURL string, body []byte, service string, c *Credentials, now time.Time) error {
	u, err := url.Parse(rawURL)
	if err != nil {
		return err
	}
	amzDate := now.UTC().Format("20060102T150405Z")
	date := amzDate[:8]
	h.Set("X-Amz-Date", amzDate)
	if c.SessionToken != "" {
		h.Set("X-Amz-Security-Token", c.SessionToken)
	}
	escapedPath := u.EscapedPath()
	if escapedPath == "" {
		escapedPath = "/"
	}
	canonURI := awsURIEncode(escapedPath, false)

	// canonical query
	q := u.Query()
	keys := make([]string, 0, len(q))
	for k := range q {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var cq []string
	for _, k := range keys {
		vs := q[k]
		sort.Strings(vs)
		for _, v := range vs {
			cq = append(cq, awsURIEncode(k, true)+"="+awsURIEncode(v, true))
		}
	}

	signed := []string{"content-type", "host", "x-amz-date"}
	if c.SessionToken != "" {
		signed = append(signed, "x-amz-security-token")
	}
	sort.Strings(signed)
	var ch strings.Builder
	for _, name := range signed {
		var v string
		if name == "host" {
			v = u.Host
		} else {
			v = strings.TrimSpace(h.Get(name))
		}
		ch.WriteString(name + ":" + v + "\n")
	}
	signedHeaders := strings.Join(signed, ";")
	canonical := strings.Join([]string{method, canonURI, strings.Join(cq, "&"), ch.String(), signedHeaders, sha256hex(body)}, "\n")
	scope := date + "/" + c.Region + "/" + service + "/aws4_request"
	sts := "AWS4-HMAC-SHA256\n" + amzDate + "\n" + scope + "\n" + sha256hex([]byte(canonical))
	k := hmacSHA256([]byte("AWS4"+c.SecretAccessKey), date)
	k = hmacSHA256(k, c.Region)
	k = hmacSHA256(k, service)
	k = hmacSHA256(k, "aws4_request")
	sig := hex.EncodeToString(hmacSHA256(k, sts))
	h.Set("Authorization", "AWS4-HMAC-SHA256 Credential="+c.AccessKeyID+"/"+scope+", SignedHeaders="+signedHeaders+", Signature="+sig)
	return nil
}
