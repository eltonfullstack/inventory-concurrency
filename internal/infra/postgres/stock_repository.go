package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"inventory-concurrency/internal/domain/entity"
	"inventory-concurrency/internal/domain/valueobject"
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

func (r *StockRepository) Release(
	ctx context.Context,
	reservationID valueobject.ReservationID,
) error {

	if reservationID.String() == "" {
		return entity.ErrInvalidReservation
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("beginstock release transaction: %w", err)
	}

	defer func() {
		_ = tx.Rollback(context.Background())
	}()

	// 1. Busca e bloqueia a reserva
	const findQuery = `
        SELECT
            id,
            product_id,
            quantity,
            status,
            created_at,
            updated_at
        FROM reservations
        WHERE id = $1
        FOR UPDATE
    `

	var (
		id        string
		productID string
		quantity  int32
		status    string
		createdAt time.Time
		updatedAt time.Time
	)

	err = tx.QueryRow(ctx, findQuery, reservationID.String()).Scan(
		&id,
		&productID,
		&quantity,
		&status,
		&createdAt,
		&updatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return repository.ErrReservationNotFound
		}
		return fmt.Errorf("find reservation: %w", err)
	}

	// 2. Recontroi os Value Objects da reserva
	persistedID, err := valueobject.NewReservationID(id)
	if err != nil {
		return fmt.Errorf("restore reservation ID: %w", err)
	}

	persistedProductID, err := valueobject.NewProductID(productID)
	if err != nil {
		return fmt.Errorf("restore product ID: %w", err)
	}

	persistedQuantity, err := valueobject.NewQuantity(quantity)
	if err != nil {
		return fmt.Errorf("restore quantity: %w", err)
	}

	persistedStatus, err := valueobject.NewReservationStatus(status)
	if err != nil {
		return fmt.Errorf("restore reservation status: %w", err)
	}

	// Reconstrói a entidade
	reservation, err := entity.RestoreReservation(
		persistedID,
		persistedProductID,
		persistedQuantity,
		persistedStatus,
		createdAt,
		updatedAt,
	)
	if err != nil {
		return fmt.Errorf("cancel reservation: %w", err)
	}

	// 4. Aplica a regra de cancelamento do dominio
	if err := reservation.Cancel(); err != nil {
		return fmt.Errorf("cancel reservation: %w", err)
	}

	// 5. Deveolve a quantidade ao estoque disponível
	const releaseStockQuery = `
        UPDATE products
        SET
            available_quantity = available_quantity + $1,
            reserved_quantity = reserved_quantity - $1,
            updated_at = NOW()
        WHERE
            id = $2
            AND reserved_quantity >= $1
    `

	result, err := tx.Exec(
		ctx,
		releaseStockQuery,
		reservation.Quantity().Value(),
		reservation.ProductID().String(),
	)
	if err != nil {
		return fmt.Errorf("release product stock: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf(
			"release stock: reserved quantity is insufficient or product does not exist",
		)
	}

	// 6. Atualiza o status da reserva
	const updateReservationQuery = `
        UPDATE reservations
        SET
            status = $1,
            updated_at = $2
        WHERE id = $3
    `

	_, err = tx.Exec(
		ctx,
		updateReservationQuery,
		reservation.Status().String(),
		reservation.UpdatedAt(),
		reservation.ID().String(),
	)
	if err != nil {
		return fmt.Errorf("update reservation status: %w", err)
	}

	// 7. Confirma as duas alterações
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit stock release transaction: %w", err)
	}

	return nil
}
