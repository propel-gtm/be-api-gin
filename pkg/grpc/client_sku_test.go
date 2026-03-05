package grpc

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ecommerce/be-api-gin/internal/config"
)

func newSKUClient(baseURL string) *Clients {
	return &Clients{
		config: &config.Config{
			ListingServiceHTTPURL: baseURL,
		},
	}
}

func TestCheckSkuExists_UsesExistsKey(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/products/sku/ABC-123/exists" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"exists":true}`))
	}))
	defer srv.Close()

	client := newSKUClient(srv.URL)
	exists, err := client.CheckSkuExists(context.Background(), "ABC-123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !exists {
		t.Fatalf("expected exists=true, got false")
	}
}

func TestCheckSkuExists_FoundKeyWithoutExistsDefaultsFalse(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"found":true}`))
	}))
	defer srv.Close()

	client := newSKUClient(srv.URL)
	exists, err := client.CheckSkuExists(context.Background(), "ABC-123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if exists {
		t.Fatalf("expected exists=false when payload omits exists key")
	}
}
