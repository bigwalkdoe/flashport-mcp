package proxy

import (
	"net/http"
	"testing"
)

func TestRedactHeaders(t *testing.T) {
	h := http.Header{}
	h.Set("Authorization", "Bearer secret")
	h.Set("Cookie", "session=abc")
	h.Set("X-Api-Key", "key123")
	h.Set("Content-Type", "application/json")

	out := RedactHeaders(h)

	if got := out.Get("Authorization"); got != "[REDACTED]" {
		t.Errorf("Authorization: got %q, want [REDACTED]", got)
	}
	if got := out.Get("Cookie"); got != "[REDACTED]" {
		t.Errorf("Cookie: got %q, want [REDACTED]", got)
	}
	if got := out.Get("X-Api-Key"); got != "[REDACTED]" {
		t.Errorf("X-Api-Key: got %q, want [REDACTED]", got)
	}
	if got := out.Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type: got %q, want application/json", got)
	}
}
