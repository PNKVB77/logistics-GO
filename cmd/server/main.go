package main

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"kultura-logistics/internal/handler"
	"kultura-logistics/internal/repo"
	"kultura-logistics/internal/service"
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

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal("create pool:", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatal("ping:", err)
	}

	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	driverSvc := service.NewDriverService(repo.NewDriverRepo(pool))
	vehicleSvc := service.NewVehicleService(repo.NewVehicleRepo(pool))
	routeSvc := service.NewRouteService(repo.NewRouteRepo(pool))
	orderSvc := service.NewOrderService(repo.NewOrderRepo(pool))
	tripSvc := service.NewTripService(repo.NewTripRepo(pool))

	srv := &http.Server{
		Handler:           logging(handler.NewHandler(driverSvc, vehicleSvc, routeSvc, orderSvc, tripSvc)),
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
