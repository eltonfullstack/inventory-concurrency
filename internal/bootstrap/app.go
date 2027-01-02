package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"

	"inventory-concurrency/internal/config"
	httphandler "inventory-concurrency/internal/handler/http"
	"inventory-concurrency/internal/handler/http/routes"
	"inventory-concurrency/internal/infra/postgres"
	"inventory-concurrency/internal/usecase/product"
	"inventory-concurrency/internal/usecase/reservation"
)

func RunHTTP(ctx context.Context, cfg config.Config) error {

	slog.Info(
		"connecting to PostgreSQL",
		slog.String("database_url", cfg.DatabaseURL),
	)

	// Postgres connection setup would go here.
	pool, err := postgres.NewConnection(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("connect to postgres: %w", err)
	}
	defer pool.Close()

	productRepository := postgres.NewProductRepository(pool)
	stockRepository := postgres.NewStockRepository(pool)

	createProductUseCase := product.NewCreateProductUseCase(productRepository)
	getProductUseCase := product.NewGetProductUseCase(productRepository)
	reserveStockUseCase := reservation.NewReserveStockUseCase(stockRepository)
	releaseStockUseCase := reservation.NewReleaseStockUseCase(stockRepository)

	healthHandler := httphandler.HealthHandler

	createProductHandler := httphandler.NewCreateProductHandler(
		createProductUseCase,
	)
	getProductHandler := httphandler.NewGetProductHandler(
		getProductUseCase,
	)

	reserveStockHandler := httphandler.NewReserveStockHandler(
		reserveStockUseCase,
	)

	releaseStockHandler := httphandler.NewReleaseStockHandler(
		releaseStockUseCase,
	)

	// HTTP Router
	router := routes.NewRouter(
		healthHandler,
		createProductHandler,
		getProductHandler,
		reserveStockHandler,
		releaseStockHandler,
	)

	// HTTP Server
	addr := fmt.Sprintf(":%s", cfg.HTTPPort)

	server := &http.Server{
		Addr:              addr,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	// HTTP Listener
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("listen http: %w", err)
	}
	defer listener.Close()

	slog.Info(
		"HTTP server listening",
		slog.String("addr", addr),
	)

	errCh := make(chan error, 1)

	go func() {
		errCh <- server.Serve(listener)
	}()

	// Wait for either context cancellation or server error.
	select {
	case <-ctx.Done():
		slog.Info("shutting down HTTP server")

		shutdownCtx, cancel := context.WithTimeout(
			context.Background(),
			5*time.Second,
		)
		defer cancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			_ = server.Close()
			return fmt.Errorf("shutdown http server: %w", err)
		}

		slog.Info("HTTP server stopped")

		return nil

	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}

		return fmt.Errorf("serve http: %w", err)
	}
}
