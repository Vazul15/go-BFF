.DEFAULT_GOAL := help
.DELETE_ON_ERROR:

LIVENESS_PATH?=/health/live
READINESS_PATH?=/health/ready
METRICS_PATH?=/metrics
HEALTH_LIVE_ENDPOINT?=$(LIVENESS_PATH)
HEALTH_READY_ENDPOINT?=$(READINESS_PATH)
METRICS_ENDPOINT?=$(METRICS_PATH)
LOG_LEVEL ?= INFO

PORT ?= 8091
APP_NAME ?= bff
APP_VERSION_TAG ?= 0.0.0-SNAPSHOT
IMAGE_NAME ?= $(if $(DOCKER_IMAGE_PREFIX),$(DOCKER_IMAGE_PREFIX)/)$(APP_NAME)
VERSION ?= $(APP_VERSION_TAG)
IMAGE ?= $(IMAGE_NAME):$(VERSION)

.PHONY: help image image-run

# Show the available Podman targets.
help:
	@printf '%s\n' 'make image      Build $(IMAGE)' 'make image-run  Run $(IMAGE) on port $(PORT)'

# Build the application image.
image:
	podman build \
		-t "$(IMAGE)" \
		.

# Run the local image with the application settings.
image-run:
	podman run --rm \
		--pull=never \
		-e "APP_NAME=$(APP_NAME)" \
		-e "PORT=$(PORT)" \
		-e "HEALTH_LIVE_ENDPOINT=$(HEALTH_LIVE_ENDPOINT)" \
		-e "HEALTH_READY_ENDPOINT=$(HEALTH_READY_ENDPOINT)" \
		-e "METRICS_ENDPOINT=$(METRICS_ENDPOINT)" \
		-e "LOG_LEVEL=$(LOG_LEVEL)" \
		-e "PRODUCTS_API_URL=$${PRODUCTS_API_URL:-http://host.containers.internal:8080}" \
		-e "INVENTORY_API_URL=$${INVENTORY_API_URL:-http://host.containers.internal:8090}" \
		-p "$(PORT):$(PORT)" \
		"$(IMAGE)"
