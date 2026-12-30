package repository

import (
	"context"
	"inventory-concurrency/internal/domain/entity"
)

type StockRepository interface {
	Reserve(ctx context.Context, reservation *entity.Reservation) error
}
