package reservation

import (
	"context"
	"fmt"
	"inventory-concurrency/internal/domain/valueobject"
	"inventory-concurrency/internal/repository"
)

type ReleaseStockUseCase struct {
	stockRepository repository.StockRepository
}

func NewReleaseStockUseCase(
	stockRepository repository.StockRepository,
) *ReleaseStockUseCase {
	return &ReleaseStockUseCase{
		stockRepository: stockRepository,
	}
}

func (uc *ReleaseStockUseCase) Execute(
	ctx context.Context,
	reservationID string,
) error {

	id, err := valueobject.NewReservationID(reservationID)
	if err != nil {
		return fmt.Errorf("create reservation ID: %w", err)
	}

	if err := uc.stockRepository.Release(ctx, id); err != nil {
		return fmt.Errorf("release stock: %w", err)
	}

	return nil
}
