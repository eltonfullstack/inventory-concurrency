package http

import (
	"errors"
	"log/slog"
	"net/http"

	"inventory-concurrency/internal/domain/entity"
	"inventory-concurrency/internal/domain/valueobject"
	"inventory-concurrency/internal/repository"
	"inventory-concurrency/internal/usecase/reservation"
)

type ReleaseStockHandler struct {
	useCase *reservation.ReleaseStockUseCase
}

func NewReleaseStockHandler(
	useCase *reservation.ReleaseStockUseCase,
) *ReleaseStockHandler {
	return &ReleaseStockHandler{
		useCase: useCase,
	}
}

func (h *ReleaseStockHandler) ReleaseStock(
	w http.ResponseWriter,
	r *http.Request,
) {

	reservationID := r.PathValue("id")

	if err := h.useCase.Execute(r.Context(), reservationID); err != nil {
		switch {
		case errors.Is(err, valueobject.ErrInvalidReservationID),
			errors.Is(err, entity.ErrInvalidReservation):
			http.Error(w, "invalid reservationID", http.StatusBadRequest)

		case errors.Is(err, repository.ErrReservationNotFound):
			http.Error(w, "reservation not found", http.StatusNotFound)

		case errors.Is(err, entity.ErrInvalidReservationTransition):
			http.Error(w, "reservationcannot be released in its current status", http.StatusConflict)

		default:
			slog.Error(
				"failed to release stock",
				"reservation_id", reservationID,
				"error", err,
			)
			http.Error(w, "internal server error", http.StatusInternalServerError)
		}

		return
	}

	w.WriteHeader(http.StatusNoContent)
}
