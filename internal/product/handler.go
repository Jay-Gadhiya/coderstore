package product

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strconv"
	"time"

	"coderstore/internal/httpx"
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
			httpx.Error(w, http.StatusBadRequest, "limit must be a valid integer")
			return
		}
		filter.Limit = limit
	}

	if rawOffset := query.Get("offset"); rawOffset != "" {
		offset, err := strconv.Atoi(rawOffset)
		if err != nil {
			httpx.Error(w, http.StatusBadRequest, "offset must be a valid integer")
			return
		}
		filter.Offset = offset
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	result, err := h.service.List(ctx, filter)
	if err != nil {
		if errors.Is(err, ErrInvalidProductType) {
			httpx.Error(w, http.StatusBadRequest, err.Error())
			return
		}

		log.Printf("list products error: %v", err)
		httpx.Error(w, http.StatusInternalServerError, "failed to load products")
		return
	}

	httpx.JSON(w, http.StatusOK, result)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	if err := h.service.Delete(ctx, id); err != nil {
		if errors.Is(err, ErrInvalidProductID) {
			httpx.Error(w, http.StatusBadRequest, err.Error())
			return
		}
		if errors.Is(err, ErrProductNotFound) {
			httpx.Error(w, http.StatusNotFound, err.Error())
			return
		}

		log.Printf("delete product error: %v", err)
		httpx.Error(w, http.StatusInternalServerError, "failed to delete product")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
