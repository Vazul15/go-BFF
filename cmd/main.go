package main

import (
	"log/slog"
	"os"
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
	if err := Entry(app); err != nil {
		slog.Error("server exited with error", "err", err)
		os.Exit(1)
	}
}
