package product

import (
	"context"
	"fmt"

	"inventory-concurrency/internal/domain/entity"
	"inventory-concurrency/internal/domain/valueobject"
	"inventory-concurrency/internal/repository"
)

type GetProductUseCase struct {
	productRepository repository.ProductRepository
}

func NewGetProductUseCase(
	productRepository repository.ProductRepository,
) *GetProductUseCase {
	return &GetProductUseCase{
		productRepository: productRepository,
	}
}

func (uc *GetProductUseCase) Execute(
	ctx context.Context,
	id string,
) (*entity.Product, error) {

	productID, err := valueobject.NewProductID(id)
	if err != nil {
		return nil, fmt.Errorf("create product ID: %w", err)
	}

	foundProduct, err := uc.productRepository.FindByID(
		ctx,
		productID,
	)
	if err != nil {
		return nil, fmt.Errorf("find product: %w", err)
	}

	return foundProduct, nil
}
