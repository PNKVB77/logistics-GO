package main

import (
	"cmp"
	"errors"
	"slices"
	"sync"
)

// ErrNotFound возвращается, когда сущности с таким id нет.
// Хендлер превращает её в 404 через errors.Is.
var ErrNotFound = errors.New("not found")

// DriverStore хранит водителей в памяти.
// Используется только через указатель (*DriverStore): копия структуры с мьютексом сломана.
type DriverStore struct {
	mu     sync.RWMutex // защищает ВСЕ поля ниже: и nextID, и items
	nextID int
	items  map[int]Driver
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
