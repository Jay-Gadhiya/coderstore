package product

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"coderstore/internal/httpx"
	"coderstore/internal/middleware"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	filter := ListFilter{
		ProductType: query.Get("type"),
	}

	if rawLimit := query.Get("limit"); rawLimit != "" {
		limit, err := strconv.Atoi(rawLimit)
		if err != nil {
			httpx.Error(w, http.StatusBadRequest, httpx.CodeInvalidRequest, "limit must be a valid integer")
			return
		}
		filter.Limit = limit
	}

	if rawOffset := query.Get("offset"); rawOffset != "" {
		offset, err := strconv.Atoi(rawOffset)
		if err != nil {
			httpx.Error(w, http.StatusBadRequest, httpx.CodeInvalidRequest, "offset must be a valid integer")
			return
		}
		filter.Offset = offset
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	result, err := h.service.List(ctx, filter)
	if err != nil {
		if errors.Is(err, ErrInvalidProductType) {
			httpx.Error(w, http.StatusBadRequest, CodeInvalidProductType, err.Error())
			return
		}

		slog.ErrorContext(ctx, "list products failed",
			"request_id", middleware.RequestIDFromContext(ctx),
			"err", err,
		)
		httpx.Error(w, http.StatusInternalServerError, httpx.CodeInternalError, "failed to load products")
		return
	}

	httpx.JSON(w, http.StatusOK, result)
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var input CreateInput
	if err := httpx.DecodeJSON(w, r, &input); err != nil {
		httpx.Error(w, http.StatusBadRequest, httpx.CodeInvalidRequest, err.Error())
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	created, err := h.service.Create(ctx, input)
	if err != nil {
		var validationErr *ValidationError
		if errors.As(err, &validationErr) {
			httpx.Error(w, http.StatusBadRequest, validationErr.Code, validationErr.Message)
			return
		}

		slog.ErrorContext(ctx, "create product failed",
			"request_id", middleware.RequestIDFromContext(ctx),
			"err", err,
		)
		httpx.Error(w, http.StatusInternalServerError, httpx.CodeInternalError, "failed to create product")
		return
	}

	w.Header().Set("Location", "/api/v1/products/"+created.ID)
	httpx.JSON(w, http.StatusCreated, created)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	if err := h.service.Delete(ctx, id); err != nil {
		if errors.Is(err, ErrInvalidProductID) {
			httpx.Error(w, http.StatusBadRequest, CodeInvalidProductID, err.Error())
			return
		}
		if errors.Is(err, ErrProductNotFound) {
			httpx.Error(w, http.StatusNotFound, CodeProductNotFound, err.Error())
			return
		}

		slog.ErrorContext(ctx, "delete product failed",
			"request_id", middleware.RequestIDFromContext(ctx),
			"err", err,
		)
		httpx.Error(w, http.StatusInternalServerError, httpx.CodeInternalError, "failed to delete product")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
