# Catalog & Inventory BFF

The beauty shop admin frontend uses this BFF to list products with their stock levels, inspect pack sizes and prices, and receive deliveries by lot. **Products** owns the catalog and **Inventory** owns stock.

## Run locally

Use Go 1.27.5 or later. Start the Products and Inventory addins for a live catalog, then run this command from the BFF repository root:

```sh
PORT=8091 go run ./cmd
```

In another terminal, request the first page:

```sh
curl -i 'http://localhost:8091/api/bff/products?page=1&limit=20'
```

| Setting             | Default                 | Purpose                                                                    |
| ------------------- | ----------------------- | -------------------------------------------------------------------------- |
| `PORT`              | `8090`                  | BFF listening port. Use `8091` locally because Inventory also uses `8090`. |
| `PRODUCTS_API_URL`  | `http://localhost:8080` | Base URL of the Products addin.                                            |
| `INVENTORY_API_URL` | `http://localhost:8090` | Base URL of the Inventory addin.                                           |

Set `BFF_API_URL=http://localhost:8091` **in the admin frontend**. The BFF adds the upstream API paths itself, so configure the addin URLs without `/api/products` or `/api/inventory`. When a request includes an `Authorization` header, the BFF forwards it to the addin it calls.

## Admin API

| Method | Path                      | Successful response                                                                   |
| ------ | ------------------------- | ------------------------------------------------------------------------------------- |
| `GET`  | `/api/bff/products`       | `200` · Page of product summaries with total availability per product.                |
| `GET`  | `/api/bff/products/:id`   | `200` · Product details, including ingredients, usage, version, and packs.            |
| `POST` | `/api/bff/stock-receipts` | `201` · Created receipt, including its public ID and the cost allocated to each line. |

### Read the catalog

The list forwards query parameters to Products and preserves its order and pagination: `items`, `page`, `limit`, `total`, `total_pages`, and `has_next`. The BFF requests availability for each product on that page, with a shared two-second budget for the inventory lookups.

Filter the list with `q`, `category`, `type`, or `skin_type` (for example, `?skin_type=dry`). Each summary includes `skin_types` and, when available, `from_price`. The detail endpoint calls `/api/products/:id` regardless of the caller's `Authorization` header. Prices, discounts, amounts, and units belong to individual packs.

| `availability` | Meaning                                                                              |
| -------------- | ------------------------------------------------------------------------------------ |
| `7`            | Seven units are available across the product's packs.                                |
| `0`            | Inventory confirmed that no units are available.                                     |
| `null`         | Availability is unknown. The lookup failed, timed out, or found no inventory record. |

A failed inventory lookup does not remove the product from the list. If Products itself is unreachable, the BFF cannot build the page and returns `502 Bad Gateway`. A running BFF therefore does not, by itself, mean the catalog is available.

### Receive stock

1. Get the product details using the product's `public_id` in `GET /api/bff/products/:id`.
2. Select the delivered pack. Use its `public_id` as `pack_id`, not the parent product ID.
3. Enter one line per pack and lot. Include the lot code, expiry date (`YYYY-MM-DD`), and quantity.
4. Submit the receipt with the total purchase cost. Inventory allocates that cost across the lines.

Example request for three units of the same pack from one lot:

```json
{
  "total_cost": 12000,
  "currency": "HUF",
  "items": [
    { "pack_id": "550e8400-e29b-41d4-a716-446655440000", "lot_code": "A24", "expires_on": "2028-04-30", "quantity": 3 }
  ]
}
```

Send the body as `application/json`. Use a positive integer for `total_cost` and for each `quantity`, a three-letter currency code, and at least one item. To specify the delivery time, include `received_at` as an RFC 3339 timestamp, for example `2026-12-21T09:30:00Z`.

**A receipt adds stock; it does not set the stock level.** If the connection drops before you receive confirmation, check Inventory before submitting the delivery again.

## Development

```sh
go test -race -count=1 ./...
go vet ./...
```

The [catalog route test](cmd/app_test.go) checks the merged product row. The [receipt route test](cmd/receipt_test.go) exercises product detail, receipt creation, and invalid input using a local HTTP test server. Neither requires live addins or changes real stock.

For the request path, start with the [router](internal/connector/restserver/router/unit.go). The [catalog logic](internal/logic/catalog/catalog.go) assembles list responses; the [Inventory client](internal/connector/restsender/inventory/inventory.go) sends availability and receipt requests.
