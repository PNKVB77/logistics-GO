package main

import (
	"context"
	"encoding/json"
	"log"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}
func logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		sr := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(sr, r)
		slog.Info("request", "method", r.Method, "path", r.URL.Path, "status", sr.status, "duration", time.Since(start))
	})

}
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("error writing response", "error", err)
	}
}
func health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func main() {
	ctx, cnl := context.WithTimeout(context.Background(), 5*time.Second)
	pool, err := pgxpool.New(ctx, os.Getenv("TEST_DATABASE_URL"))
	if err != nil {
		log.Fatal("create pool:", err)
	}
	defer cnl()
	if err := pool.Ping(ctx); err != nil {
		log.Fatal("ping:", err)
	}
	defer pool.Close()
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	d := NewDriverStore(pool)
	v := NewVehicleStore(pool)
	r := NewRouteStore(pool)
	o := NewOrderStore(pool)
	t := NewTripStore(pool)
	handler := newHandler(d, v, r, o, t)
	srv := &http.Server{
		Handler:           logging(handler),
		Addr:              ":8080",
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      45 * time.Second,
	}
	slog.Info("server listening on", "addr", srv.Addr)
	if err := srv.ListenAndServe(); err != nil {
		slog.Error("server error", "error", err)
		os.Exit(1)
	}
}
