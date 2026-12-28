package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"

	"kultura-logistics/internal/domain"
)

type VehicleService interface {
	List(ctx context.Context) ([]domain.Vehicle, error)
	Create(ctx context.Context, v domain.Vehicle) (domain.Vehicle, error)
	Get(ctx context.Context, id int) (domain.Vehicle, error)
	Update(ctx context.Context, id int, v domain.Vehicle) (domain.Vehicle, error)
	Delete(ctx context.Context, id int) error
}

type VehicleHandler struct {
	svc VehicleService
}

func NewVehicleHandler(svc VehicleService) *VehicleHandler {
	return &VehicleHandler{svc: svc}
}

func (h *VehicleHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /vehicles", h.Create)
	mux.HandleFunc("GET /vehicles/{id}", h.Get)
	mux.HandleFunc("GET /vehicles", h.List)
	mux.HandleFunc("PUT /vehicles/{id}", h.Update)
	mux.HandleFunc("DELETE /vehicles/{id}", h.Delete)
}

func decodeVehicle(w http.ResponseWriter, r *http.Request) (domain.Vehicle, bool) {
	var vehicle domain.Vehicle
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if err := d.Decode(&vehicle); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json body")
		return domain.Vehicle{}, false
	}
	if vehicle.ModelName == "" || vehicle.PlateNumber == "" {
		writeError(w, http.StatusBadRequest, "invalid model name or plate number")
		return domain.Vehicle{}, false
	}
	if vehicle.MinLicence == "" {
		vehicle.MinLicence = domain.LicenceCategories[0]
	}
	if vehicle.CapacityTons <= 0 {
		writeError(w, http.StatusBadRequest, "invalid capacity: cannot be less than zero")
		return domain.Vehicle{}, false
	}
	if !slices.Contains(domain.LicenceCategories, vehicle.MinLicence) {
		writeError(w, http.StatusBadRequest, "invalid licence: no such licence")
		return domain.Vehicle{}, false
	}
	return vehicle, true
}

func (h *VehicleHandler) Create(w http.ResponseWriter, r *http.Request) {
	v, ok := decodeVehicle(w, r)
	if !ok {
		return
	}
	created, err := h.svc.Create(r.Context(), v)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	WriteJSON(w, http.StatusCreated, created)
}

func (h *VehicleHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	v, err := h.svc.Get(r.Context(), id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, v)
}

func (h *VehicleHandler) List(w http.ResponseWriter, r *http.Request) {
	vehicles, err := h.svc.List(r.Context())
	if err != nil {
		writeStoreError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, vehicles)
}

func (h *VehicleHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	v, ok := decodeVehicle(w, r)
	if !ok {
		return
	}
	updated, err := h.svc.Update(r.Context(), id, v)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, updated)
}

func (h *VehicleHandler) Delete(w http.ResponseWriter, r *http.Request) {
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
