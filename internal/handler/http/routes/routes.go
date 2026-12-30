package routes

import (
	"net/http"

	httphandler "inventory-concurrency/internal/handler/http"
)

func NewRouter(
	createProductHandler *httphandler.CreateProductHandler,
	getProductHandler *httphandler.GetProductHandler,
	reserveStockHandler *httphandler.ReserveStockHandler,
) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", httphandler.HealthHandler)
	mux.HandleFunc("POST /products", createProductHandler.CreateProduct)
	mux.HandleFunc("GET /products/{id}", getProductHandler.GetProduct)
	mux.HandleFunc("POST /products/{id}/reservations", reserveStockHandler.ReserveStock)

	return mux
}
