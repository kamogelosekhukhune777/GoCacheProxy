// Package proxy implements a caching reverse proxy.
//
// It forwards HTTP requests to an origin server while caching responses
// to reduce load on the origin and improve client performance. Responses
// to safe HTTP methods (GET, HEAD, OPTIONS) can be cached, while unsafe
// methods (POST, PUT, DELETE, etc.) are always forwarded directly.
//
// Features:
//   - Response caching (body, status, and headers)
//   - Optional per-client cache keys (based on User-Agent and cookies)
//   - Transparent cache indicators via X-Cache header (HIT/MISS)
//   - Pluggable cache backend via the Cache interface
//   - Asynchronous caching for minimal client latency
//   - Full header and status preservation
//
// This package is designed to be extensible, allowing custom cache backends
// (e.g., in-memory, Redis, Memcached) and configurable proxy behavior.
package proxy

import (
	"net/url"
)

// Proxy is a caching reverse proxy that forwards requests to an origin server.
type Proxy struct {
	cache          Cache    // Cache backend
	origin         *url.URL // Upstream server
	cachePerClient bool     // Whether to key cache by client details
}

// NewProxy constructs a new Proxy instance.
func NewProxy(cache Cache, origin *url.URL) *Proxy {
	return &Proxy{cache: cache, origin: origin}
}

// EnablePerClientCaching toggles per-client cache keying.
func (p *Proxy) EnablePerClientCaching(enable bool) {
	p.cachePerClient = enable
}
