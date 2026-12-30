package http

import (
	"errors"
	"log/slog"
	"net/http"

	"inventory-concurrency/internal/domain/valueobject"
	"inventory-concurrency/internal/repository"
	"inventory-concurrency/internal/usecase/product"
)

type GetProductHandler struct {
	getProductUseCase *product.GetProductUseCase
}

func NewGetProductHandler(
	getProductUseCase *product.GetProductUseCase,
) *GetProductHandler {
	return &GetProductHandler{
		getProductUseCase: getProductUseCase,
	}
}

func (h *GetProductHandler) GetProduct(
	w http.ResponseWriter,
	r *http.Request,
) {

	productID := r.PathValue("id")

	if productID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "product ID is required",
		})
		return
	}

	foundProduct, err := h.getProductUseCase.Execute(
		r.Context(),
		productID,
	)
	if err != nil {
		switch {
		case errors.Is(err, valueobject.ErrInvalidProductID):
			writeJSON(w, http.StatusBadRequest, map[string]string{
				"error": "invalid product ID",
			})
		case errors.Is(err, repository.ErrProductNotFound):
			writeJSON(w, http.StatusNotFound, map[string]string{
				"error": "product not found",
			})

		default:
			slog.Error(
				"failed to get product",
				slog.String("error", err.Error()),
			)

			writeJSON(w, http.StatusInternalServerError, map[string]string{
				"error": "internal server error",
			})
		}
		return
	}

	response := createProductResponse{
		ID:                foundProduct.ID().String(),
		Name:              foundProduct.Name().String(),
		AvailableQuantity: foundProduct.AvailableQuantity().Value(),
		ReservedQuantity:  foundProduct.ReservedQuantity().Value(),
		CreatedAt:         foundProduct.CreatedAt().String(),
		UpdatedAt:         foundProduct.UpdatedAt().String(),
	}

	writeJSON(w, http.StatusOK, response)
}
