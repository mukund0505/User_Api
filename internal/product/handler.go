package product

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"user-api/internal/response"
	"user-api/internal/validator"

	"github.com/go-chi/chi/v5"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateProduct
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_BODY", "request body is not valid JSON", nil)
		return
	}

	if errs := validator.Validate(req); errs != nil {
		response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "validation failed", errs)
		return
	}

	p, err := h.service.Create(r.Context(), req)
	if err != nil {
		h.handleError(w, err)
		return
	}

	response.JSON(w, http.StatusCreated, ToProductResponse(p))
}

func (h *Handler) GetProducts(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.ParseInt(r.URL.Query().Get("page"), 10, 64)
	pageSize, _ := strconv.ParseInt(r.URL.Query().Get("page_size"), 10, 64)

	products, err := h.service.GetProducts(r.Context(), page, pageSize)
	if err != nil {
		h.handleError(w, err)
		return
	}

	out := make([]ProductResponse, 0, len(products))
	for i := range products {
		out = append(out, ToProductResponse(&products[i]))
	}

	response.JSON(w, http.StatusOK, out)
}

func (h *Handler) GetProductById(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	p, err := h.service.GetProductById(r.Context(), id)
	if err != nil {

		h.handleError(w, err)
		return
	}

	response.JSON(w, http.StatusOK, ToProductResponse(p))
}

func (h *Handler) handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrProductNotFound):
		response.Error(w, http.StatusNotFound, "PRODUCT_NOT_FOUND", err.Error(), nil)

	case errors.Is(err, ErrProductAlreadyExists):
		response.Error(w, http.StatusConflict, "PRODUCT_ALREADY_EXISTS", err.Error(), nil)

	case errors.Is(err, ErrInvalidProductID):
		response.Error(w, http.StatusBadRequest, "INVALID_PRODUCT_ID", err.Error(), nil)

	case errors.Is(err, ErrInvalidPrice):
		response.Error(w, http.StatusBadRequest, "INVALID_PRICE", err.Error(), nil)

	case errors.Is(err, ErrInvalidStock):
		response.Error(w, http.StatusBadRequest, "INVALID_STOCK", err.Error(), nil)

	case errors.Is(err, ErrProductInactive):
		response.Error(w, http.StatusForbidden, "PRODUCT_INACTIVE", err.Error(), nil)

	default:
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "something went wrong", nil)
	}
}
