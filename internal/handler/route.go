package handler

import (
	"context"
	"encoding/json"
	"net/http"

	"kultura-logistics/internal/domain"
)

type RouteService interface {
	List(ctx context.Context) ([]domain.Route, error)
	Create(ctx context.Context, rt domain.Route) (domain.Route, error)
	Get(ctx context.Context, id int) (domain.Route, error)
	Update(ctx context.Context, id int, rt domain.Route) (domain.Route, error)
	Delete(ctx context.Context, id int) error
}

type RouteHandler struct {
	svc RouteService
}

func NewRouteHandler(svc RouteService) *RouteHandler {
	return &RouteHandler{svc: svc}
}

func (h *RouteHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /routes", h.Create)
	mux.HandleFunc("GET /routes/{id}", h.Get)
	mux.HandleFunc("GET /routes", h.List)
	mux.HandleFunc("PUT /routes/{id}", h.Update)
	mux.HandleFunc("DELETE /routes/{id}", h.Delete)
}

func decodeRoute(w http.ResponseWriter, r *http.Request) (domain.Route, bool) {
	var route domain.Route
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if err := d.Decode(&route); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json body")
		return domain.Route{}, false
	}
	if route.Origin == "" || route.Destination == "" {
		writeError(w, http.StatusBadRequest, "invalid origin or destination: must be set")
		return domain.Route{}, false
	}
	if route.DistanceKM <= 0 {
		writeError(w, http.StatusBadRequest, "invalid distance: must be greater than zero")
		return domain.Route{}, false
	}
	return route, true
}

func (h *RouteHandler) Create(w http.ResponseWriter, r *http.Request) {
	rt, ok := decodeRoute(w, r)
	if !ok {
		return
	}
	created, err := h.svc.Create(r.Context(), rt)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	WriteJSON(w, http.StatusCreated, created)
}

func (h *RouteHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	rt, err := h.svc.Get(r.Context(), id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, rt)
}

func (h *RouteHandler) List(w http.ResponseWriter, r *http.Request) {
	routes, err := h.svc.List(r.Context())
	if err != nil {
		writeStoreError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, routes)
}

func (h *RouteHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	rt, ok := decodeRoute(w, r)
	if !ok {
		return
	}
	updated, err := h.svc.Update(r.Context(), id, rt)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, updated)
}

func (h *RouteHandler) Delete(w http.ResponseWriter, r *http.Request) {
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
