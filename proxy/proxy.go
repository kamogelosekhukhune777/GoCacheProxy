package proxy

import (
	"crypto/md5"
	"encoding/hex"
	"io"
	"log"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
)

// Cache defines the interface for cache implementations used by the proxy.
// It abstracts away how cached responses, headers, and status codes are stored.
type Cache interface {
	Has(string) bool
	Get(string) ([]byte, bool)
	GetInt(string) (int, bool)
	GetHeaders(string) (*http.Header, bool)
	Set(string, []byte) error
	SetInt(string, int) error
	SetHeaders(string, *http.Header) error
}

// Proxy is a caching reverse proxy that forwards requests to an origin server
// while optionally caching responses to reduce load on the origin.
type Proxy struct {
	cache          Cache    // The backing cache implementation
	origin         *url.URL // The upstream origin server
	cachePerClient bool     // Whether cache keys should be unique per client (User-Agent, cookies)
}

// NewProxy constructs a new Proxy instance.
func NewProxy(cache Cache, origin *url.URL) *Proxy {
	return &Proxy{
		cache:          cache,
		origin:         origin,
		cachePerClient: false,
	}
}

// EnablePerClientCaching configures the proxy to create distinct cache entries per client.
func (p *Proxy) EnablePerClientCaching(enable bool) {
	p.cachePerClient = enable
}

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

// cacheKeyForRequest builds a stable cache key for a request.
func (p *Proxy) cacheKeyForRequest(r *http.Request) string {
	var keyParts []string
	keyParts = append(keyParts, r.Method, r.URL.String())

	if p.cachePerClient {
		if ua := r.Header.Get("User-Agent"); ua != "" {
			keyParts = append(keyParts, ua)
		}
		if cookies := r.Header.Get("Cookie"); cookies != "" {
			keyParts = append(keyParts, cookies)
		}
	}

	rawKey := strings.Join(keyParts, "|")
	hash := md5.Sum([]byte(rawKey))
	return hex.EncodeToString(hash[:])
}

// hasCachedResponse checks if all required parts of a cached response exist.
func (p *Proxy) hasCachedResponse(key string) bool {
	return p.cache.Has(key) &&
		p.cache.Has(key+"-status") &&
		p.cache.Has(key+"-headers")
}

// serveFromCache writes a cached response back to the client.
func (p *Proxy) serveFromCache(w http.ResponseWriter, key string) {
	data, _ := p.cache.Get(key)

	if headers, ok := p.cache.GetHeaders(key + "-headers"); ok {
		copyHeaders(w.Header(), *headers)
	}
	if status, ok := p.cache.GetInt(key + "-status"); ok {
		w.WriteHeader(status)
	}
	if data != nil {
		_, _ = w.Write(data)
	}
}

// forwardRequest proxies a request to the origin and optionally caches the response.
func (p *Proxy) forwardRequest(w http.ResponseWriter, r *http.Request, shouldCache bool, key string) {
	resp, err := p.fetchFromOrigin(r)
	if err != nil {
		http.Error(w, "upstream fetch failed", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("[proxy] error reading origin response: %v", err)
		http.Error(w, "failed to read upstream response", http.StatusInternalServerError)
		return
	}

	if shouldCache {
		go func() {
			_ = p.cache.Set(key, body)
			_ = p.cache.SetInt(key+"-status", resp.StatusCode)
			_ = p.cache.SetHeaders(key+"-headers", &resp.Header)
		}()
	}

	copyHeaders(w.Header(), resp.Header)
	w.WriteHeader(resp.StatusCode)
	_, _ = w.Write(body)
}

// fetchFromOrigin constructs and sends the proxied request to the origin server.
func (p *Proxy) fetchFromOrigin(r *http.Request) (*http.Response, error) {
	upstreamURL := *p.origin
	upstreamURL.Path = r.URL.Path
	upstreamURL.RawQuery = r.URL.RawQuery

	req, err := http.NewRequest(r.Method, upstreamURL.String(), r.Body)
	if err != nil {
		return nil, err
	}
	req.Header = r.Header.Clone()

	client := &http.Client{}
	return client.Do(req)
}

// isUnsafeMethod returns true if the method is not idempotent (thus unsafe to cache).
func isUnsafeMethod(method string) bool {
	safeMethods := []string{http.MethodGet, http.MethodHead, http.MethodOptions}
	return !slices.Contains(safeMethods, strings.ToUpper(method))
}

// copyHeaders copies HTTP headers from src to dst.
func copyHeaders(dst, src http.Header) {
	for k, vv := range src {
		for _, v := range vv {
			dst.Add(k, v)
		}
	}
}

// netAddr builds a "host:port" string.
func netAddr(host string, port int) string {
	return host + ":" + strconv.Itoa(port)
}
