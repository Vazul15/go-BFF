package restclient

import (
	"fmt"
	"time"
)

// Config holds the settings needed to build an outbound HTTP client:
// a request timeout, and an optional PEM-encoded CA bundle used as the
// client's trusted root pool instead of the system trust store.
type Config struct {
	// Timeout bounds every request made through the client.
	Timeout time.Duration
	// TLSTrustStorePath, if set, points to a PEM file used as the trusted
	// CA pool for the server's HTTPS certificate. Empty means use the
	// system trust store.
	TLSTrustStorePath string

	// err caches the result of Validate, following the same config-source
	// pattern as restserver's Config.
	err error
}

// NewConfig builds a Config from the given timeout and (optional) TLS
// trust store path. Deciding where these values themselves come from
// (env vars, a static file, a literal) is left to the caller — this
// package has no opinion on it, since the source is domain-specific.
func NewConfig(timeout time.Duration, tlsTrustStorePath string) Config {
	return Config{Timeout: timeout, TLSTrustStorePath: tlsTrustStorePath}
}

// Validate reports whether c is usable, caching the result so repeated
// calls don't redo the check.
func (c *Config) Validate() error {
	if c.err != nil {
		return c.err
	}
	if err := c.fieldErrors(); err != nil {
		c.err = err
	}
	return c.err
}

// fieldErrors runs the actual field-level checks, independently of whether
// a failure was already cached by Validate.
func (c Config) fieldErrors() error {
	if c.Timeout <= 0 {
		return fmt.Errorf("restclient: Timeout must be positive")
	}
	return nil
}
