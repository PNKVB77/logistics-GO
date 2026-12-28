package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"kultura-logistics/internal/domain"
)

type OrderService interface {
	List(ctx context.Context, status string) ([]domain.Order, error)
	Create(ctx context.Context, ord domain.Order) (domain.Order, error)
	Get(ctx context.Context, id int) (domain.Order, error)
	Update(ctx context.Context, id int, ord domain.Order) (domain.Order, error)
	Delete(ctx context.Context, id int) error
}

type OrderHandler struct {
	svc OrderService
}

func NewOrderHandler(svc OrderService) *OrderHandler {
	return &OrderHandler{svc: svc}
}

func (h *OrderHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /orders", h.Create)
	mux.HandleFunc("GET /orders/{id}", h.Get)
	mux.HandleFunc("GET /orders", h.List)
	mux.HandleFunc("PUT /orders/{id}", h.Update)
	mux.HandleFunc("DELETE /orders/{id}", h.Delete)
}

func decodeOrder(w http.ResponseWriter, r *http.Request) (domain.Order, bool) {
	var order domain.Order
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if err := d.Decode(&order); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json body")
		return domain.Order{}, false
	}
	if strings.TrimSpace(order.CargoName) == "" {
		writeError(w, http.StatusBadRequest, "cargo name is required")
		return domain.Order{}, false
	}
	if order.WeightTons <= 0 {
		writeError(w, http.StatusBadRequest, "weight tons must be set and greater than zero")
		return domain.Order{}, false
	}
	if order.OrderDate.IsZero() {
		writeError(w, http.StatusBadRequest, "order date is required")
		return domain.Order{}, false
	}
	if order.RouteID <= 0 {
		writeError(w, http.StatusBadRequest, "route id is required")
		return domain.Order{}, false
	}
	return order, true
}

func (h *OrderHandler) Create(w http.ResponseWriter, r *http.Request) {
	order, ok := decodeOrder(w, r)
	if !ok {
		return
	}
	created, err := h.svc.Create(r.Context(), order)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	WriteJSON(w, http.StatusCreated, created)
}

func (h *OrderHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	order, err := h.svc.Get(r.Context(), id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, order)
}

func (h *OrderHandler) List(w http.ResponseWriter, r *http.Request) {
	orders, err := h.svc.List(r.Context(), r.URL.Query().Get("status"))
	if err != nil {
		writeStoreError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, orders)
}

func (h *OrderHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	order, ok := decodeOrder(w, r)
	if !ok {
		return
	}
	updated, err := h.svc.Update(r.Context(), id, order)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, updated)
}

func (h *OrderHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	if err := h.svc.Delete(r.Context(), id); err != nil {
		writeStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
