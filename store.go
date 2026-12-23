package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrNotFound возвращается, когда сущности с таким id нет.
var ErrNotFound = errors.New("not found")

// ErrPlateExists возвращается, при дубле номера
var ErrPlateExists = errors.New("plate already exists")

// ErrInfoExists возвращается, при дубле ФИО или телефона
var ErrInfoExists = errors.New("full_name or phone already in use")

// ErrOriginDestinationExists возвращается, при дубле отправитель-назначение
var ErrOriginDestinationExists = errors.New("origin-destination already exists")

// ErrInvalidRouteId возвращается, когда id маршута ну указан или ноль.
var ErrInvalidRouteId = errors.New("invalid route id")

// ErrRouteInUse возвращается, при удаление маршута с активным заказом
var ErrRouteInUse = errors.New("route already in use")

type TripRepo interface {
	Assign(ctx context.Context, in AssignInput) (Trip, error)
	Start(ctx context.Context, tripID int) (Trip, error)
	Cancel(ctx context.Context, tripID int) (Trip, error)
	Complete(ctx context.Context, tripID int) (Trip, error)
	Get(ctx context.Context, id int) (Trip, error)
	List(ctx context.Context, state string) ([]Trip, error)
}
type DriverStore struct {
	pool *pgxpool.Pool
}
type VehicleStore struct {
	pool *pgxpool.Pool
}
type RouteStore struct {
	pool *pgxpool.Pool
}

type OrderStore struct {
	pool *pgxpool.Pool
}

type TripStore struct {
	pool *pgxpool.Pool
	now  func() time.Time
}

func NewTripStore(pool *pgxpool.Pool) *TripStore {
	return &TripStore{
		pool: pool,
		now:  time.Now,
	}
}

func NewOrderStore(pool *pgxpool.Pool) *OrderStore {
	return &OrderStore{
		pool: pool,
	}
}

func NewRouteStore(pool *pgxpool.Pool) *RouteStore {
	return &RouteStore{
		pool: pool,
	}
}
func NewVehicleStore(pool *pgxpool.Pool) *VehicleStore {
	return &VehicleStore{
		pool: pool,
	}
}
func NewDriverStore(pool *pgxpool.Pool) *DriverStore {
	return &DriverStore{
		pool: pool,
	}
}

// List возвращает всех водителей, отсортированных по ID.
// Это готовый образец того, как выглядит метод чтения
func (s *DriverStore) List(ctx context.Context) ([]Driver, error) {
	var driver []Driver
	rows, err := s.pool.Query(ctx, "SELECT id, full_name, phone, licence_category, status, rest_until FROM drivers "+
		"ORDER BY id ASC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := make([]Driver, 0)
	for rows.Next() {
		var d Driver
		if err := rows.Scan(&d.ID, &d.FullName, &d.Phone, &d.LicenceCategory, &d.Status, &d.RestUntil); err != nil {
			return driver, fmt.Errorf("listing drivers: %w", err)
		}
		list = append(list, d)
	}
	if err := rows.Err(); err != nil {
		return driver, fmt.Errorf("listing drivers: %w", err)
	}
	return list, nil
}

// Create сохраняет водителя и возвращает его с выданным ID.
func (s *DriverStore) Create(ctx context.Context, d Driver) (Driver, error) {
	err := s.pool.QueryRow(ctx,
		"INSERT INTO drivers (full_name, phone, licence_category, status) VALUES ($1, $2, $3, $4) "+
			"RETURNING id, full_name, phone, licence_category, status, rest_until", d.FullName, d.Phone, d.LicenceCategory,
		d.Status).Scan(&d.ID, &d.FullName, &d.Phone, &d.LicenceCategory, &d.Status, &d.RestUntil)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return Driver{}, ErrInfoExists
		}
	}
	if err != nil {
		return Driver{}, fmt.Errorf("creating driver: %w", err)
	}
	return d, nil
}

// Get возвращает водителя по ID или ErrNotFound.
func (s *DriverStore) Get(ctx context.Context, id int) (Driver, error) {
	var d Driver
	err := s.pool.QueryRow(ctx,
		"SELECT id, full_name, phone, licence_category, status, rest_until FROM drivers "+
			"WHERE id = $1", id).Scan(&d.ID, &d.FullName, &d.Phone, &d.LicenceCategory, &d.Status, &d.RestUntil)
	if errors.Is(err, pgx.ErrNoRows) {
		return Driver{}, ErrNotFound
	}
	if err != nil {
		return Driver{}, fmt.Errorf("getting driver: %w", err)
	}
	return d, nil
}

// Update меняет ФИО, телефон и категорию прав. Статус и rest_until через PUT не меняются (ТЗ).
func (s *DriverStore) Update(ctx context.Context, id int, d Driver) (Driver, error) {
	err := s.pool.QueryRow(ctx,
		"UPDATE drivers SET (full_name, phone, licence_category) = ($1, $2, $3) WHERE id = $4 "+
			"RETURNING id, full_name, phone, licence_category, status, rest_until", d.FullName, d.Phone,
		d.LicenceCategory, id).Scan(&d.ID, &d.FullName, &d.Phone, &d.LicenceCategory, &d.Status, &d.RestUntil)
	if errors.Is(err, pgx.ErrNoRows) {
		return Driver{}, ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return Driver{}, ErrInfoExists
		}
	}
	if err != nil {
		return Driver{}, fmt.Errorf("updating driver: %w", err)
	}
	return d, nil
}

// Delete удаляет водителя или возвращает ErrNotFound.
// Правило «нельзя удалить водителя с активным рейсом» (409) добавится на этапе 5-6,
// сейчас его не делаем.
func (s *DriverStore) Delete(ctx context.Context, id int) error {
	tag, err := s.pool.Exec(ctx, "DELETE FROM drivers WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("deleting driver: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
func (s *VehicleStore) List(ctx context.Context) ([]Vehicle, error) {
	var vehicle []Vehicle
	rows, err := s.pool.Query(ctx, "SELECT id, model_name, plate_number, capacity_tons, "+
		"min_licence, status FROM vehicles ORDER BY id ASC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := make([]Vehicle, 0)
	for rows.Next() {
		var v Vehicle
		if err := rows.Scan(&v.ID, &v.ModelName, &v.PlateNumber, &v.CapacityTons, &v.MinLicence, &v.Status); err != nil {
			return vehicle, fmt.Errorf("listing vehicles: %w", err)
		}
		list = append(list, v)
	}
	if err := rows.Err(); err != nil {
		return vehicle, fmt.Errorf("listing vehicles: %w", err)
	}
	return list, nil
}
func (s *VehicleStore) Create(ctx context.Context, v Vehicle) (Vehicle, error) {
	err := s.pool.QueryRow(ctx,
		"INSERT INTO vehicles(model_name, plate_number, capacity_tons, min_licence, status) VALUES ($1, $2, $3, $4, $5) "+
			"RETURNING id, model_name, plate_number, capacity_tons, min_licence, status",
		v.ModelName, v.PlateNumber, v.CapacityTons, v.MinLicence, v.Status,
	).Scan(&v.ID, &v.ModelName, &v.PlateNumber, &v.CapacityTons, &v.MinLicence, &v.Status)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return Vehicle{}, ErrPlateExists
		}
	}
	if err != nil {
		return Vehicle{}, fmt.Errorf("creating vehicle: %w", err)
	}
	return v, nil
}

func (s *VehicleStore) Get(ctx context.Context, id int) (Vehicle, error) {
	var v Vehicle
	err := s.pool.QueryRow(ctx, "SELECT id, model_name, plate_number, capacity_tons,min_licence, status FROM vehicles "+
		"WHERE id = $1", id).Scan(&v.ID, &v.ModelName, &v.PlateNumber, &v.CapacityTons, &v.MinLicence, &v.Status)
	if errors.Is(err, pgx.ErrNoRows) {
		return Vehicle{}, ErrNotFound
	}
	if err != nil {
		return Vehicle{}, fmt.Errorf("getting vehicle: %w", err)
	}
	return v, nil
}

func (s *VehicleStore) Update(ctx context.Context, id int, v Vehicle) (Vehicle, error) {
	err := s.pool.QueryRow(ctx,
		"UPDATE vehicles SET (model_name, plate_number, capacity_tons, min_licence) = ($1, $2, $3, $4) "+
			"WHERE id = $5 RETURNING id, model_name, plate_number, capacity_tons, min_licence, status",
		v.ModelName, v.PlateNumber, v.CapacityTons, v.MinLicence, id).Scan(&v.ID, &v.ModelName, &v.PlateNumber, &v.CapacityTons, &v.MinLicence, &v.Status)
	if errors.Is(err, pgx.ErrNoRows) {
		return Vehicle{}, ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return Vehicle{}, ErrPlateExists
		}
	}
	if err != nil {
		return Vehicle{}, fmt.Errorf("updating vehicle: %w", err)
	}
	return v, nil
}

func (s *VehicleStore) Delete(ctx context.Context, id int) error {
	tag, err := s.pool.Exec(ctx, "DELETE FROM vehicles WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("deleting vehicle: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *RouteStore) List(ctx context.Context) ([]Route, error) {
	var route []Route
	rows, err := r.pool.Query(ctx,
		"SELECT id, origin, destination, distance_km FROM routes ORDER BY id ASC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := make([]Route, 0)
	for rows.Next() {
		var rt Route
		if err := rows.Scan(&rt.ID, &rt.Origin, &rt.Destination, &rt.DistanceKM); err != nil {
			return nil, fmt.Errorf("listing routes: %w", err)
		}
		list = append(list, rt)
	}
	if err := rows.Err(); err != nil {
		return route, fmt.Errorf("listing routes: %w", err)
	}
	return list, nil
}

func (r *RouteStore) Create(ctx context.Context, rt Route) (Route, error) {
	err := r.pool.QueryRow(ctx,
		"INSERT INTO routes (origin, destination, distance_km) VALUES ($1, $2, $3) "+
			"RETURNING id, origin, destination, distance_km", rt.Origin, rt.Destination, rt.DistanceKM).Scan(&rt.ID, &rt.Origin, &rt.Destination, &rt.DistanceKM)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return Route{}, ErrOriginDestinationExists
		}
	}
	if err != nil {
		return Route{}, fmt.Errorf("creating route: %w", err)
	}
	return rt, nil
}

func (r *RouteStore) Get(ctx context.Context, id int) (Route, error) {
	var route Route
	err := r.pool.QueryRow(ctx, "SELECT id, origin, destination, distance_km FROM routes "+
		"WHERE id = $1", id).Scan(&route.ID, &route.Origin, &route.Destination, &route.DistanceKM)
	if errors.Is(err, pgx.ErrNoRows) {
		return Route{}, ErrNotFound
	}
	if err != nil {
		return Route{}, fmt.Errorf("getting route: %w", err)
	}
	return route, nil
}

func (r *RouteStore) Update(ctx context.Context, id int, rt Route) (Route, error) {
	err := r.pool.QueryRow(ctx,
		"UPDATE routes SET (origin, destination, distance_km) = ($1, $2, $3) "+
			"WHERE id = $4 RETURNING id, origin, destination, distance_km",
		rt.Origin, rt.Destination, rt.DistanceKM, id).Scan(&rt.ID, &rt.Origin, &rt.Destination, &rt.DistanceKM)
	if errors.Is(err, pgx.ErrNoRows) {
		return Route{}, ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return Route{}, ErrOriginDestinationExists
		}
	}
	if err != nil {
		return Route{}, fmt.Errorf("updating route: %w", err)
	}
	return rt, nil
}

func (r *RouteStore) Delete(ctx context.Context, id int) error {
	tag, err := r.pool.Exec(ctx, "DELETE FROM routes WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("deleting route: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (o *OrderStore) List(ctx context.Context, status string) ([]Order, error) {
	var order []Order
	rows, err := o.pool.Query(ctx, "SELECT id, cargo_name, weight_tons, order_date, route_id, status FROM orders "+
		"WHERE ($1 = '' OR status = $1) ORDER BY id ASC", status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := make([]Order, 0)
	for rows.Next() {
		var ord Order
		if err := rows.Scan(&ord.ID, &ord.CargoName, &ord.WeightTons, &ord.OrderDate, &ord.RouteID, &ord.Status); err != nil {
			return order, fmt.Errorf("listing orders: %w", err)
		}
		list = append(list, ord)
	}
	if err := rows.Err(); err != nil {
		return order, fmt.Errorf("listing orders: %w", err)
	}
	return list, nil
}

func (o *OrderStore) Create(ctx context.Context, ord Order) (Order, error) {
	err := o.pool.QueryRow(ctx, "INSERT INTO orders (cargo_name, weight_tons, order_date, route_id, status) VALUES ($1, $2, $3, $4, $5) "+
		"RETURNING id, cargo_name, weight_tons, order_date, route_id, status", ord.CargoName, ord.WeightTons, ord.OrderDate, ord.RouteID,
		ord.Status).Scan(&ord.ID, &ord.CargoName, &ord.WeightTons, &ord.OrderDate, &ord.RouteID, &ord.Status)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23503":
			return Order{}, ErrInvalidRouteId
		}
	}
	if err != nil {
		return Order{}, fmt.Errorf("creating order: %w", err)
	}
	return ord, nil
}

func (o *OrderStore) Get(ctx context.Context, id int) (Order, error) {
	var ord Order
	err := o.pool.QueryRow(ctx, "SELECT id, cargo_name, weight_tons, order_date, route_id, status FROM orders "+
		"WHERE id = $1", id).Scan(&ord.ID, &ord.CargoName, &ord.WeightTons, &ord.OrderDate, &ord.RouteID, &ord.Status)
	if errors.Is(err, pgx.ErrNoRows) {
		return Order{}, ErrNotFound
	}
	if err != nil {
		return Order{}, fmt.Errorf("getting order: %w", err)
	}
	return ord, nil
}

func (o *OrderStore) Update(ctx context.Context, id int, ord Order) (Order, error) {
	err := o.pool.QueryRow(ctx, "UPDATE orders SET (cargo_name, weight_tons, order_date, route_id, status) = ($1, $2, $3, $4, $5) "+
		"WHERE id = $6 RETURNING id, cargo_name, weight_tons, order_date, route_id, status", ord.CargoName,
		ord.WeightTons, ord.OrderDate, ord.RouteID, ord.Status, id).Scan(&ord.ID, &ord.CargoName,
		&ord.WeightTons, &ord.OrderDate, &ord.RouteID, &ord.Status)
	if errors.Is(err, pgx.ErrNoRows) {
		return Order{}, ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23503":
			return Order{}, ErrInvalidRouteId
		}
	}
	if err != nil {
		return Order{}, fmt.Errorf("updating order: %w", err)
	}
	return ord, nil
}

func (o *OrderStore) Delete(ctx context.Context, id int) error {
	tag, err := o.pool.Exec(ctx, "DELETE FROM orders WHERE id = $1", id)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23503":
			return ErrRouteInUse
		}
	}
	if err != nil {
		return fmt.Errorf("deleting order: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (t *TripStore) Assign(ctx context.Context, in AssignInput) (Trip, error) {
	var trip Trip
	err := pgx.BeginFunc(ctx, t.pool, func(tx pgx.Tx) error {
		var orderStatus string
		var weightTons float64
		err := tx.QueryRow(ctx,
			"SELECT status, weight_tons FROM orders WHERE id = $1 FOR UPDATE ", in.OrderID).Scan(&orderStatus, &weightTons)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("locking order: %w", err)
		}
		if orderStatus != "new" {
			return ErrOrderNotNew
		}

		var driverStatus string
		var licenceCategory string
		var restUntil *time.Time
		err = tx.QueryRow(ctx,
			"SELECT status, licence_category, rest_until FROM drivers WHERE id = $1 FOR UPDATE ", in.DriverID).Scan(
			&driverStatus, &licenceCategory, &restUntil)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("locking driver: %w", err)
		}
		driverFree := driverStatus == "available" ||
			(driverStatus == "resting" && restUntil != nil && !restUntil.After(t.now()))
		if !driverFree {
			return ErrDriverBusy
		}
		var vehicleStatus string
		var minLicence string
		var capacityTons float64
		err = tx.QueryRow(ctx,
			"SELECT status, capacity_tons, min_licence FROM vehicles WHERE id = $1 FOR UPDATE ", in.VehicleID).Scan(&vehicleStatus,
			&capacityTons, &minLicence)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("locking vehicle: %w", err)
		}
		if vehicleStatus != "available" {
			return ErrVehicleBusy
		}
		if weightTons > capacityTons {
			return ErrOverCapacity
		}
		if !isValidLicence(licenceCategory, minLicence) {
			return ErrLicenceTooLow
		}

		err = tx.QueryRow(ctx, "INSERT INTO trips (order_id, driver_id, vehicle_id, trip_date, status) VALUES ($1, $2, $3, $4, 'assigned') "+
			"RETURNING id, order_id, driver_id, vehicle_id, trip_date, status, notes, started_at", in.OrderID, in.DriverID, in.VehicleID, in.TripDate).Scan(&trip.ID, &trip.OrderID, &trip.DriverID,
			&trip.VehicleID, &trip.TripDate, &trip.Status, &trip.Notes, &trip.StartedAt)
		if err != nil {
			return fmt.Errorf("creating trip: %w", err)
		}

		_, err = tx.Exec(ctx, "UPDATE orders SET status = 'assigned' WHERE id = $1", in.OrderID)
		if err != nil {
			return fmt.Errorf("update order: %w", err)
		}
		_, err = tx.Exec(ctx, "UPDATE drivers SET status = 'on_trip' WHERE id = $1", in.DriverID)
		if err != nil {
			return fmt.Errorf("update driver: %w", err)
		}
		_, err = tx.Exec(ctx, "UPDATE vehicles SET status = 'on_trip' WHERE id = $1", in.VehicleID)
		if err != nil {
			return fmt.Errorf("update vehicle: %w", err)
		}

		return nil
	})
	if err != nil {
		return Trip{}, err
	}
	return trip, nil
}
func (t *TripStore) Start(ctx context.Context, tripID int) (Trip, error) {
	var trip Trip
	err := pgx.BeginFunc(ctx, t.pool, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, "SELECT order_id, driver_id, vehicle_id, status FROM trips WHERE id = $1 FOR UPDATE", tripID).Scan(&trip.OrderID,
			&trip.DriverID, &trip.VehicleID, &trip.Status)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("locking trip: %w", err)
		}
		if trip.Status != "assigned" {
			return ErrInvalidTransition
		}
		trip.ID = tripID

		err = tx.QueryRow(ctx, "UPDATE trips SET (status, started_at) = ('in_progress', $2) WHERE id = $1 "+
			"RETURNING id, order_id, driver_id, vehicle_id, trip_date, status, notes, started_at", tripID, t.now()).Scan(&trip.ID, &trip.OrderID, &trip.DriverID,
			&trip.VehicleID, &trip.TripDate, &trip.Status, &trip.Notes, &trip.StartedAt)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("update trip: %w", err)
		}
		_, err = tx.Exec(ctx, "UPDATE orders SET status = 'in_progress' WHERE id = $1", trip.OrderID)
		if err != nil {
			return fmt.Errorf("update order: %w", err)
		}
		return nil
	})
	if err != nil {
		return Trip{}, err
	}
	return trip, nil
}
func (t *TripStore) Complete(ctx context.Context, tripID int) (Trip, error) {
	var trip Trip
	err := pgx.BeginFunc(ctx, t.pool, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, "SELECT order_id, driver_id, vehicle_id, status FROM trips WHERE id = $1 FOR UPDATE", tripID).Scan(&trip.OrderID,
			&trip.DriverID, &trip.VehicleID, &trip.Status)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("locking trip: %w", err)
		}
		if trip.Status != "in_progress" {
			return ErrInvalidTransition
		}
		trip.ID = tripID

		var distance float64
		err = tx.QueryRow(ctx, "SELECT r.distance_km FROM orders AS o JOIN routes AS r ON r.id = o.route_id WHERE o.id = $1", trip.OrderID).Scan(&distance)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("fetching distance: %w", err)
		}
		restUntil := t.now().Add(restCalculation(distance))
		err = tx.QueryRow(ctx,
			"UPDATE trips SET status = 'done' WHERE id = $1 "+
				"RETURNING id, order_id, driver_id, vehicle_id, trip_date, status, notes, started_at",
			tripID).Scan(&trip.ID, &trip.OrderID, &trip.DriverID, &trip.VehicleID,
			&trip.TripDate, &trip.Status, &trip.Notes, &trip.StartedAt)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("updating trip: %w", err)
		}
		_, err = tx.Exec(ctx, "UPDATE orders SET status = 'done' WHERE id = $1", trip.OrderID)
		if err != nil {
			return fmt.Errorf("update order: %w", err)
		}
		_, err = tx.Exec(ctx, "UPDATE drivers SET (status, rest_until) = ('resting', $2) WHERE id = $1", trip.DriverID, restUntil)
		if err != nil {
			return fmt.Errorf("update driver: %w", err)
		}
		_, err = tx.Exec(ctx, "UPDATE vehicles SET status = 'available' WHERE id = $1", trip.VehicleID)
		if err != nil {
			return fmt.Errorf("update vehicle: %w", err)
		}
		return nil
	})
	if err != nil {
		return Trip{}, err
	}
	return trip, nil
}

func (t *TripStore) Cancel(ctx context.Context, tripID int) (Trip, error) {
	var trip Trip
	err := pgx.BeginFunc(ctx, t.pool, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, "SELECT order_id, driver_id, vehicle_id, status FROM trips WHERE id = $1 FOR UPDATE", tripID).Scan(&trip.OrderID,
			&trip.DriverID, &trip.VehicleID, &trip.Status)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("locking trip: %w", err)
		}
		if trip.Status == "done" || trip.Status == "cancelled" {
			return ErrInvalidTransition
		}
		trip.ID = tripID

		err = tx.QueryRow(ctx,
			"UPDATE trips SET status = 'cancelled' WHERE id = $1 "+
				"RETURNING id, order_id, driver_id, vehicle_id, trip_date, status, notes, started_at",
			tripID).Scan(&trip.ID, &trip.OrderID, &trip.DriverID, &trip.VehicleID,
			&trip.TripDate, &trip.Status, &trip.Notes, &trip.StartedAt)
		if err != nil {
			return fmt.Errorf("update trip: %w", err)
		}
		_, err = tx.Exec(ctx, "UPDATE orders SET status = 'new' WHERE id = $1", trip.OrderID)
		if err != nil {
			return fmt.Errorf("update order: %w", err)
		}
		_, err = tx.Exec(ctx, "UPDATE drivers SET status = 'available' WHERE id = $1", trip.DriverID)
		if err != nil {
			return fmt.Errorf("update driver: %w", err)
		}
		_, err = tx.Exec(ctx, "UPDATE vehicles SET status = 'available' WHERE id = $1", trip.VehicleID)
		if err != nil {
			return fmt.Errorf("update vehicle: %w", err)
		}
		return nil
	})
	if err != nil {
		return Trip{}, err
	}
	return trip, nil
}
func (t *TripStore) Get(ctx context.Context, id int) (Trip, error) {
	var trip Trip
	err := t.pool.QueryRow(ctx,
		`SELECT id, order_id, driver_id, vehicle_id, trip_date, status, notes, started_at, created_at
		 FROM trips WHERE id = $1`, id,
	).Scan(
		&trip.ID, &trip.OrderID, &trip.DriverID, &trip.VehicleID,
		&trip.TripDate, &trip.Status, &trip.Notes, &trip.StartedAt, &trip.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Trip{}, ErrNotFound
	}
	if err != nil {
		return Trip{}, fmt.Errorf("getting trip: %w", err)
	}
	return trip, nil
}

func (t *TripStore) List(ctx context.Context, status string) ([]Trip, error) {
	rows, err := t.pool.Query(ctx,
		`SELECT id, order_id, driver_id, vehicle_id, trip_date, status, notes, started_at, created_at
		 FROM trips
		 WHERE ($1 = '' OR status = $1)
		 ORDER BY id ASC`, status,
	)
	if err != nil {
		return nil, fmt.Errorf("listing trips: %w", err)
	}
	defer rows.Close()

	list := make([]Trip, 0)
	for rows.Next() {
		var trip Trip
		if err := rows.Scan(
			&trip.ID, &trip.OrderID, &trip.DriverID, &trip.VehicleID,
			&trip.TripDate, &trip.Status, &trip.Notes, &trip.StartedAt, &trip.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scanning trip: %w", err)
		}
		list = append(list, trip)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating trips: %w", err)
	}
	return list, nil
}
