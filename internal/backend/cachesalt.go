package backend

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"sync"
)

// TenantCacheSalt returns a function mapping a tenant to its backend prefix-
// cache salt: base64url(HMAC-SHA256(key, label || tenant)), 43 characters
// (256 bits), the strength vLLM documents for cache_salt. Equal tenants get
// equal salts across restarts and gateway instances (the key is operator
// configuration), so a tenant's own prefixes stay reusable while no block is
// ever shared between tenants. Salts are memoized; the number of tenants is
// bounded by the configured credentials.
func TenantCacheSalt(key []byte) func(string) string {
	k := append([]byte(nil), key...)
	var memo sync.Map
	return func(tenant string) string {
		if v, ok := memo.Load(tenant); ok {
			return v.(string)
		}
		m := hmac.New(sha256.New, k)
		m.Write([]byte("baton/cache-salt/v1\x00"))
		m.Write([]byte(tenant))
		s := base64.RawURLEncoding.EncodeToString(m.Sum(nil))
		memo.Store(tenant, s)
		return s
	}
}
