package restsender_test

import (
	"bff/internal/connector/restsender"
	"bff/internal/connector/restsender/inventory"
	"bff/internal/connector/restsender/products"
	"bff/internal/model/product"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	"github.com/prometheus/client_golang/prometheus"
)

func TestAvailabilityRejectsWrongProduct(t *testing.T) {
	productID, otherID := uuid.New(), uuid.New()
	upstream := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, req *http.Request) {
		if req.Method != http.MethodGet || req.URL.Path != "/api/inventory/availability/products/"+productID.String() || req.Header.Get("Authorization") != "Bearer example" {
			t.Errorf("unexpected request: %s %s", req.Method, req.URL)
		}
		fmt.Fprintf(writer, `{"productPublicID":"%s","availability":5}`, otherID)
	}))
	defer upstream.Close()
	sender, err := restsender.New(upstream.Client(), prometheus.NewRegistry())
	if err != nil {
		t.Fatal(err)
	}
	value, err := inventory.MustNew(sender, upstream.URL).GetAvailability(context.Background(), productID, "Bearer example")
	if err == nil || value != nil {
		t.Fatalf("received wrong product's availability: %v, %v", value, err)
	}
}

func TestUpdateProductAdminPath(t *testing.T) {
	productID := uuid.NewString()
	upstream := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, req *http.Request) {
		if req.Method != http.MethodPut || req.URL.Path != "/api/products/admin/"+productID || req.Header.Get("Authorization") != "Bearer example" {
			t.Errorf("unexpected update request: %s %s", req.Method, req.URL)
		}
		fmt.Fprintf(writer, `{"public_id":"%s"}`, productID)
	}))
	defer upstream.Close()
	client := products.MustNew(restsender.MustNew(upstream.Client(), prometheus.NewRegistry()), upstream.URL)
	if _, err := client.UpdateProduct(context.Background(), productID, product.UpdateProduct{}, "Bearer example"); err != nil {
		t.Fatal(err)
	}
}

func TestSendJSON(t *testing.T) {
	productID, packID := uuid.New(), uuid.New()
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		var payload product.CreateProduct
		if req.URL.Path != "/api/products/admin" || req.Method != http.MethodPost || req.Header.Get("Content-Type") != "application/json" || req.Header.Get("Authorization") != "Bearer example" || json.NewDecoder(req.Body).Decode(&payload) != nil || payload.Name != "Serum" || len(payload.Packs) != 1 || payload.Packs[0].Amount != 30 {
			t.Error("invalid JSON request")
		}
		w.WriteHeader(http.StatusCreated)
		fmt.Fprintf(w, `{"public_id":"%s","packs":[{"public_id":"%s"}]}`, productID, packID)
	}))
	defer upstream.Close()
	sender := restsender.MustNew(upstream.Client(), prometheus.NewRegistry())
	var create product.CreateProduct
	create.Name = "Serum"
	create.Packs = []product.PackFields{{Amount: 30, Unit: "ml", SKU: "SER30", Price: 1200}}
	result, err := products.MustNew(sender, upstream.URL).CreateProduct(context.Background(), create, "Bearer example")
	if err != nil || result.PublicID != productID || len(result.Packs) != 1 || result.Packs[0].PublicID != packID {
		t.Fatalf("result=%v err=%v", result, err)
	}
}
