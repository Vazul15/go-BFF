package restclient

import (
	"errors"
	"testing"
	"time"
)

var errBoom = errors.New("boom")

func TestConfig_Validate(t *testing.T) {
	tests := []struct {
		name    string
		cfg     Config
		wantErr bool
	}{
		{
			name:    "valid",
			cfg:     Config{Timeout: 5 * time.Second},
			wantErr: false,
		},
		{
			name:    "non-positive timeout",
			cfg:     Config{Timeout: 0},
			wantErr: true,
		},
		{
			name:    "cached loading error",
			cfg:     Config{err: errBoom},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := tt.cfg
			err := cfg.Validate()
			if (err != nil) != tt.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestConfig_Validate_CachesResult(t *testing.T) {
	cfg := Config{Timeout: 0}
	first := cfg.Validate()
	if first == nil {
		t.Fatalf("Validate() error = nil, want non-nil")
	}
	cfg.Timeout = time.Second
	second := cfg.Validate()
	if !errors.Is(second, first) {
		t.Fatalf("Validate() second call = %v, want cached %v", second, first)
	}
}

func TestNewConfig(t *testing.T) {
	cfg := NewConfig(5*time.Second, "/path/to/ca.pem")
	if cfg.Timeout != 5*time.Second || cfg.TLSTrustStorePath != "/path/to/ca.pem" {
		t.Fatalf("NewConfig() = %+v, want Timeout=5s TLSTrustStorePath=/path/to/ca.pem", cfg)
	}
}
