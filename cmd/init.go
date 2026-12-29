package main

import (
	"bff/internal/connector/restsender"
	"bff/internal/connector/restsender/inventory"
	"bff/internal/connector/restsender/products"
	"bff/internal/connector/restserver/endpoint/delete_product"
	"bff/internal/connector/restserver/endpoint/delete_product_pack"
	getProduct "bff/internal/connector/restserver/endpoint/get_product"
	getProducts "bff/internal/connector/restserver/endpoint/get_products"
	withAvailability "bff/internal/connector/restserver/endpoint/get_products_with_availability"
	"bff/internal/connector/restserver/endpoint/post_product"
	"bff/internal/connector/restserver/endpoint/post_product_pack"
	createStockReceipt "bff/internal/connector/restserver/endpoint/post_stock_receipt"
	"bff/internal/connector/restserver/endpoint/put_product"
	"bff/internal/connector/restserver/endpoint/put_product_pack"
	"bff/internal/connector/restserver/router"
	"bff/internal/logic/catalog"
	inventorylogic "bff/internal/logic/inventory"
	"bff/internal/logic/product_management"
	"bff/pkg/restclient"
	"log/slog"
	"time"

	"github.com/Vazul15/go-lib-logger"
	restserver "github.com/Vazul15/go-lib-restserver"
	"github.com/prometheus/client_golang/prometheus"
)

type app struct {
	server            *restserver.Server
	router            *router.Router
	managementAddress string
	shutdownTimeout   time.Duration
	registry          *prometheus.Registry
}

func Init() (*app, error) {
	cfg, err := loadConfig()
	if err != nil {
		return nil, err
	}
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
	productLogic := product_management.MustNew(products.MustNew(sender, cfg.sender.ProductsURL))
	stockLogic := inventorylogic.MustNew(inventory.MustNew(sender, cfg.sender.InventoryURL))
	catalogHandler := catalog.MustNew(productLogic, stockLogic)
	routes := router.MustNew(
		getProduct.MustNew(productLogic),
		getProducts.MustNew(productLogic),
		withAvailability.MustNew(catalogHandler),
		post_product.MustNew(productLogic),
		post_product_pack.MustNew(productLogic),
		createStockReceipt.MustNew(stockLogic),
		put_product.MustNew(productLogic),
		put_product_pack.MustNew(productLogic),
		delete_product.MustNew(productLogic),
		delete_product_pack.MustNew(productLogic),
	)
	server, err := restserver.New(cfg.server, restserver.WithMetricsRegisterer(registry))
	if err != nil {
		return nil, err
	}
	return &app{server: server, router: routes, managementAddress: cfg.ManagementAddress,
		shutdownTimeout: cfg.server.ShutdownTimeout, registry: registry}, nil
}
