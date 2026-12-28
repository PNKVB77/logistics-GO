package repo

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"kultura-logistics/internal/domain"
)

type TripRepo struct {
	pool *pgxpool.Pool
	now  func() time.Time
}

func NewTripRepo(pool *pgxpool.Pool) *TripRepo {
	return &TripRepo{
		pool: pool,
		now:  time.Now,
	}
}

func NewTripRepoWithNow(pool *pgxpool.Pool, now func() time.Time) *TripRepo {
	if now == nil {
		now = time.Now
	}
	return &TripRepo{
		pool: pool,
		now:  now,
	}
}

func (r *TripRepo) Assign(ctx context.Context, in domain.AssignInput) (domain.Trip, error) {
	var trip domain.Trip
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		var orderStatus string
		var weightTons float64
		err := tx.QueryRow(ctx,
			"SELECT status, weight_tons FROM orders WHERE id = $1 FOR UPDATE",
			in.OrderID,
		).Scan(&orderStatus, &weightTons)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("locking order: %w", err)
		}
		if orderStatus != domain.StatusNew {
			return domain.ErrOrderNotNew
		}

		var driverStatus string
		var licenceCategory string
		var restUntil *time.Time
		err = tx.QueryRow(ctx,
			"SELECT status, licence_category, rest_until FROM drivers WHERE id = $1 FOR UPDATE",
			in.DriverID,
		).Scan(&driverStatus, &licenceCategory, &restUntil)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("locking driver: %w", err)
		}
		driverFree := driverStatus == domain.StatusAvailable ||
			(driverStatus == domain.StatusResting && restUntil != nil && !restUntil.After(r.now()))
		if !driverFree {
			return domain.ErrDriverBusy
		}

		var vehicleStatus string
		var minLicence string
		var capacityTons float64
		err = tx.QueryRow(ctx,
			"SELECT status, capacity_tons, min_licence FROM vehicles WHERE id = $1 FOR UPDATE",
			in.VehicleID,
		).Scan(&vehicleStatus, &capacityTons, &minLicence)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("locking vehicle: %w", err)
		}
		if vehicleStatus != domain.StatusAvailable {
			return domain.ErrVehicleBusy
		}
		if weightTons > capacityTons {
			return domain.ErrOverCapacity
		}
		if !domain.IsValidLicence(licenceCategory, minLicence) {
			return domain.ErrLicenceTooLow
		}

		err = scanTrip(tx.QueryRow(ctx,
			"INSERT INTO trips (order_id, driver_id, vehicle_id, trip_date, status) VALUES ($1, $2, $3, $4, 'assigned') "+
				"RETURNING "+tripColumns,
			in.OrderID, in.DriverID, in.VehicleID, in.TripDate,
		), &trip)
		if err != nil {
			return fmt.Errorf("creating trip: %w", err)
		}

		if _, err = tx.Exec(ctx, "UPDATE orders SET status = 'assigned' WHERE id = $1", in.OrderID); err != nil {
			return fmt.Errorf("update order: %w", err)
		}
		if _, err = tx.Exec(ctx, "UPDATE drivers SET status = 'on_trip' WHERE id = $1", in.DriverID); err != nil {
			return fmt.Errorf("update driver: %w", err)
		}
		if _, err = tx.Exec(ctx, "UPDATE vehicles SET status = 'on_trip' WHERE id = $1", in.VehicleID); err != nil {
			return fmt.Errorf("update vehicle: %w", err)
		}
		return nil
	})
	if err != nil {
		return domain.Trip{}, err
	}
	return trip, nil
}

func (r *TripRepo) Start(ctx context.Context, tripID int) (domain.Trip, error) {
	var trip domain.Trip
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		err := scanTrip(tx.QueryRow(ctx, "SELECT "+tripColumns+" FROM trips WHERE id = $1 FOR UPDATE", tripID), &trip)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("locking trip: %w", err)
		}
		if trip.Status != domain.StatusAssigned {
			return domain.ErrInvalidTransition
		}
		err = scanTrip(tx.QueryRow(ctx,
			"UPDATE trips SET (status, started_at) = ('in_progress', $2) WHERE id = $1 RETURNING "+tripColumns,
			tripID, r.now(),
		), &trip)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("update trip: %w", err)
		}
		if _, err = tx.Exec(ctx, "UPDATE orders SET status = 'in_progress' WHERE id = $1", trip.OrderID); err != nil {
			return fmt.Errorf("update order: %w", err)
		}
		return nil
	})
	if err != nil {
		return domain.Trip{}, err
	}
	return trip, nil
}

func (r *TripRepo) Complete(ctx context.Context, tripID int) (domain.Trip, error) {
	var trip domain.Trip
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		err := scanTrip(tx.QueryRow(ctx, "SELECT "+tripColumns+" FROM trips WHERE id = $1 FOR UPDATE", tripID), &trip)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("locking trip: %w", err)
		}
		if trip.Status != domain.StatusInProgress {
			return domain.ErrInvalidTransition
		}
		var distance float64
		err = tx.QueryRow(ctx,
			"SELECT r.distance_km FROM orders AS o JOIN routes AS r ON r.id = o.route_id WHERE o.id = $1",
			trip.OrderID,
		).Scan(&distance)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("fetching distance: %w", err)
		}
		restUntil := r.now().Add(domain.RestCalculation(distance))
		err = scanTrip(tx.QueryRow(ctx,
			"UPDATE trips SET status = 'done' WHERE id = $1 RETURNING "+tripColumns,
			tripID,
		), &trip)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("updating trip: %w", err)
		}
		if _, err = tx.Exec(ctx, "UPDATE orders SET status = 'done' WHERE id = $1", trip.OrderID); err != nil {
			return fmt.Errorf("update order: %w", err)
		}
		if _, err = tx.Exec(ctx, "UPDATE drivers SET (status, rest_until) = ('resting', $2) WHERE id = $1", trip.DriverID, restUntil); err != nil {
			return fmt.Errorf("update driver: %w", err)
		}
		if _, err = tx.Exec(ctx, "UPDATE vehicles SET status = 'available' WHERE id = $1", trip.VehicleID); err != nil {
			return fmt.Errorf("update vehicle: %w", err)
		}
		return nil
	})
	if err != nil {
		return domain.Trip{}, err
	}
	return trip, nil
}

func (r *TripRepo) Cancel(ctx context.Context, tripID int) (domain.Trip, error) {
	var trip domain.Trip
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		err := scanTrip(tx.QueryRow(ctx, "SELECT "+tripColumns+" FROM trips WHERE id = $1 FOR UPDATE", tripID), &trip)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("locking trip: %w", err)
		}
		if trip.Status == domain.StatusDone || trip.Status == domain.StatusCancelled {
			return domain.ErrInvalidTransition
		}
		err = scanTrip(tx.QueryRow(ctx,
			"UPDATE trips SET status = 'cancelled' WHERE id = $1 RETURNING "+tripColumns,
			tripID,
		), &trip)
		if err != nil {
			return fmt.Errorf("update trip: %w", err)
		}
		if _, err = tx.Exec(ctx, "UPDATE orders SET status = 'new' WHERE id = $1", trip.OrderID); err != nil {
			return fmt.Errorf("update order: %w", err)
		}
		if _, err = tx.Exec(ctx, "UPDATE drivers SET status = 'available' WHERE id = $1", trip.DriverID); err != nil {
			return fmt.Errorf("update driver: %w", err)
		}
		if _, err = tx.Exec(ctx, "UPDATE vehicles SET status = 'available' WHERE id = $1", trip.VehicleID); err != nil {
			return fmt.Errorf("update vehicle: %w", err)
		}
		return nil
	})
	if err != nil {
		return domain.Trip{}, err
	}
	return trip, nil
}

func (r *TripRepo) Get(ctx context.Context, id int) (domain.Trip, error) {
	var trip domain.Trip
	err := scanTrip(r.pool.QueryRow(ctx, "SELECT "+tripColumns+" FROM trips WHERE id = $1", id), &trip)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Trip{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Trip{}, fmt.Errorf("getting trip: %w", err)
	}
	return trip, nil
}

func (r *TripRepo) List(ctx context.Context, status string) ([]domain.Trip, error) {
	rows, err := r.pool.Query(ctx,
		"SELECT "+tripColumns+" FROM trips WHERE ($1 = '' OR status = $1) ORDER BY id ASC",
		status,
	)
	if err != nil {
		return nil, fmt.Errorf("listing trips: %w", err)
	}
	defer rows.Close()

	list := make([]domain.Trip, 0)
	for rows.Next() {
		var trip domain.Trip
		if err := scanTrip(rows, &trip); err != nil {
			return nil, fmt.Errorf("scanning trip: %w", err)
		}
		list = append(list, trip)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating trips: %w", err)
	}
	return list, nil
}
