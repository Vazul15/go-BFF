package restclient

import "net/http"

// Doer is the outward-facing contract for sending outbound HTTP
// requests. It mirrors net/http.Client's own Do method so a caller can
// depend on this interface — and substitute a mock in tests — instead of
// importing net/http directly.
type Doer interface {
	// Do sends req and returns its response, exactly like
	// (*http.Client).Do.
	Do(req *http.Request) (*http.Response, error)
}

// Client is retained as a compatibility alias for Doer.
type Client = Doer
