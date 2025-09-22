package proxy

import (
	"log"
	"net/http"
)

// Start launches the proxy server at the given host and port.
func (p *Proxy) Start(host string, port int) {
	http.HandleFunc("/", p.handleRequest)
	addr := netAddr(host, port)

	log.Printf("[proxy] Starting caching proxy on %s, forwarding to %s\n", addr, p.origin)

	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("[proxy] failed to start server: %v", err)
	}
}

// handleRequest is the HTTP handler for incoming client requests.
func (p *Proxy) handleRequest(w http.ResponseWriter, r *http.Request) {
	if isUnsafeMethod(r.Method) {
		// Unsafe methods (e.g., POST, PUT, DELETE) are never cached
		w.Header().Set("X-Cache", "MISS")
		p.forwardRequest(w, r, false, "")
		return
	}

	cacheKey := p.cacheKeyForRequest(r)
	inCache := p.hasCachedResponse(cacheKey)

	if inCache {
		w.Header().Set("X-Cache", "HIT")
		p.serveFromCache(w, cacheKey)
		log.Printf("[proxy] cache HIT for %s", r.URL)
		return
	}

	// Cache miss: fetch from origin, then cache
	w.Header().Set("X-Cache", "MISS")
	p.forwardRequest(w, r, true, cacheKey)
	log.Printf("[proxy] cache MISS for %s", r.URL)
}
