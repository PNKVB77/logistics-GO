package main

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
	"time"
)

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("encode", "err", err)
	}
}
func createUser(w http.ResponseWriter, r *http.Request) {
	var u User
	if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}
	u.ID = 1
	writeJSON(w, http.StatusCreated, u)
}
func getUser(w http.ResponseWriter, r *http.Request) {
	slog.Info("get user", "id", r.PathValue("id"))
	writeJSON(w, http.StatusOK, User{ID: 1, Name: r.PathValue("name")})
}
func updateUser(w http.ResponseWriter, r *http.Request) {
	slog.Info("update user", "id", r.PathValue("id"))
	var u User
	if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "invalid JSON"})
	}
	u.ID = 1
	writeJSON(w, http.StatusOK, u)
}
func deleteUser(w http.ResponseWriter, r *http.Request) {
	slog.Info("delete user", "id", r.PathValue("id"))
	writeJSON(w, http.StatusOK, map[string]string{"result": "deleted"})
}

func logging(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h.ServeHTTP(w, r)
		slog.Info("request", "method", r.Method, "path", r.URL.Path)
	})
}
func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	mux := http.NewServeMux()
	mux.HandleFunc("GET /users/{id}", getUser)
	mux.HandleFunc("POST /users", createUser)
	mux.HandleFunc("PATCH /users/{id}", updateUser)
	mux.HandleFunc("DELETE /users/{id}", deleteUser)

	srv := &http.Server{
		Addr:        ":8080",
		Handler:     logging(mux),
		ReadTimeout: 5 * time.Second,
	}
	slog.Info("Listening on", "addr", srv.Addr)
	if err := srv.ListenAndServe(); err != nil {
		slog.Error("server", "err", err)
		os.Exit(1)
	}
}
