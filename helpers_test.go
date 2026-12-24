package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// do отправляет запрос в роутер и возвращает записанный ответ.
// Роутер строится заново в каждом тесте, значит, тесты не зависят друг от друга.
func do(t *testing.T, h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper() // при падении ошибка будет указывать на строку теста, а не сюда
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// newTestHandler поднимает настоящий ...Store на Postgres.
// - берёт DSN из TEST_DATABASE_URL
// - Skip, если переменная пустая
// - TRUNCATE ... RESTART IDENTITY CASCADE
// - t.Cleanup закрывает пул
func newTestHandler(t *testing.T) http.Handler {
	t.Helper()

	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set; skipping integration tests")
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect to test database: %v", err)
	}
	t.Cleanup(func() { pool.Close() })

	// Чистая таблица + сброс sequence, чтобы ID начинались с 1.
	if _, err := pool.Exec(ctx, `TRUNCATE drivers, vehicles, routes, orders, trips RESTART IDENTITY CASCADE`); err != nil {
		t.Fatalf("truncate tables: %v", err)
	}

	return newHandler(NewDriverStore(pool), NewVehicleStore(pool), NewRouteStore(pool), NewOrderStore(pool))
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

func sampleTrip() Trip {
	return Trip{
		ID:        7,
		OrderID:   1,
		DriverID:  2,
		VehicleID: 3,
		TripDate:  time.Date(2026, 12, 25, 0, 0, 0, 0, time.UTC),
		Status:    statusAssigned,
	}
}
