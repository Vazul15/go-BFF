package restclient

import "net/http"

// client is the concrete Doer implementation.
type client struct {
	httpClient *http.Client
}

var _ Doer = (*client)(nil)

// Do implements Doer.
func (c *client) Do(req *http.Request) (*http.Response, error) {
	return c.httpClient.Do(req)
}
