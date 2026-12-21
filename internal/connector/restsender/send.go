package restsender

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"

	"bff/internal/model"
)

// Request describes an addin call. Operation is a fixed metric label, not a URL or ID.
type Request struct {
	Operation      string
	Method         string
	URL            string
	Authorization  string
	Body           any
	ExpectedStatus int
}

// Send sends a JSON request and decodes the expected response into result, if non-nil.
func (sender *Sender) Send(ctx context.Context, call Request, result any) (err error) {
	defer func() {
		outcome := "success"
		if err != nil {
			outcome = "error"
		}
		sender.requests.WithLabelValues(call.Operation, outcome).Inc()
	}()
	var body io.Reader
	if call.Body != nil {
		payload, err := json.Marshal(call.Body)
		if err != nil {
			return err
		}
		body = bytes.NewReader(payload)
	}
	req, err := http.NewRequestWithContext(ctx, call.Method, call.URL, body)
	if err != nil {
		return err
	}
	if call.Authorization != "" {
		req.Header.Set("Authorization", call.Authorization)
	}
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := sender.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != call.ExpectedStatus {
		return &model.UpstreamStatus{Code: resp.StatusCode}
	}
	if result == nil || resp.StatusCode == http.StatusNoContent {
		return nil
	}
	return json.NewDecoder(resp.Body).Decode(result)
}
