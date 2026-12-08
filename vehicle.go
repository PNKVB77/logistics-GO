package main

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
)

type Vehicle struct {
	ID           int     `json:"id" db:"id"`
	ModelName    string  `json:"model_name" db:"model_name"`
	PlateNumber  string  `json:"plate_number" db:"plate_number"`
	CapacityTons float64 `json:"capacity_tons" db:"capacity_tons"`
	MinLicence   string  `json:"min_licence" db:"min_licence"`
	Status       string  `json:"status" db:"status"`
}

// разбирает тело запроса и проверяет поля. Сама возвращает 400 и false
func decodeVehicle(w http.ResponseWriter, r *http.Request) (Vehicle, bool) {
	var vehicle Vehicle
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	strings.ToUpper(strings.TrimSpace(vehicle.PlateNumber))

	if err := d.Decode(&vehicle); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json body")
		return Vehicle{}, false
	}
	if vehicle.ModelName == "" || vehicle.PlateNumber == "" {
		writeError(w, http.StatusBadRequest, "invalid model name or plate number")
		return Vehicle{}, false
	}
	if vehicle.MinLicence == "" {
		vehicle.MinLicence = licence[0]
	}
	if vehicle.CapacityTons <= 0 {
		writeError(w, http.StatusBadRequest, "invalid capacity: cannot be less than zero")
		return Vehicle{}, false
	}
	if !slices.Contains(licence, vehicle.MinLicence) {
		writeError(w, http.StatusBadRequest, "invalid licence: no such licence")
		return Vehicle{}, false
	}
	return vehicle, true
}

func (a *vehicleAPI) createVehicle(w http.ResponseWriter, r *http.Request) {
	vehicle, ok := decodeVehicle(w, r)
	if !ok {
		return
	}
	vehicle.Status = statusAvailable
	created, err := a.store.Create(vehicle)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}
func (a *vehicleAPI) getVehicle(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	vehicle, err := a.store.Get(id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, vehicle)
}
func (a *vehicleAPI) getVehicles(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, a.store.List())
}
func (a *vehicleAPI) updateVehicle(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	decoder, ok := decodeVehicle(w, r)
	if !ok {
		return
	}
	vehicle, err := a.store.Update(id, decoder)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, vehicle)

}
func (a *vehicleAPI) deleteVehicle(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	err := a.store.Delete(id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent) // у 204 нет тела. writeJSON не использую
}
