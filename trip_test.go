package main

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestLicenceRank(t *testing.T) {
	tests := []struct {
		name string
		in   string
		rank int
		ok   bool
	}{
		{"B", "B", 1, true},
		{"C", "C", 2, true},
		{"CE", "CE", 3, true},
		{"lowercase b", "b", 1, true},
		{"lowercase ce", "ce", 3, true},
		{"with spaces", "  CE  ", 3, true},
		{"empty", "", 0, false},
		{"unknown A", "A", 0, false},
		{"unknown D", "D", 0, false},
		{"garbage", "XYZ", 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rank, ok := licenceRank(tt.in)
			if rank != tt.rank || ok != tt.ok {
				t.Fatalf("licenceRank(%q) = (%d, %v), want (%d, %v)",
					tt.in, rank, ok, tt.rank, tt.ok)
			}
		})
	}
}

func TestIsValidLicence(t *testing.T) {
	tests := []struct {
		name     string
		driver   string
		required string
		want     bool
	}{
		// равные категории
		{"B covers B", "B", "B", true},
		{"C covers C", "C", "C", true},
		{"CE covers CE", "CE", "CE", true},

		// более высокая покрывает более низкую
		{"C covers B", "C", "B", true},
		{"CE covers B", "CE", "B", true},
		{"CE covers C", "CE", "C", true},

		// более низкая не покрывает более высокую
		{"B does not cover C", "B", "C", false},
		{"B does not cover CE", "B", "CE", false},
		{"C does not cover CE", "C", "CE", false},

		// регистр / пробелы
		{"lowercase driver", "ce", "C", true},
		{"spaces", "  CE  ", "b", true},

		// невалидные категории
		{"invalid driver", "A", "B", false},
		{"invalid required", "B", "A", false},
		{"both invalid", "X", "Y", false},
		{"empty driver", "", "B", false},
		{"empty required", "B", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isValidLicence(tt.driver, tt.required)
			if got != tt.want {
				t.Fatalf("isValidLicence(%q, %q) = %v, want %v",
					tt.driver, tt.required, got, tt.want)
			}
		})
	}
}

func TestRestCalculation(t *testing.T) {
	tests := []struct {
		name     string
		distance float64
		want     time.Duration
	}{
		{"zero", 0, 18 * time.Hour},
		{"negative", -10, 18 * time.Hour},
		{"small 100", 100, 18 * time.Hour},
		{"boundary 300", 300, 18 * time.Hour},
		{"mid 301", 301, 24 * time.Hour},
		{"boundary 600", 600, 24 * time.Hour},
		{"mid 601", 601, 30 * time.Hour},
		{"boundary 1000", 1000, 30 * time.Hour},
		{"large 1001", 1001, 36 * time.Hour},
		{"very large", 5000, 36 * time.Hour},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := restCalculation(tt.distance)
			if got != tt.want {
				t.Fatalf("restCalculation(%v) = %v, want %v",
					tt.distance, got, tt.want)
			}
		})
	}
}

// order=new, vehicle=available; driver — как передашь.
func seedMinimal(t *testing.T, pool *pgxpool.Pool, driverStatus string, restUntil *time.Time) (orderID, driverID, vehicleID int) {
	t.Helper()
	ctx := context.Background()

	var routeID int
	if err := pool.QueryRow(ctx,
		`INSERT INTO routes (origin, destination, distance_km) VALUES ('A','B',100) RETURNING id`,
	).Scan(&routeID); err != nil {
		t.Fatalf("seed route: %v", err)
	}

	if err := pool.QueryRow(ctx,
		`INSERT INTO orders (cargo_name, weight_tons, order_date, route_id, status)
		 VALUES ('Песок', 10, '2026-12-21', $1, 'new') RETURNING id`, routeID,
	).Scan(&orderID); err != nil {
		t.Fatalf("seed order: %v", err)
	}

	if err := pool.QueryRow(ctx,
		`INSERT INTO drivers (full_name, phone, licence_category, status, rest_until)
		 VALUES ('Иван', '79001112233', 'CE', $1, $2) RETURNING id`,
		driverStatus, restUntil,
	).Scan(&driverID); err != nil {
		t.Fatalf("seed driver: %v", err)
	}

	if err := pool.QueryRow(ctx,
		`INSERT INTO vehicles (model_name, plate_number, capacity_tons, min_licence, status)
		 VALUES ('Kamaz', 'A100AA', 20, 'B', 'available') RETURNING id`,
	).Scan(&vehicleID); err != nil {
		t.Fatalf("seed vehicle: %v", err)
	}

	return orderID, driverID, vehicleID
}

// state - снимок всего, что меняет Assign: статусы трёх сущностей и число рейсов.
// Если строки нет (тест "не найдено"), статус остаётся пустой строкой.
type state struct {
	order   string
	driver  string
	vehicle string
	trips   int
}

func snapshot(t *testing.T, pool *pgxpool.Pool, in AssignInput) state {
	t.Helper()
	ctx := context.Background()
	var s state

	read := func(query string, id int, dst *string) {
		err := pool.QueryRow(ctx, query, id).Scan(dst)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			t.Fatalf("snapshot %q: %v", query, err)
		}
	}
	read(`SELECT status FROM orders WHERE id = $1`, in.OrderID, &s.order)
	read(`SELECT status FROM drivers WHERE id = $1`, in.DriverID, &s.driver)
	read(`SELECT status FROM vehicles WHERE id = $1`, in.VehicleID, &s.vehicle)

	if err := pool.QueryRow(ctx, `SELECT count(*) FROM trips`).Scan(&s.trips); err != nil {
		t.Fatalf("snapshot trips: %v", err)
	}
	return s
}

func newInput(o, d, v int) AssignInput {
	return AssignInput{OrderID: o, DriverID: d, VehicleID: v, TripDate: time.Now()}
}

func TestTripStore_Assign(t *testing.T) {
	past := time.Now().Add(-time.Hour)
	future := time.Now().Add(2 * time.Hour)

	const missingID = 999999

	tests := []struct {
		name    string
		prepare func(t *testing.T, pool *pgxpool.Pool) AssignInput
		wantErr error
	}{
		{
			name: "success: driver available",
			prepare: func(t *testing.T, pool *pgxpool.Pool) AssignInput {
				o, d, v := seedMinimal(t, pool, "available", nil)
				return newInput(o, d, v)
			},
		},
		{
			name: "success: driver resting, rest passed",
			prepare: func(t *testing.T, pool *pgxpool.Pool) AssignInput {
				o, d, v := seedMinimal(t, pool, "resting", &past)
				return newInput(o, d, v)
			},
		},
		{
			name: "driver on_trip is busy",
			prepare: func(t *testing.T, pool *pgxpool.Pool) AssignInput {
				o, d, v := seedMinimal(t, pool, "on_trip", nil)
				return newInput(o, d, v)
			},
			wantErr: ErrDriverBusy,
		},
		{
			name: "driver resting, rest not finished is busy",
			prepare: func(t *testing.T, pool *pgxpool.Pool) AssignInput {
				o, d, v := seedMinimal(t, pool, "resting", &future)
				return newInput(o, d, v)
			},
			wantErr: ErrDriverBusy,
		},
		{
			name: "driver resting without rest_until is busy",
			prepare: func(t *testing.T, pool *pgxpool.Pool) AssignInput {
				o, d, v := seedMinimal(t, pool, "resting", nil)
				return newInput(o, d, v)
			},
			wantErr: ErrDriverBusy,
		},
		{
			name: "order not found",
			prepare: func(t *testing.T, pool *pgxpool.Pool) AssignInput {
				_, d, v := seedMinimal(t, pool, "available", nil)
				return newInput(missingID, d, v)
			},
			wantErr: ErrNotFound,
		},
		{
			name: "order not new",
			prepare: func(t *testing.T, pool *pgxpool.Pool) AssignInput {
				o, d, v := seedMinimal(t, pool, "available", nil)
				if _, err := pool.Exec(context.Background(),
					`UPDATE orders SET status = 'assigned' WHERE id = $1`, o); err != nil {
					t.Fatalf("update order: %v", err)
				}
				return newInput(o, d, v)
			},
			wantErr: ErrOrderNotNew,
		},
		{
			name: "driver not found",
			prepare: func(t *testing.T, pool *pgxpool.Pool) AssignInput {
				o, _, v := seedMinimal(t, pool, "available", nil)
				return newInput(o, missingID, v)
			},
			wantErr: ErrNotFound,
		},
		{
			name: "vehicle not found",
			prepare: func(t *testing.T, pool *pgxpool.Pool) AssignInput {
				o, d, _ := seedMinimal(t, pool, "available", nil)
				return newInput(o, d, missingID)
			},
			wantErr: ErrNotFound,
		},
		{
			name: "vehicle busy",
			prepare: func(t *testing.T, pool *pgxpool.Pool) AssignInput {
				o, d, v := seedMinimal(t, pool, "available", nil)
				if _, err := pool.Exec(context.Background(),
					`UPDATE vehicles SET status = 'on_trip' WHERE id = $1`, v); err != nil {
					t.Fatalf("update vehicle: %v", err)
				}
				return newInput(o, d, v)
			},
			wantErr: ErrVehicleBusy,
		},
		{
			name: "over capacity",
			prepare: func(t *testing.T, pool *pgxpool.Pool) AssignInput {
				o, d, v := seedMinimal(t, pool, "available", nil)
				if _, err := pool.Exec(context.Background(),
					`UPDATE vehicles SET capacity_tons = 5 WHERE id = $1`, v); err != nil {
					t.Fatalf("update capacity: %v", err)
				}
				return newInput(o, d, v)
			},
			wantErr: ErrOverCapacity,
		},
		{
			name: "licence too low",
			prepare: func(t *testing.T, pool *pgxpool.Pool) AssignInput {
				o, d, v := seedMinimal(t, pool, "available", nil)
				if _, err := pool.Exec(context.Background(),
					`UPDATE drivers SET licence_category = 'B' WHERE id = $1`, d); err != nil {
					t.Fatalf("update driver licence: %v", err)
				}
				if _, err := pool.Exec(context.Background(),
					`UPDATE vehicles SET min_licence = 'CE' WHERE id = $1`, v); err != nil {
					t.Fatalf("update vehicle licence: %v", err)
				}
				return newInput(o, d, v)
			},
			wantErr: ErrLicenceTooLow,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pool := testPool(t)
			store := NewTripStore(pool)
			in := tt.prepare(t, pool)
			before := snapshot(t, pool, in)

			trip, err := store.Assign(context.Background(), in)
			after := snapshot(t, pool, in)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("error: got %v, want %v", err, tt.wantErr)
				}
				// транзакция откатилась: в базе всё как было
				if after != before {
					t.Fatalf("state changed after error: before=%+v after=%+v", before, after)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if trip.ID < 1 {
				t.Fatalf("trip id: %d", trip.ID)
			}
			if trip.OrderID != in.OrderID || trip.DriverID != in.DriverID || trip.VehicleID != in.VehicleID {
				t.Fatalf("trip refs: %+v vs %+v", trip, in)
			}
			if trip.Status != statusAssigned {
				t.Fatalf("trip status: %q", trip.Status)
			}
			if trip.StartedAt != nil {
				t.Fatalf("started_at must be nil, got %v", trip.StartedAt)
			}
			want := state{order: "assigned", driver: "on_trip", vehicle: "on_trip", trips: before.trips + 1}
			if after != want {
				t.Fatalf("state: got %+v, want %+v", after, want)
			}
		})
	}
}
func seedAssignedTrip(t *testing.T, pool *pgxpool.Pool) (tripID int, in AssignInput) {
	t.Helper()
	o, d, v := seedMinimal(t, pool, "available", nil)
	in = newInput(o, d, v)
	trip, err := NewTripStore(pool).Assign(context.Background(), in)
	if err != nil {
		t.Fatalf("seed Assign: %v", err)
	}
	return trip.ID, in
}
func TestTripStore_Start(t *testing.T) {
	tests := []struct {
		name    string
		prepare func(t *testing.T, pool *pgxpool.Pool) int
		wantErr error
	}{
		{
			name: "success from assigned",
			prepare: func(t *testing.T, pool *pgxpool.Pool) int {
				id, _ := seedAssignedTrip(t, pool)
				return id
			},
		},
		{
			name: "not found",
			prepare: func(t *testing.T, pool *pgxpool.Pool) int {
				return 99999
			},
			wantErr: ErrNotFound,
		},
		{
			name: "invalid transition: already in_progress",
			prepare: func(t *testing.T, pool *pgxpool.Pool) int {
				id, _ := seedAssignedTrip(t, pool)
				if _, err := NewTripStore(pool).Start(context.Background(), id); err != nil {
					t.Fatalf("pre-start: %v", err)
				}
				return id

			},
			wantErr: ErrInvalidTransition,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pool := testPool(t)
			store := NewTripStore(pool)
			tripID := tt.prepare(t, pool)

			var in AssignInput
			_ = pool.QueryRow(context.Background(),
				`SELECT order_id, driver_id, vehicle_id FROM trips WHERE id = $1`, tripID).Scan(&in.OrderID, &in.DriverID, &in.VehicleID)
			before := snapshot(t, pool, in)
			trip, err := store.Start(context.Background(), tripID)
			after := snapshot(t, pool, in)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("error: got %v, want %v", err, tt.wantErr)
				}
				if after != before {
					t.Fatalf("state changed after error: before=%+v after=%+v", before, after)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if trip.Status != statusInProgress {
				t.Fatalf("trip status: %q", trip.Status)
			}
			want := state{
				order:   "in_progress",
				driver:  "on_trip",
				vehicle: "on_trip",
				trips:   before.trips,
			}
			if after != want {
				t.Fatalf("state: got %+v, want %+v", after, want)
			}
		})
	}
}
func TestTripStore_Cancel(t *testing.T) {
	tests := []struct {
		name    string
		prepare func(t *testing.T, pool *pgxpool.Pool) (int, AssignInput)
		wantErr error
	}{
		{
			name: "cancel assigned",
			prepare: func(t *testing.T, pool *pgxpool.Pool) (int, AssignInput) {
				return seedAssignedTrip(t, pool)
			},
		},
		{
			name: "cancel in_progress",
			prepare: func(t *testing.T, pool *pgxpool.Pool) (int, AssignInput) {
				id, in := seedAssignedTrip(t, pool)
				if _, err := NewTripStore(pool).Start(context.Background(), id); err != nil {
					t.Fatalf("start: %v", err)
				}
				return id, in
			},
		},
		{
			name: "cancel done - invalid",
			prepare: func(t *testing.T, pool *pgxpool.Pool) (int, AssignInput) {
				id, in := seedAssignedTrip(t, pool)
				store := NewTripStore(pool)
				if _, err := store.Start(context.Background(), id); err != nil {
					t.Fatalf("start: %v", err)
				}
				if _, err := store.Complete(context.Background(), id); err != nil {
					t.Fatalf("complete: %v", err)
				}
				return id, in
			},
			wantErr: ErrInvalidTransition,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pool := testPool(t)
			store := NewTripStore(pool)
			tripID, in := tt.prepare(t, pool)
			before := snapshot(t, pool, in)

			trip, err := store.Cancel(context.Background(), tripID)
			after := snapshot(t, pool, in)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("error: got %v, want %v", err, tt.wantErr)
				}
				if after != before {
					t.Fatalf("state changed after error: before=%+v after=%+v", before, after)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if trip.Status != statusCancelled {
				t.Fatalf("trip status: %q", trip.Status)
			}
			want := state{order: "new", driver: "available", vehicle: "available", trips: before.trips}
			if after != want {
				t.Fatalf("state: got %+v, want %+v", after, want)
			}
		})
	}
}
func tripStatusOf(t *testing.T, pool *pgxpool.Pool, id int) string {
	t.Helper()
	var s string
	if err := pool.QueryRow(context.Background(),
		`SELECT status FROM trips WHERE id = $1`, id).Scan(&s); err != nil {
		t.Fatalf("trip status: %v", err)
	}
	return s
}

func TestTripStore_Complete(t *testing.T) {
	fixed := time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)

	// seedInProgress: рейс назначен и стартован.
	seedInProgress := func(t *testing.T, pool *pgxpool.Pool) (int, AssignInput) {
		id, in := seedAssignedTrip(t, pool)
		if _, err := NewTripStore(pool).Start(context.Background(), id); err != nil {
			t.Fatalf("start: %v", err)
		}
		return id, in
	}

	tests := []struct {
		name     string
		prepare  func(t *testing.T, pool *pgxpool.Pool) (int, AssignInput)
		distance float64       // 0 = оставить 100 км из seedMinimal
		wantRest time.Duration // ожидаемый отдых при успехе
		wantErr  error
	}{
		{
			name:     "success: 100 km gives 18h",
			prepare:  seedInProgress,
			wantRest: 18 * time.Hour,
		},
		{
			name:     "success: 700 km gives 30h",
			prepare:  seedInProgress,
			distance: 700,
			wantRest: 30 * time.Hour,
		},
		{
			name: "not found",
			prepare: func(t *testing.T, pool *pgxpool.Pool) (int, AssignInput) {
				return 999999, AssignInput{}
			},
			wantErr: ErrNotFound,
		},
		{
			name: "invalid: assigned, not started",
			prepare: func(t *testing.T, pool *pgxpool.Pool) (int, AssignInput) {
				return seedAssignedTrip(t, pool)
			},
			wantErr: ErrInvalidTransition,
		},
		{
			name: "invalid: already done",
			prepare: func(t *testing.T, pool *pgxpool.Pool) (int, AssignInput) {
				id, in := seedInProgress(t, pool)
				if _, err := NewTripStore(pool).Complete(context.Background(), id); err != nil {
					t.Fatalf("first complete: %v", err)
				}
				return id, in
			},
			wantErr: ErrInvalidTransition,
		},
		{
			name: "invalid: cancelled",
			prepare: func(t *testing.T, pool *pgxpool.Pool) (int, AssignInput) {
				id, in := seedInProgress(t, pool)
				if _, err := NewTripStore(pool).Cancel(context.Background(), id); err != nil {
					t.Fatalf("cancel: %v", err)
				}
				return id, in
			},
			wantErr: ErrInvalidTransition,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			pool := testPool(t)
			store := NewTripStore(pool)
			store.now = func() time.Time { return fixed }

			tripID, in := tt.prepare(t, pool)
			if tt.distance > 0 {
				if _, err := pool.Exec(ctx,
					`UPDATE routes SET distance_km = $1
					 WHERE id = (SELECT route_id FROM orders WHERE id = $2)`,
					tt.distance, in.OrderID); err != nil {
					t.Fatalf("set distance: %v", err)
				}
			}

			before := snapshot(t, pool, in)
			var tripBefore string
			if tt.wantErr == nil || !errors.Is(tt.wantErr, ErrNotFound) {
				tripBefore = tripStatusOf(t, pool, tripID)
			}

			trip, err := store.Complete(ctx, tripID)
			after := snapshot(t, pool, in)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("error: got %v, want %v", err, tt.wantErr)
				}
				if after != before {
					t.Fatalf("state changed after error: before=%+v after=%+v", before, after)
				}
				if tripBefore != "" {
					if got := tripStatusOf(t, pool, tripID); got != tripBefore {
						t.Fatalf("trip status changed after error: %q -> %q", tripBefore, got)
					}
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if trip.Status != statusDone {
				t.Fatalf("returned trip status: %q, want %q", trip.Status, statusDone)
			}
			if got := tripStatusOf(t, pool, tripID); got != statusDone {
				t.Fatalf("db trip status: %q, want %q", got, statusDone)
			}
			want := state{order: "done", driver: "resting", vehicle: "available", trips: before.trips}
			if after != want {
				t.Fatalf("state: got %+v, want %+v", after, want)
			}

			var restUntil *time.Time
			if err := pool.QueryRow(ctx,
				`SELECT rest_until FROM drivers WHERE id = $1`, in.DriverID).Scan(&restUntil); err != nil {
				t.Fatalf("rest_until: %v", err)
			}
			if restUntil == nil {
				t.Fatalf("rest_until is NULL")
			}
			wantUntil := fixed.Add(tt.wantRest).Truncate(time.Microsecond)
			if !restUntil.Equal(wantUntil) {
				t.Fatalf("rest_until: got %v, want %v", restUntil, wantUntil)
			}
		})
	}
}

// --- Гонки ---
func TestTripStore_Assign_RaceOneDriverManyOrders(t *testing.T) {
	pool := testPool(t)
	store := NewTripStore(pool)
	ctx := context.Background()

	const n = 20
	// один водитель
	_, driverID, _ := seedMinimal(t, pool, "available", nil)

	inputs := make([]AssignInput, n)
	for i := 0; i < n; i++ {
		// свой заказ + своя машина на каждую горутину
		var routeID, orderID, vehicleID int
		if err := pool.QueryRow(ctx,
			`INSERT INTO routes (origin, destination, distance_km) VALUES ($1,'B',100) RETURNING id`,
			"R"+itoa(i),
		).Scan(&routeID); err != nil {
			t.Fatalf("route: %v", err)
		}
		if err := pool.QueryRow(ctx,
			`INSERT INTO orders (cargo_name, weight_tons, order_date, route_id, status)
			 VALUES ('Cargo', 5, '2026-12-22', $1, 'new') RETURNING id`, routeID,
		).Scan(&orderID); err != nil {
			t.Fatalf("order: %v", err)
		}
		if err := pool.QueryRow(ctx,
			`INSERT INTO vehicles (model_name, plate_number, capacity_tons, min_licence, status)
			 VALUES ('V', $1, 20, 'B', 'available') RETURNING id`, "P"+itoa(i),
		).Scan(&vehicleID); err != nil {
			t.Fatalf("vehicle: %v", err)
		}
		inputs[i] = newInput(orderID, driverID, vehicleID)
	}

	var (
		mu      sync.Mutex
		okCount int
		busy    int
		other   int
	)
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(in AssignInput) {
			defer wg.Done()
			_, err := store.Assign(ctx, in)
			mu.Lock()
			defer mu.Unlock()
			switch {
			case err == nil:
				okCount++
			case errors.Is(err, ErrDriverBusy):
				busy++
			default:
				other++
			}
		}(inputs[i])
	}
	wg.Wait()

	if okCount != 1 {
		t.Fatalf("success: got %d, want 1", okCount)
	}
	if busy != n-1 {
		t.Fatalf("ErrDriverBusy: got %d, want %d (other=%d)", busy, n-1, other)
	}
}

func TestTripStore_Assign_RaceOneOrderManyDrivers(t *testing.T) {
	pool := testPool(t)
	store := NewTripStore(pool)
	ctx := context.Background()

	const n = 20
	orderID, _, vehicleID := seedMinimal(t, pool, "available", nil)

	driverIDs := make([]int, n)
	// первый водитель уже из seedMinimal — переиспользуем vehicle, разных водителей
	for i := 0; i < n; i++ {
		if err := pool.QueryRow(ctx,
			`INSERT INTO drivers (full_name, phone, licence_category, status)
			 VALUES ($1, $2, 'CE', 'available') RETURNING id`,
			"D"+itoa(i), "7900"+itoa(1000000+i),
		).Scan(&driverIDs[i]); err != nil {
			t.Fatalf("driver: %v", err)
		}
	}

	var (
		mu      sync.Mutex
		okCount int
		notNew  int
		other   int
	)
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(driverID int) {
			defer wg.Done()
			_, err := store.Assign(ctx, newInput(orderID, driverID, vehicleID))
			mu.Lock()
			defer mu.Unlock()
			switch {
			case err == nil:
				okCount++
			case errors.Is(err, ErrOrderNotNew):
				notNew++
			default:
				other++
			}
		}(driverIDs[i])
	}
	wg.Wait()

	if okCount != 1 {
		t.Fatalf("success: got %d, want 1 (other=%d)", okCount, other)
	}
	// остальные — OrderNotNew; часть может поймать ErrVehicleBusy, если проверка машины
	// успеет раньше — тогда ослабь: okCount==1 && notNew+other==n-1
	if notNew+other != n-1 {
		t.Fatalf("failures: notNew=%d other=%d, want sum %d", notNew, other, n-1)
	}
}

func TestTripStore_StartCancel_Race(t *testing.T) {
	const rounds = 30
	for round := 0; round < rounds; round++ {
		t.Run("round_"+itoa(round), func(t *testing.T) {
			pool := testPool(t)
			store := NewTripStore(pool)
			tripID, in := seedAssignedTrip(t, pool)
			ctx := context.Background()

			var wg sync.WaitGroup
			wg.Add(2)
			go func() {
				defer wg.Done()
				_, _ = store.Start(ctx, tripID)
			}()
			go func() {
				defer wg.Done()
				_, _ = store.Cancel(ctx, tripID)
			}()
			wg.Wait()

			after := snapshot(t, pool, in)
			var tripStatus string
			if err := pool.QueryRow(ctx,
				`SELECT status FROM trips WHERE id = $1`, tripID,
			).Scan(&tripStatus); err != nil {
				t.Fatalf("trip status: %v", err)
			}

			// Мир A: Cancel победил
			worldCancel := tripStatus == statusCancelled &&
				after.order == statusNew &&
				after.driver == statusAvailable &&
				after.vehicle == statusAvailable

			// Мир B: Start победил
			worldStart := tripStatus == statusInProgress &&
				after.order == statusInProgress &&
				after.driver == statusOnTrip &&
				after.vehicle == statusOnTrip

			if !worldCancel && !worldStart {
				t.Fatalf("mixed/invalid state: trip=%s snapshot=%+v", tripStatus, after)
			}
		})
	}
}
