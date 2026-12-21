package restclient

import (
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type testDoer struct{}

func (testDoer) Do(*http.Request) (*http.Response, error) { return nil, nil }

var (
	_ Doer   = (*client)(nil)
	_ Client = (*client)(nil)
	_ Doer   = testDoer{}
	_ Client = testDoer{}
)

func TestNew_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	c, err := New(NewConfig(2*time.Second, ""))
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req, err := http.NewRequest(http.MethodGet, srv.URL, nil)
	if err != nil {
		t.Fatalf("NewRequest() error = %v", err)
	}
	resp, err := c.Do(req)
	if err != nil {
		t.Fatalf("Do() error = %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Do() status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
}

func TestNew_InvalidConfig(t *testing.T) {
	if _, err := New(NewConfig(0, "")); err == nil {
		t.Fatal("New() error = nil, want non-nil for invalid Config")
	}
}

func TestNew_InvalidTLSTrustStorePath(t *testing.T) {
	if _, err := New(NewConfig(time.Second, "/does/not/exist.pem")); err == nil {
		t.Fatal("New() error = nil, want non-nil for missing TLS trust store file")
	}
}

func TestMustNew_PanicsOnInvalidConfig(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("MustNew() did not panic on invalid Config")
		}
	}()
	MustNew(NewConfig(0, ""))
}

func TestCustomTrustStore(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(server.Close)
	path := filepath.Join(t.TempDir(), "ca.pem")
	if err := os.WriteFile(path, []byte("not a certificate"), 0600); err != nil {
		t.Fatal(err)
	}
	config := NewConfig(2*time.Second, path)
	if _, err := New(config); err == nil || !strings.Contains(err.Error(), "no certificates found") {
		t.Fatalf("invalid trust store: %v", err)
	}
	certificate := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw})
	if err := os.WriteFile(path, certificate, 0600); err != nil {
		t.Fatal(err)
	}
	client := MustNew(config)
	request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, server.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	response, err := client.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", response.StatusCode)
	}
}
