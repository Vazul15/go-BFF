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

func TestSendJSON(t *testing.T) {
	productID, variantID := uuid.New(), uuid.New()
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		var payload product.Product
		if req.URL.Path != "/api/products" || req.Method != http.MethodPost || req.Header.Get("Content-Type") != "application/json" || req.Header.Get("Authorization") != "Bearer example" || json.NewDecoder(req.Body).Decode(&payload) != nil || payload.Name != "shirt" {
			t.Error("invalid JSON request")
		}
		w.WriteHeader(http.StatusCreated)
		fmt.Fprintf(w, `{"public_id":"%s","variants":[{"public_id":"%s"}]}`, productID, variantID)
	}))
	defer upstream.Close()
	sender := restsender.MustNew(upstream.Client(), prometheus.NewRegistry())
	var create product.Product
	create.Name = "shirt"
	result, err := products.MustNew(sender, upstream.URL).CreateProduct(context.Background(), create, "Bearer example")
	if err != nil || result.PublicID != productID || len(result.Variants) != 1 || result.Variants[0].PublicID != variantID {
		t.Fatalf("result=%v err=%v", result, err)
	}
}
