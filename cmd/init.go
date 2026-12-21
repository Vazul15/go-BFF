package main

import (
	"bff/internal/connector/restsender"
	"bff/internal/connector/restsender/inventory"
	"bff/internal/connector/restsender/products"
	createStockReceipt "bff/internal/connector/restserver/endpoint/create_stock_receipt"
	getProduct "bff/internal/connector/restserver/endpoint/get_product"
	getProducts "bff/internal/connector/restserver/endpoint/get_products"
	"bff/internal/connector/restserver/router"
	"bff/internal/logic/catalog"
	"bff/internal/logic/stockreceipt"
	"bff/pkg/restclient"
	"log/slog"

	"github.com/Vazul15/go-lib-logger/connector/logger"
	"github.com/Vazul15/go-lib-restserver/connector/restserver"
	"github.com/prometheus/client_golang/prometheus"
)

type app struct {
	server restserver.IServer
	router *router.Router
}

func Init() (*app, error) {
	cfg := loadConfig()
	log, err := logger.New(cfg.logger)
	if err != nil {
		return nil, err
	}
	slog.SetDefault(log)
	client, err := restclient.New(cfg.client)
	if err != nil {
		return nil, err
	}
	registry := prometheus.NewRegistry()
	if err := cfg.sender.Validate(); err != nil {
		return nil, err
	}
	sender, err := restsender.New(client, registry)
	if err != nil {
		return nil, err
	}
	productReader := products.MustNew(sender, cfg.sender.ProductsURL)
	stockReader := inventory.MustNew(sender, cfg.sender.InventoryURL)
	catalogHandler := catalog.MustNew(productReader, stockReader)
	routes := router.MustNew(getProducts.MustNew(catalogHandler), getProduct.MustNew(catalogHandler), createStockReceipt.MustNew(stockreceipt.MustNew(stockReader)))
	server, err := restserver.New(cfg.server, restserver.WithMetricsRegisterer(registry))
	if err != nil {
		return nil, err
	}
	return &app{server: server, router: routes}, nil
}
