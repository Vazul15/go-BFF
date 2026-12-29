package main

import (
	"time"

	"bff/internal/connector/restsender"
	"bff/pkg/restclient"

	"github.com/Vazul15/go-lib-logger"
	restserver "github.com/Vazul15/go-lib-restserver"
	"github.com/caarlos0/env/v11"
)

type config struct {
	ManagementAddress string `env:"MANAGEMENT_ADDR" envDefault:":9090"`
	TLSTrustStorePath string `env:"TLS_TRUST_STORE_PATH"`
	sender            restsender.Config
	client            restclient.Config
	logger            logger.Config
	server            restserver.Config
}

func loadConfig() (config, error) {
	var cfg config
	if err := env.Parse(&cfg); err != nil {
		return config{}, err
	}
	cfg.sender = restsender.EnvConfig()
	cfg.client = restclient.NewConfig(3*time.Second, cfg.TLSTrustStorePath)
	cfg.logger = logger.EnvConfig()
	cfg.server = restserver.EnvConfig()
	return cfg, nil
}
