package repository

import (
	"context"
	"inventory-concurrency/internal/domain/entity"
	"inventory-concurrency/internal/domain/valueobject"
)

type ProductRepository interface {
	Create(ctx context.Context, product *entity.Product) error
	FindByID(ctx context.Context, id valueobject.ProductID) (*entity.Product, error)
}
