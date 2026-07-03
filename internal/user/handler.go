package user

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"user-api/internal/middleware"
	"user-api/internal/response"
	"user-api/internal/validator"
)

// Handler only knows HTTP: decode request, validate shape, call service,
// translate the result (or error) into a response. No MongoDB. No bcrypt.
type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_BODY", "request body is not valid JSON", nil)
		return
	}

	if errs := validator.Validate(req); errs != nil {
		response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "validation failed", errs)
		return
	}

	u, err := h.service.Register(r.Context(), req)
	if err != nil {
		h.handleError(w, err)
		return
	}

	response.JSON(w, http.StatusCreated, ToUserResponse(u))
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_BODY", "request body is not valid JSON", nil)
		return
	}

	if errs := validator.Validate(req); errs != nil {
		response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "validation failed", errs)
		return
	}

	token, u, err := h.service.Login(r.Context(), req)
	if err != nil {
		h.handleError(w, err)
		return
	}

	response.JSON(w, http.StatusOK, AuthResponse{
		AccessToken: token,
		User:        ToUserResponse(u),
	})
}

// GetMe reads the user ID injected by the Auth middleware — this is the
// pattern every protected, "current user" style endpoint will follow.
func (h *Handler) GetMe(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())

	u, err := h.service.GetByID(r.Context(), userID)
	if err != nil {
		h.handleError(w, err)
		return
	}

	response.JSON(w, http.StatusOK, ToUserResponse(u))
}

func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	u, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		h.handleError(w, err)
		return
	}

	response.JSON(w, http.StatusOK, ToUserResponse(u))
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.ParseInt(r.URL.Query().Get("page"), 10, 64)
	pageSize, _ := strconv.ParseInt(r.URL.Query().Get("page_size"), 10, 64)

	users, err := h.service.List(r.Context(), page, pageSize)
	if err != nil {
		h.handleError(w, err)
		return
	}

	out := make([]UserResponse, 0, len(users))
	for i := range users {
		out = append(out, ToUserResponse(&users[i]))
	}

	response.JSON(w, http.StatusOK, out)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var req UpdateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_BODY", "request body is not valid JSON", nil)
		return
	}

	if errs := validator.Validate(req); errs != nil {
		response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "validation failed", errs)
		return
	}

	u, err := h.service.Update(r.Context(), id, req)
	if err != nil {
		h.handleError(w, err)
		return
	}

	response.JSON(w, http.StatusOK, ToUserResponse(u))
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	if err := h.service.Delete(r.Context(), id); err != nil {
		h.handleError(w, err)
		return
	}

	response.JSON(w, http.StatusNoContent, nil)
}

// --- Aggregation endpoints (admin-style stats) ---

func (h *Handler) RoleStats(w http.ResponseWriter, r *http.Request) {
	stats, err := h.service.RoleStats(r.Context())
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, stats)
}

func (h *Handler) SignupTrend(w http.ResponseWriter, r *http.Request) {
	days, _ := strconv.Atoi(r.URL.Query().Get("days"))

	trend, err := h.service.SignupTrend(r.Context(), days)
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, trend)
}

// handleError maps domain (sentinel) errors from the service to HTTP status
// codes. This is the single place that translation happens — handlers above
// stay free of switch statements on error type.
func (h *Handler) handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrEmailAlreadyExists):
		response.Error(w, http.StatusConflict, "EMAIL_EXISTS", err.Error(), nil)
	case errors.Is(err, ErrUserNotFound):
		response.Error(w, http.StatusNotFound, "USER_NOT_FOUND", err.Error(), nil)
	case errors.Is(err, ErrInvalidCredentials):
		response.Error(w, http.StatusUnauthorized, "INVALID_CREDENTIALS", err.Error(), nil)
	case errors.Is(err, ErrInvalidUserID):
		response.Error(w, http.StatusBadRequest, "INVALID_ID", err.Error(), nil)
	default:
		response.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "something went wrong", nil)
	}
}
