package http

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"time"

	"inventory-concurrency/internal/domain/entity"
	"inventory-concurrency/internal/domain/valueobject"
	"inventory-concurrency/internal/usecase/product"
)

type CreateProductHandler struct {
	createProductUseCase *product.CreateProductUseCase
}

type createProductRequest struct {
	Name            string `json:"name"`
	InitialQuantity int32  `json:"initial_quantity"`
}

type createProductResponse struct {
	ID                string `json:"id"`
	Name              string `json:"name"`
	AvailableQuantity int32  `json:"available_quantity"`
	ReservedQuantity  int32  `json:"reserved_quantity"`
	CreatedAt         string `json:"created_at"`
	UpdatedAt         string `json:"updated_at"`
}

func NewCreateProductHandler(
	createProductUseCase *product.CreateProductUseCase,
) *CreateProductHandler {
	return &CreateProductHandler{
		createProductUseCase: createProductUseCase,
	}
}

func (h *CreateProductHandler) CreateProduct(
	w http.ResponseWriter,
	r *http.Request,
) {

	var req createProductRequest

	decoder := json.NewDecoder(
		http.MaxBytesReader(w, r.Body, 1<<20),
	)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"message": "invalid request body",
		})
		return
	}

	var extra any
	if err := decoder.Decode(&extra); err != nil && !errors.Is(err, io.EOF) {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"message": "invalid request body",
		})
		return
	} else if err == nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"message": "request body must contain only JSON object",
		})
		return
	}

	if req.Name == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"message": "name is required",
		})
		return
	}
	if req.InitialQuantity < 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"message": "initial quantity must be non-negative",
		})
		return
	}

	createProduct, err := h.createProductUseCase.Execute(
		r.Context(),
		product.CreateProductInput{
			Name:            req.Name,
			InitialQuantity: req.InitialQuantity,
		},
	)
	if err != nil {
		if errors.Is(err, valueobject.ErrInvalidProductName) ||
			errors.Is(err, valueobject.ErrInvalidQuantity) ||
			errors.Is(err, entity.ErrInvalidProduct) {
			writeJSON(w, http.StatusBadRequest, map[string]string{
				"message": "invalid product data",
			})
			return
		}

		slog.Error("create product", "error", err.Error())

		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"message": "internal server error",
		})
		return
	}

	response := createProductResponse{
		ID:                createProduct.ID().String(),
		Name:              createProduct.Name().String(),
		AvailableQuantity: createProduct.AvailableQuantity().Value(),
		ReservedQuantity:  createProduct.ReservedQuantity().Value(),
		CreatedAt:         createProduct.CreatedAt().Format(time.RFC3339),
		UpdatedAt:         createProduct.UpdatedAt().Format(time.RFC3339),
	}
	writeJSON(w, http.StatusCreated, response)
}

func writeJSON(
	w http.ResponseWriter,
	status int,
	data any,
) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		slog.Error("write JSON", "error", err.Error())
	}
}
