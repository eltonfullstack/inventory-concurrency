package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"inventory-concurrency/internal/domain/entity"
	"inventory-concurrency/internal/repository"
)

type StockRepository struct {
	db *pgxpool.Pool
}

var _ repository.StockRepository = (*StockRepository)(nil)

func NewStockRepository(db *pgxpool.Pool) repository.StockRepository {
	return &StockRepository{
		db: db,
	}
}

func (r *StockRepository) Reserve(
	ctx context.Context,
	reservation *entity.Reservation,
) error {
	if reservation == nil ||
		reservation.ProductID().String() == "" ||
		reservation.Quantity().IsZero() {
		return entity.ErrInvalidReservation
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin stock reservation transaction: %w", err)
	}

	defer func() {
		_ = tx.Rollback(context.Background())
	}()

	const updateQuery = `
		UPDATE products
		SET
			available_quantity = available_quantity - $1,
			reserved_quantity = reserved_quantity + $1,
			updated_at = NOW()
		WHERE
			id = $2
			AND available_quantity >= $1
	`

	result, err := tx.Exec(
		ctx,
		updateQuery,
		reservation.Quantity().Value(),
		reservation.ProductID().String(),
	)
	if err != nil {
		return fmt.Errorf("update product stock: %w", err)
	}

	if result.RowsAffected() == 0 {
		var exists bool

		err := tx.QueryRow(
			ctx,
			`SELECT EXISTS (
				SELECT 1 FROM products WHERE id = $1
			)`,
			reservation.ProductID().String(),
		).Scan(&exists)

		if err != nil {
			return fmt.Errorf("check product existence: %w", err)
		}

		if !exists {
			return repository.ErrProductNotFound
		}

		return entity.ErrInsufficientStock
	}

	const insertQuery = `
		INSERT INTO reservations (
			id,
			product_id,
			quantity,
			status,
			created_at,
			updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6)
	`

	_, err = tx.Exec(
		ctx,
		insertQuery,
		reservation.ID().String(),
		reservation.ProductID().String(),
		reservation.Quantity().Value(),
		reservation.Status().String(),
		reservation.CreatedAt(),
		reservation.UpdatedAt(),
	)
	if err != nil {
		return fmt.Errorf("insert reservation: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit stock reservation transaction: %w", err)
	}

	return nil
}
