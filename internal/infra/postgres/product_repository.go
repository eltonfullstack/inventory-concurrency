package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"inventory-concurrency/internal/domain/entity"
	"inventory-concurrency/internal/domain/valueobject"
	domainrepository "inventory-concurrency/internal/repository"
)

var (
	ErrProductNotFound = domainrepository.ErrProductNotFound
	ErrProductConflict = errors.New("product conflict")
)

type ProductRepository struct {
	db *pgxpool.Pool
}

var _ domainrepository.ProductRepository = (*ProductRepository)(nil)

func NewProductRepository(db *pgxpool.Pool) domainrepository.ProductRepository {
	return &ProductRepository{
		db: db,
	}
}

func (r *ProductRepository) Create(
	ctx context.Context,
	product *entity.Product,
) error {
	query := `
		INSERT INTO products (
			id,
			name,
			available_quantity,
			reserved_quantity,
			created_at,
			updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6)
	`

	_, err := r.db.Exec(
		ctx,
		query,
		product.ID().String(),
		product.Name().String(),
		product.AvailableQuantity().Value(),
		product.ReservedQuantity().Value(),
		product.CreatedAt(),
		product.UpdatedAt(),
	)
	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ErrProductConflict
		}

		return fmt.Errorf("create product: %w", err)
	}

	return nil
}

func (r *ProductRepository) FindByID(
	ctx context.Context,
	id valueobject.ProductID,
) (*entity.Product, error) {
	query := `
		SELECT
			id,
			name,
			available_quantity,
			reserved_quantity,
			created_at,
			updated_at
		FROM products
		WHERE id = $1
	`

	var (
		productID         string
		name              string
		availableQuantity int32
		reservedQuantity  int32
		createdAt         time.Time
		updatedAt         time.Time
	)

	err := r.db.QueryRow(ctx, query, id.String()).Scan(
		&productID,
		&name,
		&availableQuantity,
		&reservedQuantity,
		&createdAt,
		&updatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrProductNotFound
		}

		return nil, fmt.Errorf("find product by ID: %w", err)
	}

	productIDVO, err := valueobject.NewProductID(productID)
	if err != nil {
		return nil, fmt.Errorf("reconstruct product ID: %w", err)
	}

	nameVO, err := valueobject.NewProductName(name)
	if err != nil {
		return nil, fmt.Errorf("reconstruct product name: %w", err)
	}

	availableVO, err := valueobject.NewQuantity(availableQuantity)
	if err != nil {
		return nil, fmt.Errorf("reconstruct available quantity: %w", err)
	}

	reservedVO, err := valueobject.NewQuantity(reservedQuantity)
	if err != nil {
		return nil, fmt.Errorf("reconstruct reserved quantity: %w", err)
	}

	product, err := entity.RestoreProduct(
		productIDVO,
		nameVO,
		availableVO,
		reservedVO,
		createdAt,
		updatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("restore product: %w", err)
	}

	return product, nil
}
