package http

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"inventory-concurrency/internal/domain/entity"
	"inventory-concurrency/internal/domain/valueobject"
	"inventory-concurrency/internal/infra/postgres"
	"inventory-concurrency/internal/repository"
	"inventory-concurrency/internal/usecase/product"
)

type productNotFoundRepository struct {
	err error
}

func (r productNotFoundRepository) Create(context.Context, *entity.Product) error {
	return nil
}

func (r productNotFoundRepository) FindByID(context.Context, valueobject.ProductID) (*entity.Product, error) {
	return nil, r.err
}

func TestGetProductHandlerNotFound(t *testing.T) {
	tests := []struct {
		name string
		err  error
	}{
		{name: "repository error", err: repository.ErrProductNotFound},
		{name: "postgres error", err: postgres.ErrProductNotFound},
		{name: "wrapped error", err: fmt.Errorf("lookup: %w", repository.ErrProductNotFound)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := NewGetProductHandler(product.NewGetProductUseCase(productNotFoundRepository{err: tt.err}))
			req := httptest.NewRequest(http.MethodGet, "/products/123e4567-e89b-12d3-a456-426614174000", nil)
			req.SetPathValue("id", "123e4567-e89b-12d3-a456-426614174000")
			recorder := httptest.NewRecorder()

			handler.GetProduct(recorder, req)

			if recorder.Code != http.StatusNotFound {
				t.Fatalf("status = %d, want %d", recorder.Code, http.StatusNotFound)
			}
			if body := recorder.Body.String(); body != "{\"error\":\"product not found\"}\n" {
				t.Errorf("body = %q, want product not found error", body)
			}
		})
	}
}
