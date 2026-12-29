package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCreateProductUsesOnlyProducts(t *testing.T) {
	products := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		var body struct{ Name string }
		if req.Method != http.MethodPost || req.URL.Path != "/api/products/admin" || req.Header.Get("Authorization") != "Bearer example" || json.NewDecoder(req.Body).Decode(&body) != nil || body.Name != "Serum" {
			t.Errorf("unexpected create request: %s %s, name=%q", req.Method, req.URL, body.Name)
		}
		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(`{"name":"Created serum"}`))
	}))
	defer products.Close()
	inventory := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		t.Errorf("unexpected inventory request: %s", req.URL)
		w.WriteHeader(http.StatusNotFound)
	}))
	defer inventory.Close()
	t.Setenv("PRODUCTS_API_URL", products.URL)
	t.Setenv("INVENTORY_API_URL", inventory.URL)
	app, err := Init()
	if err != nil {
		t.Fatal(err)
	}
	app.router.Register(app.server.Router())
	req := httptest.NewRequest(http.MethodPost, "/api/bff/products", strings.NewReader(`{"name":"Serum"}`))
	req.Header.Set("Authorization", "Bearer example")
	req.Header.Set("Content-Type", "application/json")
	result := httptest.NewRecorder()
	app.server.Handler().ServeHTTP(result, req)
	if result.Code != http.StatusOK || !strings.Contains(result.Body.String(), `"name":"Created serum"`) {
		t.Fatalf("got %d %s", result.Code, result.Body.String())
	}
}

func receiptRouteUpstream(t *testing.T, id, draftID, item string) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		if req.Header.Get("Authorization") != "Bearer example" {
			t.Error("authorization not forwarded")
		}
		switch req.Method + " " + req.URL.Path {
		case "PUT /api/products/admin/packs/" + id:
			var pack struct {
				Version, Price, Amount int
				SKU, Unit              string
			}
			if err := json.NewDecoder(req.Body).Decode(&pack); err != nil || pack.Price != 1500 || pack.Amount != 30 || pack.SKU != "SER30" || pack.Unit != "ml" {
				t.Errorf("unexpected pack update: %+v, %v", pack, err)
			}
			if pack.Version != 2 {
				w.WriteHeader(http.StatusConflict)
				return
			}
			w.Write([]byte(`{"public_id":"` + id + `","version":3,"price":1500}`))
		case "DELETE /api/products/admin/packs/" + id:
			if req.ContentLength != 0 {
				t.Error("pack delete must not send a body")
			}
			w.WriteHeader(http.StatusNoContent)
		case "DELETE /api/products/admin/packs/" + draftID:
			w.WriteHeader(http.StatusNotFound)
		case "DELETE /api/products/admin/" + id:
			if req.ContentLength != 0 {
				t.Error("delete request must not contain a body")
			}
			w.WriteHeader(http.StatusNoContent)
		case "DELETE /api/products/admin/" + draftID:
			w.WriteHeader(http.StatusNotFound)
		case "POST /api/products/admin/" + draftID + "/packs":
			var pack struct {
				SKU           string
				Amount, Price int
				Unit          string
			}
			if err := json.NewDecoder(req.Body).Decode(&pack); err != nil || pack.SKU != "SER30" || pack.Amount != 30 || pack.Price != 1200 || pack.Unit != "ml" {
				t.Errorf("unexpected pack: %+v, %v", pack, err)
			}
			w.WriteHeader(http.StatusCreated)
			w.Write([]byte(`{"public_id":"` + id + `","sku":"SER30"}`))
		case "GET /api/products/admin/" + draftID:
			w.Write([]byte(`{"public_id":"` + draftID + `","packs":[]}`))
		case "GET /api/products/admin/" + id:
			w.Write([]byte(`{"public_id":"` + id + `","ingredients":"Aqua","version":2,"packs":[{"public_id":"` + id + `","sku":"SER30","amount":30,"unit":"ml","price":1200}]}`))
		case "POST /api/inventory/stock-receipts":
			var body struct {
				Cost     int `json:"total_cost"`
				Currency string
				Items    []struct {
					ID       string `json:"pack_id"`
					LotCode  string `json:"lot_code"`
					Expires  string `json:"expires_on"`
					Quantity int
				}
			}
			if json.NewDecoder(req.Body).Decode(&body) != nil || body.Cost != 1200 || body.Currency != "HUF" || len(body.Items) != 1 || body.Items[0].ID != id || body.Items[0].Quantity != 3 || body.Items[0].LotCode != "A24" || body.Items[0].Expires != "2028-04-30" {
				t.Error("incorrect receipt body")
			}
			w.WriteHeader(http.StatusCreated)
			w.Write([]byte(`{"public_id":"` + id + `","items":[` + item + `]}`))
		case "PUT /api/products/admin/" + id:
			var update struct {
				Version int
				Name    string
			}
			if err := json.NewDecoder(req.Body).Decode(&update); err != nil || update.Name != "Serum" {
				t.Errorf("unexpected update: %+v, %v", update, err)
			}
			if update.Version != 2 {
				w.WriteHeader(http.StatusConflict)
				return
			}
			w.Write([]byte(`{"public_id":"` + id + `","version":3}`))
		default:
			t.Errorf("unexpected upstream request: %s %s", req.Method, req.URL)
			w.WriteHeader(404)
		}
	}
}

func TestReceiptRoutes(t *testing.T) {
	const id = "a0f426c9-430c-4bd3-a23e-88197aa18965"
	const draftID = "0c9245bf-e364-458e-9ef8-d6be82de9437"
	const item = `{"pack_id":"` + id + `","lot_code":"A24","expires_on":"2028-04-30","quantity":3}`
	upstream := httptest.NewServer(receiptRouteUpstream(t, id, draftID, item))
	defer upstream.Close()
	t.Setenv("PRODUCTS_API_URL", upstream.URL)
	t.Setenv("INVENTORY_API_URL", upstream.URL)
	app, err := Init()
	if err != nil {
		t.Fatal(err)
	}
	router := app.server.Router()
	app.router.Register(router)
	for _, check := range []struct {
		method, path, body string
		status             int
		contains           string
	}{
		{"GET", "/api/bff/products/" + id, "", 200, `"unit":"ml"`},
		{"GET", "/api/bff/products/" + draftID, "", 200, `"packs":[]`},
		{"POST", "/api/bff/products/" + draftID + "/packs", `{"sku":"SER30","amount":30,"price":1200,"unit":"ml"}`, 201, `"public_id":"` + id + `"`},
		{"POST", "/api/bff/products/invalid/packs", `{}`, 400, ""},
		{"PUT", "/api/bff/products/packs/" + id, `{"sku":"SER30","amount":30,"price":1500,"unit":"ml","version":2}`, 200, `"version":3`},
		{"PUT", "/api/bff/products/packs/" + id, `{"sku":"SER30","amount":30,"price":1500,"unit":"ml","version":1}`, 409, ""},
		{"PUT", "/api/bff/products/packs/invalid", `{}`, 400, ""},
		{"PUT", "/api/bff/products/packs/" + id, `{`, 400, ""},
		{"DELETE", "/api/bff/products/packs/" + id, "", 204, ""},
		{"DELETE", "/api/bff/products/packs/" + draftID, "", 404, ""},
		{"DELETE", "/api/bff/products/packs/invalid", "", 400, ""},
		{"POST", "/api/bff/products/" + draftID + "/packs", `{`, 400, ""},
		{"GET", "/api/bff/products/invalid", "", 400, ""},
		{"PUT", "/api/bff/products/" + id, `{"name":"Serum","version":2}`, 200, `"version":3`},
		{"PUT", "/api/bff/products/" + id, `{"name":"Serum","version":1}`, 409, ""},
		{"PUT", "/api/bff/products/invalid", `{}`, 400, ""},
		{"PUT", "/api/bff/products/" + id, `{`, 400, ""},
		{"DELETE", "/api/bff/products/" + id, "", 204, ""},
		{"DELETE", "/api/bff/products/" + draftID, "", 404, `"message":"Not Found"`},
		{"DELETE", "/api/bff/products/invalid", "", 400, ""},
		{"POST", "/api/bff/stock-receipts", `{"total_cost":1200,"currency":"HUF","items":[` + item + `]}`, 201, `"expires_on":"2028-04-30"`},
		{"POST", "/api/bff/stock-receipts", `{"total_cost":1200,"currency":"HUF","items":[{"variant_id":"` + id + `","quantity":3}]}`, 400, ""},
		{"POST", "/api/bff/stock-receipts", `{}`, 400, ""},
	} {
		req := httptest.NewRequest(check.method, check.path, strings.NewReader(check.body))
		req.Header.Set("Authorization", "Bearer example")
		req.Header.Set("Content-Type", "application/json")
		result := httptest.NewRecorder()
		app.server.Handler().ServeHTTP(result, req)
		if check.status == http.StatusNoContent && result.Body.Len() != 0 {
			t.Errorf("%s: expected empty body, got %q", check.path, result.Body.String())
		}
		if result.Code != check.status || !strings.Contains(result.Body.String(), check.contains) {
			t.Errorf("%s: %d %s", check.path, result.Code, result.Body.String())
		}
	}
}
