package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestReceiptRoutes(t *testing.T) {
	const id = "a0f426c9-430c-4bd3-a23e-88197aa18965"
	const item = `{"pack_id":"` + id + `","lot_code":"A24","expires_on":"2028-04-30","quantity":3}`
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.Header.Get("Authorization") != "Bearer example" {
			t.Error("authorization not forwarded")
		}
		switch {
		case req.Method == http.MethodGet && req.URL.Path == "/api/products/"+id:
			w.Write([]byte(`{"public_id":"` + id + `","ingredients":"Aqua","version":2,"packs":[{"public_id":"` + id + `","sku":"SER30","amount":30,"unit":"ml","price":1200}]}`))
		case req.Method == http.MethodPost && req.URL.Path == "/api/inventory/stock-receipts":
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
		default:
			t.Errorf("unexpected upstream request: %s %s", req.Method, req.URL)
			w.WriteHeader(404)
		}
	}))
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
		{"POST", "/api/bff/stock-receipts", `{"total_cost":1200,"currency":"HUF","items":[` + item + `]}`, 201, `"expires_on":"2028-04-30"`},
		{"POST", "/api/bff/stock-receipts", `{"total_cost":1200,"currency":"HUF","items":[{"variant_id":"` + id + `","quantity":3}]}`, 400, ""},
		{"POST", "/api/bff/stock-receipts", `{}`, 400, ""},
	} {
		req := httptest.NewRequest(check.method, check.path, strings.NewReader(check.body))
		req.Header.Set("Authorization", "Bearer example")
		req.Header.Set("Content-Type", "application/json")
		result := httptest.NewRecorder()
		app.server.Handler().ServeHTTP(result, req)
		if result.Code != check.status || !strings.Contains(result.Body.String(), check.contains) {
			t.Errorf("%s: %d %s", check.path, result.Code, result.Body.String())
		}
	}
}
