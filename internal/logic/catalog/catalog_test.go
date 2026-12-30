package catalog

import (
	"bff/internal/connector/restsender"
	inventoryapi "bff/internal/connector/restsender/inventory"
	productapi "bff/internal/connector/restsender/products"
	inventorylogic "bff/internal/logic/inventory"
	productLogic "bff/internal/logic/product"
	"bff/internal/model"
	"bff/internal/model/product"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"testing/synctest"
	"time"

	"github.com/google/uuid"

	"github.com/prometheus/client_golang/prometheus"
)

type availabilityProbe struct {
	items  []product.ProductListItemDTO
	lookup func(context.Context, uuid.UUID) (*int, error)
}

func (probe availabilityProbe) GetProducts(context.Context, url.Values, string) (model.Page[product.ProductListItemDTO], error) {
	return model.Page[product.ProductListItemDTO]{}, fmt.Errorf("unexpected public listing")
}

func (probe availabilityProbe) GetAdminProducts(context.Context, url.Values, string) (model.Page[product.ProductListItemDTO], error) {
	return model.Page[product.ProductListItemDTO]{Items: probe.items}, nil
}

func (probe availabilityProbe) GetAdminProduct(context.Context, string, string) (product.Product, error) {
	return product.Product{}, fmt.Errorf("unexpected admin detail lookup during product listing")
}

func (probe availabilityProbe) GetProduct(context.Context, string, string) (product.Product, error) {
	return product.Product{}, fmt.Errorf("unexpected detail lookup during product listing")
}

func (probe availabilityProbe) GetAvailability(ctx context.Context, id uuid.UUID, authorization string) (*int, error) {
	return probe.lookup(ctx, id)
}

func (probe availabilityProbe) GetAdminProductPacks(context.Context, string, string) (product.ProductPack, error) {
	return product.ProductPack{}, fmt.Errorf("unexpected pack detail lookup during product listing")
}

func (probe availabilityProbe) GetPackAvailability(context.Context, uuid.UUID, string) (*int, error) {
	return nil, fmt.Errorf("unexpected pack availability lookup during product listing")
}

func TestAvailabilityBudget(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		items := make([]product.ProductListItemDTO, 12)
		for index := range items {
			items[index].PublicID = uuid.New()
		}
		started := make(chan uuid.UUID, len(items))
		probe := availabilityProbe{items: items, lookup: func(ctx context.Context, id uuid.UUID) (*int, error) {
			started <- id
			if id == items[11].PublicID {
				stock := 0
				return &stock, nil
			}
			<-ctx.Done()
			return nil, ctx.Err()
		}}
		ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
		defer cancel()
		start := time.Now()
		page, err := MustNew(probe, probe).GetProductsWithAvailability(ctx, nil, "")
		if err != nil || len(page.Items) != len(items) || time.Since(start) != 2*time.Second || len(started) != len(items) {
			t.Fatalf("elapsed=%v started=%d items=%d err=%v", time.Since(start), len(started), len(page.Items), err)
		}
		for index, item := range page.Items {
			if item.PublicID != items[index].PublicID || !matchesBudgetStock(index, item.Availability) {
				t.Fatalf("unexpected item: %+v", item)
			}
		}
	})
}

func matchesBudgetStock(index int, availability *int) bool {
	if index == 11 {
		return availability != nil && *availability == 0
	}
	return availability == nil
}

func TestConcurrentPagesRespectLimitAndCancellation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		items := make([]product.ProductListItemDTO, maxConcurrentInventoryRequests)
		started := make(chan struct{}, 2*len(items))
		probe := availabilityProbe{items: items, lookup: func(ctx context.Context, id uuid.UUID) (*int, error) {
			started <- struct{}{}
			<-ctx.Done()
			return nil, ctx.Err()
		}}
		catalog := MustNew(probe, probe)
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		results := make(chan error, 2)
		for range 2 {
			go func() { _, err := catalog.GetProductsWithAvailability(ctx, nil, ""); results <- err }()
		}
		synctest.Wait()
		if got := len(started); got != maxConcurrentInventoryRequests {
			t.Fatalf("started %d calls, want %d", got, maxConcurrentInventoryRequests)
		}
		cancel()
		for range 2 {
			if err := <-results; err != context.Canceled {
				t.Fatalf("expected cancellation, got %v", err)
			}
		}
		if len(started) != maxConcurrentInventoryRequests {
			t.Fatal("queued requests called inventory after cancellation")
		}
	})
}

func TestProductRows(t *testing.T) {
	shirtID, dressID := uuid.New(), uuid.New()
	products := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.URL.Path != "/api/products/admin" || req.URL.Query().Get("page") != "2" || req.Header.Get("Authorization") != "Bearer example" {
			t.Errorf("unexpected products request: %s", req.URL)
		}
		fmt.Fprintf(w, `{"items":[{"public_id":"%s","name":"Shirt"},{"public_id":"%s","name":"Dress"}],"page":2,"limit":2,"total":4,"total_pages":2,"has_next":false}`, shirtID, dressID)
	}))
	defer products.Close()
	inventory := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.Header.Get("Authorization") != "" {
			t.Error("Products authorization forwarded to Inventory")
		}
		switch req.URL.Path {
		case "/api/inventory/availability/products/" + shirtID.String():
			fmt.Fprintf(w, `{"productPublicID":"%s","availability":0}`, shirtID)
		case "/api/inventory/availability/products/" + dressID.String():
			w.WriteHeader(http.StatusNotFound)
		default:
			t.Errorf("unexpected inventory request: %s", req.URL)
		}
	}))
	defer inventory.Close()
	sender, err := restsender.New(products.Client(), prometheus.NewRegistry())
	if err != nil {
		t.Fatal(err)
	}
	catalog, err := New(productLogic.MustNew(productapi.MustNew(sender, products.URL)), inventorylogic.MustNew(inventoryapi.MustNew(sender, inventory.URL)))
	if err != nil {
		t.Fatal(err)
	}
	page, err := catalog.GetProductsWithAvailability(context.Background(), url.Values{"page": {"2"}}, "Bearer example")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(page)
	if err != nil {
		t.Fatal(err)
	}
	var result struct {
		Items              []map[string]any
		Page, Limit, Total int
		TotalPages         int   `json:"total_pages"`
		HasNext            *bool `json:"has_next"`
	}
	if err := json.Unmarshal(raw, &result); err != nil {
		t.Fatal(err)
	}
	if len(result.Items) != 2 || result.Page != 2 || result.Limit != 2 || result.Total != 4 || result.TotalPages != 2 || result.HasNext == nil || *result.HasNext {
		t.Fatalf("invalid page: %s", raw)
	}
	unknown, exists := result.Items[1]["availability"]
	if result.Items[0]["name"] != "Shirt" || result.Items[0]["availability"] != float64(0) || !exists || unknown != nil {
		t.Fatalf("invalid rows: %s", raw)
	}
}
