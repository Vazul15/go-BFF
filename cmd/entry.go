package main

import (
	"context"
	"os/signal"
	"syscall"
)

func Entry(app *app) error {
	app.router.Register(app.server.Router())

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	return app.server.Entry(ctx)
}