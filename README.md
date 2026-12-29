# Catalog & Inventory BFF

A beauty shop administrator needs to see products and stock levels on the same screen. **Products** owns the catalog, packs and prices; **Inventory** owns stock and receipts. This Go backend for frontend (BFF) combines their data into one HTTP response. Writes go to the service that owns the data.

## How the admin list works

1. The frontend calls `GET /api/bff/products-detailed`. The BFF requests one page from Products, including drafts, and forwards the admin bearer token.
2. For each product on that page, the BFF asks Inventory for its stock level. It limits concurrent lookups and gives the whole page a **shared two-second deadline**. The Products token is not sent to Inventory.
3. The BFF returns the original order and pagination. If one stock lookup fails, the product stays in the list: `availability: null` means _unknown_, while `availability: 0` means _confirmed out of stock_.

The public list (`GET /api/bff/products`) calls Products only. It does not pay the cost of inventory lookups. See the [catalog logic](internal/logic/catalog/catalog.go) and its [concurrency and failure tests](internal/logic/catalog/catalog_test.go).

## Admin operations

All paths below are relative to `/api/bff`.

| Task                     | Request                                                                     | Key detail                                                                                                           |
| ------------------------ | --------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------- |
| Inspect a product        | `GET /products/:public_id`                                                  | Includes drafts and pack details.                                                                                    |
| Create, update or delete | `POST /products`, `PUT /products/:public_id`, `DELETE /products/:public_id` | Updates require the current version; a stale version returns `409`.                                                  |
| Add a pack               | `POST /products/:public_id/packs`                                           | Prices and quantities belong to the pack.                                                                            |
| Update a pack            | `PUT /products/packs/:public_id`                                            | Send the pack fields and its current `version`. Returns the updated pack (`200`), or `409` for a stale version.      |
| Delete a pack            | `DELETE /products/packs/:public_id`                                         | No request body. Returns `204` with no response body.                                                                |
| Receive stock            | `POST /stock-receipts`                                                      | Each line identifies a pack and lot. A receipt **adds** stock; check Inventory before retrying an unconfirmed write. |

## Run locally

Use Go 1.27.5 or later. For a live catalog, start Products and Inventory first. Their default base URLs are `http://localhost:8080` and `http://localhost:8090`; override them with `PRODUCTS_API_URL` and `INVENTORY_API_URL`.

```sh
PORT=8091 MANAGEMENT_ADDR=127.0.0.1:9091 go run ./cmd
```

In another terminal, with `PRODUCTS_ADMIN_TOKEN` set to the token accepted by Products:

```sh
curl -H "Authorization: Bearer ${PRODUCTS_ADMIN_TOKEN}" \
  'http://localhost:8091/api/bff/products-detailed?page=1&limit=20'
```

To run the BFF tests without either service: `go test -race ./...`.

## Operations

The business API (`PORT`, default `8090`) belongs behind a trusted frontend or gateway that authorizes callers. The BFF does not authenticate browser sessions or authorize inventory writes itself.

The separate management listener (`MANAGEMENT_ADDR`, default `:9090`) exposes `/livez`, `/readyz` and Prometheus `/metrics`. Readiness checks whether the business listener is serving, not whether both upstreams are healthy. Restrict this port to the platform and monitoring network.
