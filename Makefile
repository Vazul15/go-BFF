.DEFAULT_GOAL := help
.DELETE_ON_ERROR:

MANAGEMENT_HOST_PORT ?= 9091
LOG_LEVEL ?= INFO

PORT ?= 8091
APP_NAME ?= bff
APP_VERSION_TAG ?= 0.0.0-SNAPSHOT
IMAGE_NAME ?= $(if $(DOCKER_IMAGE_PREFIX),$(DOCKER_IMAGE_PREFIX)/)$(APP_NAME)
VERSION ?= $(APP_VERSION_TAG)
IMAGE ?= $(IMAGE_NAME):$(VERSION)

.PHONY: image image-run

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
		-e "MANAGEMENT_ADDR=:9090" \
		-e "LOG_LEVEL=$(LOG_LEVEL)" \
		-e "PRODUCTS_API_URL=$${PRODUCTS_API_URL:-http://host.containers.internal:8080}" \
		-e "INVENTORY_API_URL=$${INVENTORY_API_URL:-http://host.containers.internal:8090}" \
		-p "$(PORT):$(PORT)" \
		-p "127.0.0.1:$(MANAGEMENT_HOST_PORT):9090" \
		"$(IMAGE)"
