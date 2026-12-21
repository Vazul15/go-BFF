package restsender

import (
	"fmt"
	"net/url"
	"strings"

	"bff/internal/model"

	"github.com/caarlos0/env/v11"
)

type Config struct {
	ProductsURL  string `env:"PRODUCTS_API_URL" envDefault:"http://localhost:8080"`
	InventoryURL string `env:"INVENTORY_API_URL" envDefault:"http://localhost:8090"`
	err          error
}

func LoadConfigFromEnv() (Config, error) {
	var cfg Config
	if err := env.Parse(&cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func EnvConfig() Config {
	cfg, err := LoadConfigFromEnv()
	if err != nil {
		cfg.err = err
	}
	return cfg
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

func (c Config) fieldErrors() error {
	if _, err := BaseURL(c.ProductsURL); err != nil {
		return fmt.Errorf("PRODUCTS_API_URL: %w", err)
	}
	_, err := BaseURL(c.InventoryURL)
	if err != nil {
		return fmt.Errorf("INVENTORY_API_URL: %w", err)
	}
	return nil
}

func BaseURL(address string) (string, error) {
	if address == "" {
		return "", model.ErrNilURL
	}
	parsed, err := url.Parse(address)
	if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.Hostname() == "" || parsed.User != nil || parsed.ForceQuery || parsed.RawQuery != "" || parsed.Fragment != "" {
		return "", fmt.Errorf("expected an absolute HTTP(S) base URL")
	}
	return strings.TrimRight(address, "/"), nil
}
