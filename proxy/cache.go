package proxy

import "net/http"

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
