package main

import (
	"cmp"
	"errors"
	"slices"
	"sync"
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
	mu     sync.RWMutex
	nextID int
	items  map[int]Vehicle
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
func NewVehicleStore() *VehicleStore {
	return &VehicleStore{
		nextID: 1,
		items:  make(map[int]Vehicle),
	}
}
func NewDriverStore() *DriverStore {
	return &DriverStore{
		nextID: 1,
		items:  make(map[int]Driver),
	}
}

// plateTaken сообщает, занят ли номер другой машиной (машину с id exceptID не считаем).
// Вызывать только при уже взятой блокировке: сама она мьютекс не берёт.
func (vs *VehicleStore) plateTaken(plate string, expectingId int) bool {
	for id, v := range vs.items {
		if id != expectingId && v.PlateNumber == plate {
			return true
		}
	}
	return false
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
func (s *VehicleStore) List() []Vehicle {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]Vehicle, 0, len(s.items))
	for _, v := range s.items {
		result = append(result, v)
	}
	slices.SortFunc(result, func(a, b Vehicle) int { return cmp.Compare(a.ID, b.ID) })
	return result
}
func (s *VehicleStore) Create(d Vehicle) (Vehicle, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.plateTaken(d.PlateNumber, 0) {
		return Vehicle{}, ErrPlateExists
	}
	d.ID = s.nextID
	s.nextID++
	s.items[d.ID] = d
	return d, nil
}
func (s *VehicleStore) Get(id int) (Vehicle, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	existing, ok := s.items[id]
	if !ok {
		return Vehicle{}, ErrNotFound
	}
	return existing, nil
}
func (s *VehicleStore) Update(id int, d Vehicle) (Vehicle, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	existing, ok := s.items[id]
	if !ok {
		return Vehicle{}, ErrNotFound
	}
	// Свой собственный номер оставить можно, поэтому саму машину из проверки исключаем.
	if s.plateTaken(d.PlateNumber, id) {
		return Vehicle{}, ErrPlateExists
	}
	existing.ModelName = d.ModelName
	existing.PlateNumber = d.PlateNumber
	existing.CapacityTons = d.CapacityTons
	existing.MinLicence = d.MinLicence
	s.items[id] = existing
	return existing, nil
}
func (s *VehicleStore) Delete(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.items[id]
	if !ok {
		return ErrNotFound
	}
	delete(s.items, id)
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
