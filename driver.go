package main

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"slices"
	"strconv"
	"time"
)

const (
	statusAvailable = "available"
)

var licence = []string{"B", "CE", "C"}

type Driver struct {
	ID              int        `json:"id"`
	FullName        string     `json:"full_name"`
	Phone           string     `json:"phone"`
	LicenceCategory string     `json:"licence_category"`
	Status          string     `json:"status"`
	RestUntil       *time.Time `json:"rest_until,omitempty"`
}

// отвечает JSON error с нужным статусом
func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// переводит ошибку хранилища в HTTP-response
func writeStoreError(w http.ResponseWriter, err error) {
	if errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusNotFound, "driver not found")
		return
	}
	slog.Info("store error", "error", err)
	writeJSON(w, http.StatusInternalServerError, "internal error")
}

// парсит id из пути. Сама возвращает ответ и выходить с false
func parseID(w http.ResponseWriter, r *http.Request) (int, bool) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return 0, false
	}
	return id, true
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
	writeJSON(w, http.StatusCreated, a.store.Create(driver))
}
func (a *driverAPI) getDriver(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	driver, err := a.store.Get(id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, driver)
}
func (a *driverAPI) getDrivers(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, a.store.List())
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
	driver, err := a.store.Update(id, decoder)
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
	err := a.store.Delete(id)
	if err != nil {
		writeStoreError(w, err)
	}
	w.WriteHeader(http.StatusNoContent) // у 204 нет тела. writeJSON не использую
}
