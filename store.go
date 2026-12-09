package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrNotFound возвращается, когда сущности с таким id нет.
var ErrNotFound = errors.New("not found")

// ErrPlateExists возвращается, при дубле номера
var ErrPlateExists = errors.New("plate already exists")

// Хендлер превращает её в 404 через errors.Is.

// DriverStore хранит водителей в памяти.
// Используется только через указатель (*DriverStore): копия структуры с мьютексом сломана.
type DriverStore struct {
	mu     sync.RWMutex // защищает ВСЕ поля ниже: и nextID, и items
	nextID int
	items  map[int]Driver
}
type VehicleStore struct {
	pool *pgxpool.Pool
}
type RouteStore struct {
	mu     sync.RWMutex
	nextID int
	items  map[int]Route
}

func NewRouteStore() *RouteStore {
	return &RouteStore{
		mu:     sync.RWMutex{},
		nextID: 1,
		items:  make(map[int]Route),
	}
}
func NewVehicleStore(pool *pgxpool.Pool) *VehicleStore {
	return &VehicleStore{
		pool: pool,
	}
}
func NewDriverStore() *DriverStore {
	return &DriverStore{
		nextID: 1,
		items:  make(map[int]Driver),
	}
}

// List возвращает всех водителей, отсортированных по ID.
// Это готовый образец того, как выглядит метод чтения: смотри, что и в каком порядке делается.
func (s *DriverStore) List() []Driver {
	// Чтение: достаточно RLock, читать могут несколько горутин одновременно.
	s.mu.RLock()
	defer s.mu.RUnlock()

	// make с нулевой длиной даёт пустой слайс, а не nil: в JSON будет [], а не null.
	result := make([]Driver, 0, len(s.items))
	for _, d := range s.items {
		result = append(result, d) // кладём копии, а не ссылки на внутренности map
	}

	// Порядок обхода map случайный. Без сортировки ответ и тесты будут «плавать».
	slices.SortFunc(result, func(a, b Driver) int { return cmp.Compare(a.ID, b.ID) })
	return result
}

// Create сохраняет водителя и возвращает его с выданным ID.
// Выдача ID и вставка в map должны идти под ОДНИМ Lock, иначе два запроса получат один ID.
// Статус при создании ставит хендлер или этот метод (решение за тобой, зафиксируй в README).
func (s *DriverStore) Create(d Driver) Driver {
	s.mu.Lock()
	defer s.mu.Unlock()
	d.ID = s.nextID
	s.nextID++
	s.items[d.ID] = d
	return d
}

// Get возвращает водителя по ID или ErrNotFound.
func (s *DriverStore) Get(id int) (Driver, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	existing, ok := s.items[id]
	if !ok {
		return Driver{}, ErrNotFound
	}
	return existing, nil
}

// Update меняет ФИО, телефон и категорию прав. Статус и rest_until через PUT не меняются (ТЗ).
// в него только разрешённые поля из d; сохранить обратно в map; вернуть результат.
func (s *DriverStore) Update(id int, d Driver) (Driver, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	existing, ok := s.items[id]
	if !ok {
		return Driver{}, ErrNotFound
	}
	// Переносим только то, что PUT имеет право менять. ID, Status и RestUntil остаются как были.
	existing.FullName = d.FullName
	existing.Phone = d.Phone
	existing.LicenceCategory = d.LicenceCategory
	s.items[id] = existing // в map лежат копии, без этой строки изменение потеряется
	return existing, nil
}

// Delete удаляет водителя или возвращает ErrNotFound.
// Правило «нельзя удалить водителя с активным рейсом» (409) добавится на этапе 5-6,
// сейчас его не делаем.
func (s *DriverStore) Delete(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.items[id]; !ok {
		return ErrNotFound
	}
	delete(s.items, id)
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

func (s *VehicleStore) Update(ctx context.Context, id int, d Vehicle) (Vehicle, error) {
	err := s.pool.QueryRow(ctx,
		"UPDATE vehicles SET (model_name, plate_number, capacity_tons, min_licence) = ($1, $2, $3, $4) "+
			"WHERE id = $5 RETURNING id, model_name, plate_number, capacity_tons, min_licence, status",
		d.ModelName, d.PlateNumber, d.CapacityTons, d.MinLicence, id).Scan(&d.ID, &d.ModelName, &d.PlateNumber, &d.CapacityTons, &d.MinLicence, &d.Status)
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
	return d, nil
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

func (r *RouteStore) List() []Route {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]Route, 0, len(r.items))
	for _, route := range r.items {
		result = append(result, route)
	}
	slices.SortFunc(result, func(a, b Route) int { return cmp.Compare(a.ID, b.ID) })
	return result
}

func (r *RouteStore) Create(d Route) Route {
	r.mu.Lock()
	defer r.mu.Unlock()
	d.ID = r.nextID
	r.nextID++
	r.items[d.ID] = d
	return d
}

func (r *RouteStore) Get(id int) (Route, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	existing, ok := r.items[id]
	if !ok {
		return Route{}, ErrNotFound
	}
	return existing, nil
}

func (r *RouteStore) Update(id int, d Route) (Route, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	existing, ok := r.items[id]
	if !ok {
		return Route{}, ErrNotFound
	}
	existing.Origin = d.Origin
	existing.Destination = d.Destination
	existing.DistanceKM = d.DistanceKM
	r.items[id] = existing
	return existing, nil
}

func (r *RouteStore) Delete(id int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.items[id]; !ok {
		return ErrNotFound
	}
	delete(r.items, id)
	return nil
}
