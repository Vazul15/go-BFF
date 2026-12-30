package main

import (
	"time"

	"bff/internal/connector/restsender"
	"bff/pkg/restclient"

	logger "github.com/Vazul15/go-lib-logger"
	restserver "github.com/Vazul15/go-lib-restserver"
	"github.com/caarlos0/env/v11"
)

type config struct {
	ManagementAddress string `env:"MANAGEMENT_ADDR" envDefault:":9090"`
	TLSTrustStorePath string `env:"TLS_TRUST_STORE_PATH"`
	senderCfg         restsender.Config
	clientCfg         restclient.Config
	loggerCfg         logger.Config
	serverCfg         restserver.Config
}

func loadConfig() (config, error) {
	var cfg config
	if err := env.Parse(&cfg); err != nil {
		return config{}, err
	}

	cfg.senderCfg = restsender.EnvConfig()
	if err := cfg.senderCfg.Validate(); err != nil {
		return config{}, err
	}

	cfg.clientCfg = restclient.NewConfig(3*time.Second, cfg.TLSTrustStorePath)
	if err := cfg.clientCfg.Validate(); err != nil {
		return config{}, err
	}

	cfg.loggerCfg = logger.EnvConfig()
	if err := cfg.loggerCfg.Validate(); err != nil {
		return config{}, err
	}

	cfg.serverCfg = restserver.EnvConfig()
	if err := cfg.serverCfg.Validate(); err != nil {
		return config{}, err
	}

	return cfg, nil
}
