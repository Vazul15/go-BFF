package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestAdminProductRoute(t *testing.T) {
	const productID = "550e8400-e29b-41d4-a716-446655440000"
	product := map[string]any{
		"public_id": productID, "name": "Face serum", "slug": "face-serum", "brand": "Example",
		"category": "skincare", "skin_types": []any{"dry"}, "from_price": float64(1200),
		"currency": "HUF", "main_image_url": "/serum.jpg",
	}
	upstream := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, req *http.Request) {
		switch req.URL.Path {
		case "/api/products":
			if req.URL.Query().Get("page") == "bad" {
				http.Error(writer, "private upstream error", 400)
				return
			}
			if req.URL.Query().Get("skin_type") != "dry" {
				t.Error("skin_type filter not forwarded")
			}
			if err := json.NewEncoder(writer).Encode(map[string]any{
				"items": []map[string]any{product}, "page": 1, "total": 1, "limit": 20, "total_pages": 1, "has_next": false,
			}); err != nil {
				t.Error(err)
			}
		case "/api/inventory/availability/products/" + productID:
			fmt.Fprintf(writer, `{"productPublicID":"%s","availability":7}`, productID)
		default:
			http.NotFound(writer, req)
		}
	}))
	defer upstream.Close()
	t.Setenv("PRODUCTS_API_URL", upstream.URL)
	t.Setenv("INVENTORY_API_URL", upstream.URL)
	application, err := Init()
	if err != nil {
		t.Fatal(err)
	}
	application.router.Register(application.server.Router())
	request := func(path string) *httptest.ResponseRecorder {
		response := httptest.NewRecorder()
		application.server.Handler().ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
		return response
	}
	const path = "/api/bff/products"
	response := request(path + "?skin_type=dry")
	var page struct {
		Items []map[string]any
	}
	if err := json.Unmarshal(response.Body.Bytes(), &page); err != nil || response.Code != 200 || len(page.Items) != 1 || page.Items[0]["availability"] != float64(7) {
		t.Fatalf("unexpected response: %d %s", response.Code, response.Body)
	}
	delete(page.Items[0], "availability")
	if !reflect.DeepEqual(page.Items[0], product) {
		t.Fatalf("%s: product fields changed: %s", path, response.Body)
	}
	bad := request(path + "?page=bad")
	if bad.Code != 400 || bad.Body.String() != `{"message":"Bad Request"}` {
		t.Fatalf("unexpected error: %d %s", bad.Code, bad.Body)
	}
}

func TestLocalAddinDefaults(t *testing.T) {
	t.Setenv("PRODUCTS_API_URL", "")
	t.Setenv("INVENTORY_API_URL", "")
	sender := loadConfig().sender
	if sender.ProductsURL != "http://localhost:8080" || sender.InventoryURL != "http://localhost:8090" {
		t.Fatalf("unexpected local addin URLs: %q, %q", sender.ProductsURL, sender.InventoryURL)
	}
}

func TestInitRejectsInvalidAddinURL(t *testing.T) {
	t.Setenv("PRODUCTS_API_URL", "http://products:8080")
	for _, address := range []string{"inventory:8090", "http://inventory:8090?debug=1"} {
		t.Setenv("INVENTORY_API_URL", address)
		if _, err := Init(); err == nil {
			t.Fatalf("Init accepted inventory address %q", address)
		}
	}
}
