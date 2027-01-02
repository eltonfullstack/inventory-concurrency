package routes

import (
	"net/http"

	httphandler "inventory-concurrency/internal/handler/http"
)

func NewRouter(
	healthHandler func(http.ResponseWriter, *http.Request),
	createProductHandler *httphandler.CreateProductHandler,
	getProductHandler *httphandler.GetProductHandler,
	reserveStockHandler *httphandler.ReserveStockHandler,
	releaseStockHandler *httphandler.ReleaseStockHandler,
) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", healthHandler)
	mux.HandleFunc("POST /products", createProductHandler.CreateProduct)
	mux.HandleFunc("GET /products/{id}", getProductHandler.GetProduct)
	mux.HandleFunc("POST /products/{id}/reservations", reserveStockHandler.ReserveStock)
	mux.HandleFunc("POST /reservations/{id}/release", releaseStockHandler.ReleaseStock)

	return mux
}
