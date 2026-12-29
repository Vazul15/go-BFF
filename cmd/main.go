package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
)

// @title BFF API
// @version 1.0
// @description Backend for Frontend handling requests and responses between clients and services.
// @BasePath /api/bff
func main() {
	app, err := Init()
	if err != nil {
		panic(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	if err := Entry(ctx, app); err != nil {
		slog.Error("server exited with error", "err", err)
		os.Exit(1)
	}
}
