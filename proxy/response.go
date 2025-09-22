package proxy

import (
	"io"
	"log"
	"net/http"
)

// serveFromCache writes cached response to client.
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

// forwardRequest fetches from origin and optionally caches.
func (p *Proxy) forwardRequest(w http.ResponseWriter, r *http.Request, shouldCache bool, key string) {
	resp, err := p.fetchFromOrigin(r)
	if err != nil {
		http.Error(w, "upstream error", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("[proxy] error reading response: %v", err)
		http.Error(w, "upstream read error", http.StatusInternalServerError)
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

// fetchFromOrigin builds request to origin server.
func (p *Proxy) fetchFromOrigin(r *http.Request) (*http.Response, error) {
	u := *p.origin
	u.Path, u.RawQuery = r.URL.Path, r.URL.RawQuery

	req, err := http.NewRequest(r.Method, u.String(), r.Body)
	if err != nil {
		return nil, err
	}
	req.Header = r.Header.Clone()

	client := &http.Client{}
	return client.Do(req)
}

// hasCachedResponse checks if a cached response exists.
func (p *Proxy) hasCachedResponse(key string) bool {
	return p.cache.Has(key) &&
		p.cache.Has(key+"-status") &&
		p.cache.Has(key+"-headers")
}
