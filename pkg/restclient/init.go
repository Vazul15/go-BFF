package restclient

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net/http"
	"os"
)

// New builds a Client from cfg. If cfg.TLSTrustStorePath is set, it is
// loaded as a PEM-encoded CA bundle and used as the client's trusted root
// pool; otherwise the system trust store is used.
func New(cfg Config) (*client, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	httpClient := &http.Client{Timeout: cfg.Timeout}
	if cfg.TLSTrustStorePath != "" {
		pool, err := loadCertPool(cfg.TLSTrustStorePath)
		if err != nil {
			return nil, fmt.Errorf("restclient: loading TLS trust store: %w", err)
		}
		httpClient.Transport = &http.Transport{TLSClientConfig: &tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS12}}
	}

	return &client{httpClient: httpClient}, nil
}

// MustNew panics if the Client cannot be created.
func MustNew(cfg Config) *client {
	c, err := New(cfg)
	if err != nil {
		panic(err)
	}
	return c
}

func loadCertPool(path string) (*x509.CertPool, error) {
	pemBytes, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(pemBytes) {
		return nil, fmt.Errorf("no certificates found in %s", path)
	}
	return pool, nil
}
