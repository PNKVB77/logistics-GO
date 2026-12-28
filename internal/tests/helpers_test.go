package tests

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"kultura-logistics/internal/domain"
	"kultura-logistics/internal/handler"
	"kultura-logistics/internal/repo"
	"kultura-logistics/internal/service"
)

func do(t *testing.T, h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func newTestHandler(t *testing.T) http.Handler {
	t.Helper()
	pool := testPool(t)

	driverSvc := service.NewDriverService(repo.NewDriverRepo(pool))
	vehicleSvc := service.NewVehicleService(repo.NewVehicleRepo(pool))
	routeSvc := service.NewRouteService(repo.NewRouteRepo(pool))
	orderSvc := service.NewOrderService(repo.NewOrderRepo(pool))
	tripSvc := service.NewTripService(repo.NewTripRepo(pool))

	return handler.NewHandler(driverSvc, vehicleSvc, routeSvc, orderSvc, tripSvc)
}

func testPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set; skipping integration tests")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(func() { pool.Close() })

	if _, err := pool.Exec(ctx,
		`TRUNCATE drivers, vehicles, routes, orders, trips RESTART IDENTITY CASCADE`); err != nil {
		t.Fatalf("truncate: %v", err)
	}
	return pool
}

func doTrip(h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func sampleTrip() domain.Trip {
	return domain.Trip{
		ID:        7,
		OrderID:   1,
		DriverID:  2,
		VehicleID: 3,
		TripDate:  time.Date(2026, 12, 25, 0, 0, 0, 0, time.UTC),
		Status:    domain.StatusAssigned,
	}
}
