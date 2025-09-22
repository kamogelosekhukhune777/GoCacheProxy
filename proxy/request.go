package proxy

import (
	"crypto/md5"
	"encoding/hex"
	"net/http"
	"slices"
	"strings"
)

// cacheKeyForRequest builds a stable cache key.
func (p *Proxy) cacheKeyForRequest(r *http.Request) string {
	var parts []string
	parts = append(parts, r.Method, r.URL.String())

	if p.cachePerClient {
		if ua := r.Header.Get("User-Agent"); ua != "" {
			parts = append(parts, ua)
		}
		if cookies := r.Header.Get("Cookie"); cookies != "" {
			parts = append(parts, cookies)
		}
	}

	raw := strings.Join(parts, "|")
	sum := md5.Sum([]byte(raw))
	return hex.EncodeToString(sum[:])
}

// isUnsafeMethod returns true if method should not be cached.
func isUnsafeMethod(method string) bool {
	safe := []string{http.MethodGet, http.MethodHead, http.MethodOptions}
	return !slices.Contains(safe, strings.ToUpper(method))
}
