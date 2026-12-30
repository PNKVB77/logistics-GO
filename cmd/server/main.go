package main

import (
	"context"
	"kultura-logistics/internal/config"
	"kultura-logistics/internal/middleware"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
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
	cfg, err := config.Load()
	if err != nil {
		slog.Error("config", "error", err)
		os.Exit(1)
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: cfg.LogLevel,
	}))
	slog.SetDefault(logger)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	initCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	pool, err := pgxpool.New(initCtx, cfg.DatabaseURL)
	if err != nil {
		slog.Error("create pool", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := pool.Ping(initCtx); err != nil {
		slog.Error("ping database", "error", err)
		os.Exit(1)
	}

	driverSvc := service.NewDriverService(repo.NewDriverRepo(pool))
	vehicleSvc := service.NewVehicleService(repo.NewVehicleRepo(pool))
	routeSvc := service.NewRouteService(repo.NewRouteRepo(pool))
	orderSvc := service.NewOrderService(repo.NewOrderRepo(pool))
	tripSvc := service.NewTripService(repo.NewTripRepo(pool))

	userRepo := repo.NewUserRepo(pool)
	authSvc := service.NewAuthService(userRepo, cfg.JWTSecret, cfg.JWTTTL)

	mux := http.NewServeMux()
	handler.NewAuthHandler(authSvc).RegisterRoutes(mux)
	mux.Handle("/", handler.NewHandler(driverSvc, vehicleSvc, routeSvc, orderSvc, tripSvc))

	root := middleware.Chain(
		mux,
		middleware.Recovery,
		middleware.RequestID,
		middleware.Logger(logger),
		middleware.Auth(cfg.JWTSecret),
		middleware.LoadRole(userRepo.GetRoleByID),
	)

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           root,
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
