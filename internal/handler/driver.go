package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"

	"kultura-logistics/internal/domain"
)

type DriverService interface {
	List(ctx context.Context) ([]domain.Driver, error)
	Create(ctx context.Context, d domain.Driver) (domain.Driver, error)
	Get(ctx context.Context, id int) (domain.Driver, error)
	Update(ctx context.Context, id int, d domain.Driver) (domain.Driver, error)
	Delete(ctx context.Context, id int) error
}

type DriverHandler struct {
	svc DriverService
}

func NewDriverHandler(svc DriverService) *DriverHandler {
	return &DriverHandler{svc: svc}
}

func (h *DriverHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /drivers", h.Create)
	mux.HandleFunc("GET /drivers/{id}", h.Get)
	mux.HandleFunc("GET /drivers", h.List)
	mux.HandleFunc("PUT /drivers/{id}", h.Update)
	mux.HandleFunc("DELETE /drivers/{id}", h.Delete)
}

func decodeDriver(w http.ResponseWriter, r *http.Request) (domain.Driver, bool) {
	var driver domain.Driver
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if err := d.Decode(&driver); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return domain.Driver{}, false
	}
	if driver.FullName == "" {
		writeError(w, http.StatusBadRequest, "invalid full name")
		return domain.Driver{}, false
	}
	if !slices.Contains(domain.LicenceCategories, driver.LicenceCategory) {
		writeError(w, http.StatusBadRequest, "invalid licence category")
		return domain.Driver{}, false
	}
	return driver, true
}

func (h *DriverHandler) Create(w http.ResponseWriter, r *http.Request) {
	d, ok := decodeDriver(w, r)
	if !ok {
		return
	}
	created, err := h.svc.Create(r.Context(), d)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	WriteJSON(w, http.StatusCreated, created)
}

func (h *DriverHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	d, err := h.svc.Get(r.Context(), id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, d)
}

func (h *DriverHandler) List(w http.ResponseWriter, r *http.Request) {
	drivers, err := h.svc.List(r.Context())
	if err != nil {
		writeStoreError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, drivers)
}

func (h *DriverHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	d, ok := decodeDriver(w, r)
	if !ok {
		return
	}
	updated, err := h.svc.Update(r.Context(), id, d)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, updated)
}

func (h *DriverHandler) Delete(w http.ResponseWriter, r *http.Request) {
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
