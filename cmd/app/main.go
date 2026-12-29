package main

import (
	"context"
	"errors"
	"inventory-concurrency/internal/bootstrap"
	"inventory-concurrency/internal/config"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"
)

func main() {

	if err := godotenv.Load(); err != nil {
		slog.Error("failed to load environment variables", "error", err)
		return
	}

	// Cria um contexto que será cancelado ao receber sinais de interrupção ou término
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,    // Capture interrupt signal (Ctrl+C)
		syscall.SIGTERM, // Capture termination signal
	)
	defer stop()

	cfg := config.Load()

	if err := bootstrap.RunHTTP(ctx, cfg); err != nil {
		if errors.Is(err, context.Canceled) {
			return
		}

		slog.Error("failed to run HTTP server", "error", err)
	}
}
