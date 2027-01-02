package repository

import (
	"context"
	"inventory-concurrency/internal/domain/entity"
	"inventory-concurrency/internal/domain/valueobject"
)

type StockRepository interface {
	Reserve(ctx context.Context, reservation *entity.Reservation) error
	Release(ctx context.Context, reservationID valueobject.ReservationID) error
}
