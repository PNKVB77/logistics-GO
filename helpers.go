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
	if errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	slog.Error("store error", "error", err)
	writeJSON(w, http.StatusInternalServerError, "internal error")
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
