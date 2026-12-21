package main

import (
	"os"
	"time"

	"bff/internal/connector/restsender"
	"bff/pkg/restclient"

	"github.com/Vazul15/go-lib-logger/connector/logger"
	"github.com/Vazul15/go-lib-restserver/connector/restserver"
)

type config struct {
	sender restsender.Config
	client restclient.Config
	logger logger.Config
	server restserver.Config
}

func loadConfig() config {
	return config{
		sender: restsender.EnvConfig(),
		client: restclient.NewConfig(3*time.Second, os.Getenv("TLS_TRUST_STORE_PATH")),
		logger: logger.EnvConfig(),
		server: restserver.EnvConfig(),
	}
}
