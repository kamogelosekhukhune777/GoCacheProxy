package proxy

import (
	"net/http"
	"strconv"
)

// copyHeaders clones headers between requests/responses.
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
