package product

import (
	"context"
	"fmt"
	"inventory-concurrency/internal/domain/entity"
	"inventory-concurrency/internal/domain/valueobject"
	"inventory-concurrency/internal/repository"

	"github.com/google/uuid"
)

type CreateProductInput struct {
	Name            string
	InitialQuantity int32
}

type CreateProductUseCase struct {
	productRepository repository.ProductRepository
}

func NewCreateProductUseCase(
	productRepository repository.ProductRepository,
) *CreateProductUseCase {
	return &CreateProductUseCase{
		productRepository: productRepository,
	}
}

func (uc *CreateProductUseCase) Execute(
	ctx context.Context,
	input CreateProductInput,
) (*entity.Product, error) {

	productID, err := valueobject.NewProductID(uuid.NewString())
	if err != nil {
		return nil, fmt.Errorf("create product ID: %w", err)
	}

	productName, err := valueobject.NewProductName(input.Name)
	if err != nil {
		return nil, fmt.Errorf("create product name_: %w", err)
	}

	initialQuantity, err := valueobject.NewQuantity(input.InitialQuantity)
	if err != nil {
		return nil, fmt.Errorf("create initial quantoty: %w", err)
	}

	newProduct, err := entity.NewProduct(
		productID,
		productName,
		initialQuantity,
	)
	if err != nil {
		return nil, fmt.Errorf("create product entity: %w", err)
	}

	if err := uc.productRepository.Create(ctx, newProduct); err != nil {
		return nil, fmt.Errorf("persist product: %w", err)
	}

	return newProduct, nil

}
