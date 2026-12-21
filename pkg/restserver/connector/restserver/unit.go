package restserver

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
)

// Option configures constructor-time server behavior.
type Option func(*serverOptions) error

type serverOptions struct {
	registerer      prometheus.Registerer
	managementPaths map[string]struct{}
}

// WithMetricsRegisterer selects where the server registers inbound HTTP metrics.
func WithMetricsRegisterer(registerer prometheus.Registerer) Option {
	return func(options *serverOptions) error {
		if isNilInput(registerer) {
			return errors.New("restserver: Prometheus registerer must not be nil")
		}
		options.registerer = registerer
		return nil
	}
}

const configErrFmt = "%w: %w"

// New builds a business HTTP server with optional metrics registration.
func New(cfg Config, constructorOptions ...Option) (*Server, error) {
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf(configErrFmt, ErrConfiguration, err)
	}
	var options serverOptions
	for index, option := range constructorOptions {
		if option == nil {
			return nil, fmt.Errorf("%w: option %d must not be nil", ErrConfiguration, index)
		}
		if err := option(&options); err != nil {
			return nil, fmt.Errorf(configErrFmt, ErrConfiguration, err)
		}
	}

	if options.registerer == nil {
		options.registerer = prometheus.NewRegistry()
	}
	metrics, err := newServerMetrics(options.registerer)
	if err != nil {
		return nil, fmt.Errorf(configErrFmt, ErrConfiguration, err)
	}
	engine := gin.New()
	if err := engine.SetTrustedProxies(nil); err != nil {
		return nil, fmt.Errorf("%w: disable proxy trust: %w", ErrConfiguration, err)
	}
	engine.Use(metrics.middleware(), requestLogging(cfg.AccessLogEnabled, options.managementPaths), gin.CustomRecoveryWithWriter(nil, recoverRequest))
	return &Server{cfg: cfg, engine: engine}, nil
}

// MustNew builds a Server and panics if cfg is invalid. Intended for CMD
// Init boundaries where bad configuration is fatal.
func MustNew(cfg Config, options ...Option) *Server {
	s, err := New(cfg, options...)
	if err != nil {
		panic(err)
	}
	return s
}

// Entry serves business HTTP until ctx is canceled and then drains requests.
func (s *Server) Entry(ctx context.Context) error {
	s.wiring.Lock()
	if s.entryStarted {
		s.wiring.Unlock()
		return ErrLifecycle
	}
	s.entryStarted = true
	s.wiring.Unlock()
	httpServer := &http.Server{
		Addr:              fmt.Sprintf(":%d", s.cfg.Port),
		Handler:           s.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		BaseContext:       func(net.Listener) context.Context { return ctx },
	}
	slog.InfoContext(ctx, "HTTP server starting", "address", httpServer.Addr, "application", s.cfg.Application)
	serveErr := make(chan error, 1)
	go func() {
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serveErr <- fmt.Errorf("http server: %w", err)
			return
		}
		serveErr <- nil
	}()
	select {
	case err := <-serveErr:
		return err
	case <-ctx.Done():
	}

	// MAY (CTX-04): Preserve context values while giving shutdown its own deadline.
	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), s.cfg.ShutdownTimeout)
	defer cancel()
	var shutdownErr error
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		shutdownErr = fmt.Errorf("http server shutdown: %w", err)
		if closeErr := httpServer.Close(); closeErr != nil {
			shutdownErr = errors.Join(shutdownErr, fmt.Errorf("http server close: %w", closeErr))
		}
	}
	return errors.Join(shutdownErr, <-serveErr)
}
