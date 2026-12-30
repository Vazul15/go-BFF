package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestManagementListeners(t *testing.T) {
	business, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer business.Close()
	management, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("PORT", fmt.Sprint(business.Addr().(*net.TCPAddr).Port))
	t.Setenv("MANAGEMENT_ADDR", management.Addr().String())
	if err := management.Close(); err != nil {
		t.Fatal(err)
	}
	if err := business.Close(); err != nil {
		t.Fatal(err)
	}
	application, err := Init()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- Entry(ctx, application) }()
	defer func() {
		cancel()
		select {
		case err := <-done:
			if err != nil {
				t.Error(err)
			}
		case <-time.After(3 * time.Second):
			t.Error("listeners did not stop")
		}
	}()
	client := &http.Client{Timeout: time.Second}
	deadline := time.Now().Add(2 * time.Second)
	for {
		response, err := client.Get("http://" + management.Addr().String() + "/readyz")
		if err == nil {
			response.Body.Close()
			if response.StatusCode == http.StatusOK {
				break
			}
		}
		if time.Now().After(deadline) {
			t.Fatal("business listener did not become ready")
		}
		time.Sleep(10 * time.Millisecond)
	}
	for _, check := range []struct {
		listener net.Listener
		path     string
		code     int
	}{
		{management, "/livez", 200}, {management, "/readyz", 200}, {business, "/livez", 404}, {business, "/readyz", 404}, {business, "/metrics", 404},
		{business, "/api/bff/products/not-a-uuid", 400}, {management, "/api/bff/products/not-a-uuid", 404}, {management, "/metrics", 200},
	} {
		response, err := client.Get("http://" + check.listener.Addr().String() + check.path)
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(response.Body)
		response.Body.Close()
		if err != nil || response.StatusCode != check.code {
			t.Fatalf("%s: %d, %v", check.path, response.StatusCode, err)
		}
		if check.path == "/metrics" && check.code == 200 && !strings.Contains(string(body), `route="/api/bff/products/:public_id"`) {
			t.Fatal("business route missing from metrics")
		}
	}
}

func adminCatalogUpstream(t *testing.T, productID string, product map[string]any) http.HandlerFunc {
	return func(writer http.ResponseWriter, req *http.Request) {
		switch req.URL.Path {
		case "/api/products/admin":
			if req.Header.Get("Authorization") != "Bearer example" {
				http.Error(writer, "unauthorized", http.StatusUnauthorized)
				return
			}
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
	}
}

func TestAdminProductRoute(t *testing.T) {
	const productID = "550e8400-e29b-41d4-a716-446655440000"
	product := map[string]any{
		"public_id": productID, "name": "Face serum", "slug": "face-serum", "brand": "Example",
		"category": "skincare", "skin_types": []any{"dry"}, "from_price": float64(1200),
		"currency": "HUF", "main_image_url": "/serum.jpg",
	}
	upstream := httptest.NewServer(adminCatalogUpstream(t, productID, product))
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
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.Header.Set("Authorization", "Bearer example")
		application.server.Handler().ServeHTTP(response, req)
		return response
	}
	const path = "/api/bff/products-detailed"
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

func productPackAvailabilityUpstream(t *testing.T, packID string, inventoryStatus int) http.HandlerFunc {
	t.Helper()
	return func(writer http.ResponseWriter, req *http.Request) {
		writer.Header().Set("Content-Type", "application/json")
		switch req.Method + " " + req.URL.Path {
		case "GET /api/products/admin/packs/" + packID:
			if got := req.Header.Get("Authorization"); got != "Bearer example" {
				t.Errorf("Products authorization = %q", got)
			}
			fmt.Fprintf(writer, `{"public_id":%q,"version":5}`, packID)
		case "GET /api/inventory/availability/packs/" + packID:
			if req.Header.Get("Authorization") != "" {
				t.Error("Inventory received Products authorization")
			}
			writer.WriteHeader(inventoryStatus)
			if inventoryStatus == http.StatusOK {
				fmt.Fprintf(writer, `{"packPublicID":%q,"availability":0}`, packID)
			}
		default:
			t.Errorf("unexpected upstream request: %s %s", req.Method, req.URL.Path)
			http.NotFound(writer, req)
		}
	}
}

func TestProductPackAvailabilityRoute(t *testing.T) {
	const packID = "550e8400-e29b-41d4-a716-446655440000"
	for _, test := range []struct {
		name             string
		inventoryStatus  int
		wantAvailability string
	}{
		{"zero stock", http.StatusOK, "0"},
		{"unknown stock", http.StatusNotFound, "null"},
		{"inventory failure", http.StatusServiceUnavailable, "null"},
	} {
		t.Run(test.name, func(t *testing.T) {
			upstream := httptest.NewServer(productPackAvailabilityUpstream(t, packID, test.inventoryStatus))
			defer upstream.Close()
			t.Setenv("PRODUCTS_API_URL", upstream.URL)
			t.Setenv("INVENTORY_API_URL", upstream.URL)
			application, err := Init()
			if err != nil {
				t.Fatal(err)
			}
			application.router.Register(application.server.Router())
			response := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/api/bff/availability/packs/"+packID, nil)
			req.Header.Set("Authorization", "Bearer example")
			application.server.Handler().ServeHTTP(response, req)

			var result struct {
				Pack struct {
					PublicID string `json:"public_id"`
					Version  int    `json:"version"`
				} `json:"product_pack"`
				Availability json.RawMessage `json:"availability"`
			}
			if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil || response.Code != http.StatusOK ||
				result.Pack.PublicID != packID || result.Pack.Version != 5 || string(result.Availability) != test.wantAvailability {
				t.Fatalf("unexpected response: %d %s", response.Code, response.Body)
			}
		})
	}
}

func TestProductsRouteUsesOnlyPublicProducts(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, req *http.Request) {
		if req.Method != http.MethodGet || req.URL.Path != "/api/products" || req.URL.Query().Get("page") != "2" {
			t.Errorf("unexpected upstream request: %s %s", req.Method, req.URL)
			http.NotFound(writer, req)
			return
		}
		fmt.Fprint(writer, `{"items":[{"name":"Serum"}],"page":2}`)
	}))
	defer upstream.Close()
	t.Setenv("PRODUCTS_API_URL", upstream.URL)
	t.Setenv("INVENTORY_API_URL", upstream.URL)
	application, err := Init()
	if err != nil {
		t.Fatal(err)
	}
	application.router.Register(application.server.Router())
	response := httptest.NewRecorder()
	application.server.Handler().ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/bff/products?page=2", nil))
	var page struct {
		Items []map[string]any
		Page  int
	}
	if err := json.Unmarshal(response.Body.Bytes(), &page); err != nil || response.Code != http.StatusOK || page.Page != 2 || len(page.Items) != 1 || page.Items[0]["name"] != "Serum" {
		t.Fatalf("unexpected public list: %d %s", response.Code, response.Body)
	}
	if _, exists := page.Items[0]["availability"]; exists {
		t.Fatal("public list unexpectedly contains availability")
	}
}

func TestLocalAddinDefaults(t *testing.T) {
	t.Setenv("PRODUCTS_API_URL", "")
	t.Setenv("INVENTORY_API_URL", "")
	t.Setenv("MANAGEMENT_ADDR", "")
	t.Setenv("TLS_TRUST_STORE_PATH", "/etc/bff/ca.pem")
	cfg, err := loadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ManagementAddress != ":9090" || cfg.TLSTrustStorePath != "/etc/bff/ca.pem" {
		t.Fatalf("unexpected cmd settings: %q, %q", cfg.ManagementAddress, cfg.TLSTrustStorePath)
	}
	sender := cfg.senderCfg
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
