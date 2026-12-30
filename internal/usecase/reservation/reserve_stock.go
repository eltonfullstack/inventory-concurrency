package reservation

import (
	"context"
	"fmt"
	"inventory-concurrency/internal/domain/entity"
	"inventory-concurrency/internal/domain/valueobject"
	"inventory-concurrency/internal/repository"

	"github.com/google/uuid"
)

type ReserveStockInput struct {
	ProductID string
	Quantity  int32
}

type ReserveStockUseCase struct {
	stockRepository repository.StockRepository
}

func NewReserveStockUseCase(stockRepository repository.StockRepository) *ReserveStockUseCase {
	return &ReserveStockUseCase{
		stockRepository: stockRepository,
	}
}

func (uc *ReserveStockUseCase) Execute(
	ctx context.Context,
	input ReserveStockInput,
) (*entity.Reservation, error) {

	productID, err := valueobject.NewProductID(input.ProductID)
	if err != nil {
		return nil, fmt.Errorf("create product ID: %w", err)
	}

	quantity, err := valueobject.NewQuantity(input.Quantity)
	if err != nil {
		return nil, fmt.Errorf("create reservation quantity: %w", err)
	}

	if quantity.IsZero() {
		return nil, entity.ErrInvalidReservation
	}

	reservationID, err := valueobject.NewReservationID(uuid.NewString())
	if err != nil {
		return nil, fmt.Errorf("create reservation ID: %w", err)
	}

	reservation, err := entity.NewReservation(
		reservationID,
		productID,
		quantity,
	)
	if err != nil {
		return nil, fmt.Errorf("create reservation entity: %w", err)
	}

	if err := uc.stockRepository.Reserve(ctx, reservation); err != nil {
		return nil, fmt.Errorf("reserve stock: %w", err)
	}

	return reservation, nil
}
