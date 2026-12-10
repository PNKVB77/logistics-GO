package main

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"
)

// отвечает JSON error с нужным статусом
func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// переводит ошибку хранилища в HTTP-response
func writeStoreError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		writeError(w, http.StatusNotFound, "not found")
	case errors.Is(err, ErrPlateExists):
		writeError(w, http.StatusConflict, "plate already exists")
	case errors.Is(err, ErrInfoExists):
		writeError(w, http.StatusConflict, "full name or phone already exists")
	case errors.Is(err, ErrOriginDestinationExists):
		writeError(w, http.StatusConflict, "origin-destination already in use")
	case errors.Is(err, ErrInvalidRouteId):
		writeError(w, http.StatusBadRequest, "invalid route id")
	case errors.Is(err, ErrRouteInUse):
		writeError(w, http.StatusConflict, "route is used in orders")
	default:
		slog.Error("store error", "error", err)
		writeError(w, http.StatusInternalServerError, "internal error")
	}
}

// парсит id из пути. Сама возвращает ответ и выходить с false
func parseID(w http.ResponseWriter, r *http.Request) (int, bool) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		writeError(w, http.StatusBadRequest, "invalid id")
		return 0, false
	}
	return id, true
}
