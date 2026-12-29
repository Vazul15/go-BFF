package main

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus/promhttp"
	"golang.org/x/sync/errgroup"
)

func Entry(root context.Context, app *app) error {
	app.router.Register(app.server.Router())
	group, ctx := errgroup.WithContext(root)
	probes := http.NewServeMux()
	probes.HandleFunc("GET /livez", func(writer http.ResponseWriter, _ *http.Request) { writer.WriteHeader(http.StatusOK) })
	probes.HandleFunc("GET /readyz", func(writer http.ResponseWriter, _ *http.Request) {
		if ctx.Err() != nil || !app.server.Serving() {
			writer.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		writer.WriteHeader(http.StatusOK)
	})
	probes.Handle("GET /metrics", promhttp.HandlerFor(app.registry, promhttp.HandlerOpts{}))
	management := &http.Server{Addr: app.managementAddress, Handler: probes, ReadHeaderTimeout: 5 * time.Second}
	group.Go(func() error { return app.server.Entry(ctx) })
	group.Go(func() error {
		err := management.ListenAndServe()
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	})
	group.Go(func() error {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.WithoutCancel(ctx), app.shutdownTimeout)
		defer cancel()
		if err := management.Shutdown(shutdown); err != nil {
			return errors.Join(err, management.Close())
		}
		return nil
	})
	return group.Wait()
}
