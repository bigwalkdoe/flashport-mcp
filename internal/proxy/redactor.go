package proxy

import "net/http"

var sensitiveHeaders = map[string]bool{
	"Authorization":       true,
	"Cookie":              true,
	"Set-Cookie":          true,
	"X-Api-Key":           true,
	"X-API-Key":           true,
	"Proxy-Authorization": true,
}

// RedactHeaders returns a copy of headers with sensitive values masked.
func RedactHeaders(h http.Header) http.Header {
	out := make(http.Header, len(h))
	for k, vals := range h {
		if sensitiveHeaders[http.CanonicalHeaderKey(k)] || sensitiveHeaders[k] {
			out[k] = []string{"[REDACTED]"}
			continue
		}
		// copy
		cp := make([]string, len(vals))
		copy(cp, vals)
		out[k] = cp
	}
	return out
}
