package postgres

import (
	"context"
	"errors"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"inventory-concurrency/internal/domain/entity"
	"inventory-concurrency/internal/domain/valueobject"
	"inventory-concurrency/internal/repository"
)

func TestStockRepositoryReserve(t *testing.T) {
	databaseURL := os.Getenv("STOCK_REPOSITORY_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("set STOCK_REPOSITORY_TEST_DATABASE_URL to run PostgreSQL integration tests")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	admin, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close()

	schema := "stock_test_" + uuid.NewString()
	schemaName := pgx.Identifier{schema}.Sanitize()
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+schemaName); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if _, err := admin.Exec(context.Background(), "DROP SCHEMA "+schemaName+" CASCADE"); err != nil {
			t.Errorf("drop test schema: %v", err)
		}
	}()

	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	config.ConnConfig.RuntimeParams["search_path"] = schema
	db, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	_, err = db.Exec(ctx, `CREATE TABLE products (
		id UUID PRIMARY KEY,
		available_quantity INTEGER NOT NULL,
		reserved_quantity INTEGER NOT NULL,
		updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	)`)
	if err != nil {
		t.Fatal(err)
	}

	productID := uuid.NewString()
	if _, err := db.Exec(ctx, "INSERT INTO products (id, available_quantity, reserved_quantity) VALUES ($1, 10, 0)", productID); err != nil {
		t.Fatal(err)
	}
	newReservation := func(id string, quantity int32) *entity.Reservation {
		t.Helper()
		reservationID, err := valueobject.NewReservationID(uuid.NewString())
		if err != nil {
			t.Fatal(err)
		}
		productID, err := valueobject.NewProductID(id)
		if err != nil {
			t.Fatal(err)
		}
		q, err := valueobject.NewQuantity(quantity)
		if err != nil {
			t.Fatal(err)
		}
		reservation, err := entity.NewReservation(reservationID, productID, q)
		if err != nil {
			t.Fatal(err)
		}
		return reservation
	}

	repo := NewStockRepository(db)
	if err := repo.Reserve(ctx, nil); !errors.Is(err, entity.ErrInvalidReservation) {
		t.Fatalf("nil reservation: got %v", err)
	}
	if err := repo.Reserve(ctx, newReservation(uuid.NewString(), 1)); !errors.Is(err, repository.ErrProductNotFound) {
		t.Fatalf("missing product: got %v", err)
	}
	if err := repo.Reserve(ctx, newReservation(productID, 11)); !errors.Is(err, entity.ErrInsufficientStock) {
		t.Fatalf("insufficient stock: got %v", err)
	}

	const attempts = 20
	reservations := make([]*entity.Reservation, attempts)
	for i := range reservations {
		reservations[i] = newReservation(productID, 1)
	}
	results := make(chan error, attempts)
	var wg sync.WaitGroup
	for _, reservation := range reservations {
		wg.Add(1)
		go func(reservation *entity.Reservation) {
			defer wg.Done()
			results <- repo.Reserve(ctx, reservation)
		}(reservation)
	}
	wg.Wait()
	close(results)

	var success, insufficient int
	for err := range results {
		switch {
		case err == nil:
			success++
		case errors.Is(err, entity.ErrInsufficientStock):
			insufficient++
		default:
			t.Errorf("reserve: %v", err)
		}
	}
	if success != 10 || insufficient != 10 {
		t.Errorf("got %d successful and %d insufficient reservations, want 10 each", success, insufficient)
	}

	var available, reserved int
	if err := db.QueryRow(ctx, "SELECT available_quantity, reserved_quantity FROM products WHERE id = $1", productID).Scan(&available, &reserved); err != nil {
		t.Fatal(err)
	}
	if available != 0 || reserved != 10 {
		t.Errorf("got available=%d reserved=%d, want 0 and 10", available, reserved)
	}
}
