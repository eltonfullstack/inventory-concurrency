package http

import (
	"encoding/json"
	"errors"
	"inventory-concurrency/internal/domain/entity"
	"inventory-concurrency/internal/domain/valueobject"
	"inventory-concurrency/internal/repository"
	"inventory-concurrency/internal/usecase/reservation"
	"io"
	"log/slog"
	"net/http"
	"time"
)

type ReserveStockHandler struct {
	useCase *reservation.ReserveStockUseCase
}

func NewReserveStockHandler(
	usecase *reservation.ReserveStockUseCase,
) *ReserveStockHandler {
	return &ReserveStockHandler{
		useCase: usecase,
	}
}

type reserveStockRequest struct {
	Quantity int32 `json:"quantity"`
}

type reserveStockResponse struct {
	ID        string `json:"id"`
	ProductID string `json:"product_id"`
	Quantity  int32  `json:"quantity"`
	Status    string `json:"status"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

func (h *ReserveStockHandler) ReserveStock(
	w http.ResponseWriter,
	r *http.Request,
) {

	productID := r.PathValue("id")

	if productID == "" {
		http.Error(w, "product ID is required", http.StatusBadRequest)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // limita o corpo da requisição a 1 MB (1 MB limit)

	var request reserveStockRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields() // Disallow unknown fields in the JSON request body

	if err := decoder.Decode(&request); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	var extra any
	if err := decoder.Decode(&extra); err != nil {
		if !errors.Is(err, io.EOF) {
			http.Error(w, "request body must contain only JSON object", http.StatusBadRequest)
			return
		}
	} else {
		http.Error(w, "request body must contain only one JSON object", http.StatusBadRequest)
		return
	}

	input := reservation.ReserveStockInput{
		ProductID: productID,
		Quantity:  request.Quantity,
	}

	result, err := h.useCase.Execute(r.Context(), input)
	if err != nil {
		switch {
		case errors.Is(err, valueobject.ErrInvalidProductID):
			http.Error(w, "invalid product ID", http.StatusBadRequest)
		case errors.Is(err, valueobject.ErrInvalidQuantity),
			errors.Is(err, entity.ErrInvalidReservation):
			http.Error(w, "invalid reservation data", http.StatusBadRequest)
		case errors.Is(err, repository.ErrProductNotFound):
			http.Error(w, "product not found", http.StatusNotFound)
		case errors.Is(err, entity.ErrInsufficientStock):
			http.Error(w, "insufficient stock", http.StatusConflict)

		default:
			slog.Error(
				"failed to reserve stock",
				"error", err,
			)
			http.Error(w, "internal server error", http.StatusInternalServerError)
		}
		return
	}

	response := reserveStockResponse{
		ID:        result.ID().String(),
		ProductID: result.ProductID().String(),
		Quantity:  result.Quantity().Value(),
		Status:    result.Status().String(),
		CreatedAt: result.CreatedAt().Format(time.RFC3339),
		UpdatedAt: result.UpdatedAt().Format(time.RFC3339),
	}

	writeJSON(w, http.StatusOK, response)

}
