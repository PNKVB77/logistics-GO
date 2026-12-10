package main

import (
	"encoding/json"
	"net/http"
	"slices"
	"time"
)

const (
	statusAvailable = "available"
)

var licence = []string{"B", "CE", "C"}

type Driver struct {
	ID              int        `json:"id" db:"id"`
	FullName        string     `json:"full_name" db:"full_name"`
	Phone           string     `json:"phone" db:"phone"`
	LicenceCategory string     `json:"licence_category" db:"licence_category"`
	Status          string     `json:"status" db:"status"`
	RestUntil       *time.Time `json:"rest_until,omitempty" db:"rest_until"`
}

// разбирает тело запроса и проверяет поля. Сама возвращает 400 и false
func decodeDriver(w http.ResponseWriter, r *http.Request) (Driver, bool) {
	var driver Driver
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields() // неизвестные поля JSON
	if err := d.Decode(&driver); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return Driver{}, false
	}
	if driver.FullName == "" {
		writeError(w, http.StatusBadRequest, "invalid full name")
		return Driver{}, false
	}
	if !slices.Contains(licence, driver.LicenceCategory) {
		writeError(w, http.StatusBadRequest, "invalid licence category")
		return Driver{}, false
	}
	return driver, true
}
func (a *driverAPI) createDriver(w http.ResponseWriter, r *http.Request) {
	driver, ok := decodeDriver(w, r)
	if !ok {
		return
	}
	driver.Status = statusAvailable // клиент не может менять статус
	driver.RestUntil = nil
	created, err := a.store.Create(r.Context(), driver)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}
func (a *driverAPI) getDriver(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	driver, err := a.store.Get(r.Context(), id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, driver)
}
func (a *driverAPI) getDrivers(w http.ResponseWriter, r *http.Request) {
	drivers, err := a.store.List(r.Context())
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, drivers)
}
func (a *driverAPI) updateDriver(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	decoder, ok := decodeDriver(w, r)
	if !ok {
		return
	}
	driver, err := a.store.Update(r.Context(), id, decoder)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, driver)
}
func (a *driverAPI) deleteDriver(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	err := a.store.Delete(r.Context(), id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent) // у 204 нет тела. writeJSON не использую
}
