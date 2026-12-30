package main

import (
	"bff/internal/connector/restsender"
	"bff/internal/connector/restsender/inventory"
	"bff/internal/connector/restsender/products"
	"bff/internal/connector/restserver/endpoint/delete_product"
	"bff/internal/connector/restserver/endpoint/delete_product_pack"
	"bff/internal/connector/restserver/endpoint/get_product"
	"bff/internal/connector/restserver/endpoint/get_product_pack_availability"
	"bff/internal/connector/restserver/endpoint/get_products"
	"bff/internal/connector/restserver/endpoint/get_products_with_availability"
	"bff/internal/connector/restserver/endpoint/post_product"
	"bff/internal/connector/restserver/endpoint/post_product_pack"
	"bff/internal/connector/restserver/endpoint/post_stock_receipt"
	"bff/internal/connector/restserver/endpoint/put_product"
	"bff/internal/connector/restserver/endpoint/put_product_pack"
	"bff/internal/connector/restserver/router"
	catalogLogic "bff/internal/logic/catalog"
	inventoryLogic "bff/internal/logic/inventory"
	productLogic "bff/internal/logic/product"
	"bff/pkg/restclient"
	"log/slog"
	"time"

	logger "github.com/Vazul15/go-lib-logger"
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

	loggerInit(cfg)
	registry := prometheus.NewRegistry()
	productSender, inventorySender := restSenderInit(cfg, registry)
	productOrch, inventoryOrch, catalogOrch := orchestratorsInit(productSender, inventorySender)
	server, routes := restServerInit(cfg.serverCfg, registry, productOrch, inventoryOrch, catalogOrch)

	return &app{server: server, router: routes, managementAddress: cfg.ManagementAddress,
		shutdownTimeout: cfg.serverCfg.ShutdownTimeout, registry: registry}, nil
}

func restSenderInit(cfg config, registry *prometheus.Registry) (productSender *products.ProductsClient, inventorySender *inventory.InventoryClient) {
	client := restclient.MustNew(cfg.clientCfg)
	sender := restsender.MustNew(client, registry)
	productSender = products.MustNew(sender, cfg.senderCfg.ProductsURL)
	inventorySender = inventory.MustNew(sender, cfg.senderCfg.InventoryURL)

	return productSender, inventorySender
}

func orchestratorsInit(productSender *products.ProductsClient, inventorySender *inventory.InventoryClient) (productOrch *productLogic.ProductOrchestrator, inventoryOrch *inventoryLogic.InventoryOrchestrator, catalogOrch *catalogLogic.CatalogOrchestrator) {
	productOrch = productLogic.MustNew(productSender)
	inventoryOrch = inventoryLogic.MustNew(inventorySender)
	catalogOrch = catalogLogic.MustNew(productOrch, inventoryOrch)

	return productOrch, inventoryOrch, catalogOrch
}

func restServerInit(cfg restserver.Config, registry *prometheus.Registry, productOrch *productLogic.ProductOrchestrator, inventoryOrch *inventoryLogic.InventoryOrchestrator, catalogOrch *catalogLogic.CatalogOrchestrator) (*restserver.Server, *router.Router) {
	server := restserver.MustNew(cfg, restserver.WithMetricsRegisterer(registry))

	routes := router.MustNew(
		get_product.MustNew(productOrch),
		get_products.MustNew(productOrch),
		get_products_with_availability.MustNew(catalogOrch),
		get_product_pack_availability.MustNew(catalogOrch),
		post_product.MustNew(productOrch),
		post_product_pack.MustNew(productOrch),
		post_stock_receipt.MustNew(inventoryOrch),
		put_product.MustNew(productOrch),
		put_product_pack.MustNew(productOrch),
		delete_product.MustNew(productOrch),
		delete_product_pack.MustNew(productOrch),
	)

	return server, routes
}

func loggerInit(cfg config) {
	log, err := logger.New(cfg.loggerCfg)
	if err != nil {
		panic(err)
	}
	slog.SetDefault(log)
}
