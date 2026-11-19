package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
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

// Образец table-driven теста: проверяем только статус.
func TestCreateDriver_Status(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantStatus int
	}{
		{"valid", `{"full_name":"Иван","licence_category":"B"}`, http.StatusCreated},
		{"broken json", `{"full_name":`, http.StatusBadRequest},
		{"empty_body", `{""}`, http.StatusBadRequest},
		{"unknown field", `{"zzz": 1, "phone": "79101674887" "licence_category": "B"}`, http.StatusBadRequest},
		{"invalid full_name", `{"full_name": 123 }`, http.StatusBadRequest},
		{"invalid licence", `{"full_name":"Иван", "licence_category": "A"}`, http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newHandler(NewDriverStore(), NewVehicleStore())
			rec := do(t, h, http.MethodPost, "/drivers", tt.body)
			if rec.Code != tt.wantStatus {
				t.Fatalf("status: got %d, want %d, body: %s", rec.Code, tt.wantStatus, rec.Body.String())
			}
		})
	}
}

// Образец теста с проверкой тела: создали, получили, сравнили поля.
func TestCreateThenGetDriver(t *testing.T) {
	h := newHandler(NewDriverStore(), NewVehicleStore())

	rec := do(t, h, http.MethodPost, "/drivers", `{"full_name":"Иван","phone":"123","licence_category":"CE","status":"resting"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create status: got %d, body: %s", rec.Code, rec.Body.String())
	}
	var created Driver
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("bad JSON in response: %v", err)
	}
	// Ожидаемые значения написаны руками, а не посчитаны той же логикой.
	if created.ID != 1 || created.FullName != "Иван" || created.Status != "available" {
		t.Fatalf("unexpected created driver: %+v", created)
	}

	rec = do(t, h, http.MethodGet, "/drivers/1", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("get status: got %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Fatalf("content-type: got %q", ct)
	}
	var got Driver
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("bad JSON in response: %v", err)
	}
	if got != created {
		t.Fatalf("get returned %+v, want %+v", got, created)
	}
}

// TestGetDriver_Errors проверяет ошибки получения водителя по id.
func TestGetDriver_Errors(t *testing.T) {
	h := newHandler(NewDriverStore(), NewVehicleStore())
	tests := []struct {
		name       string
		path       string
		wantStatus int
	}{
		{"not found", "/drivers/999", http.StatusNotFound},
		{"invalid id abc", "/drivers/abc", http.StatusBadRequest},
		{"invalid id zero", "/drivers/0", http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := do(t, h, http.MethodGet, tt.path, "")
			if rec.Code != tt.wantStatus {
				t.Fatalf("status: got %d, want %d, body: %s", rec.Code, tt.wantStatus, rec.Body.String())
			}
		})
	}
}

// TestUpdateDriver проверяет обновление: статус и ID не меняются клиентом,
// 404 для несуществующего, 400 для плохого тела.
func TestUpdateDriver(t *testing.T) {
	h := newHandler(NewDriverStore(), NewVehicleStore())

	// Сначала создаём водителя.
	rec := do(t, h, http.MethodPost, "/drivers", `{"full_name":"Иван","phone":"123","licence_category":"B"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create status: got %d, body: %s", rec.Code, rec.Body.String())
	}
	var created Driver
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("bad JSON in create response: %v", err)
	}

	// Успешное обновление: меняем имя и телефон, пытаемся подсунуть другой status и id.
	body := `{"id":999,"full_name":"Пётр","phone":"456","licence_category":"CE","status":"resting"}`
	rec = do(t, h, http.MethodPut, "/drivers/1", body)
	if rec.Code != http.StatusOK {
		t.Fatalf("update status: got %d, body: %s", rec.Code, rec.Body.String())
	}
	var updated Driver
	if err := json.Unmarshal(rec.Body.Bytes(), &updated); err != nil {
		t.Fatalf("bad JSON in update response: %v", err)
	}
	// ID и status не должны измениться.
	if updated.ID != created.ID {
		t.Fatalf("id changed: got %d, want %d", updated.ID, created.ID)
	}
	if updated.Status != created.Status {
		t.Fatalf("status changed: got %q, want %q", updated.Status, created.Status)
	}
	if updated.FullName != "Пётр" || updated.Phone != "456" || updated.LicenceCategory != "CE" {
		t.Fatalf("fields not updated: %+v", updated)
	}

	// 404 для несуществующего id.
	rec = do(t, h, http.MethodPut, "/drivers/999", `{"full_name":"X","licence_category":"B"}`)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("update not found: got %d, want 404, body: %s", rec.Code, rec.Body.String())
	}

	// 400 для плохого тела (невалидная категория).
	rec = do(t, h, http.MethodPut, "/drivers/1", `{"full_name":"X","licence_category":"A"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("update bad body: got %d, want 400, body: %s", rec.Code, rec.Body.String())
	}

	// 400 для сломанного JSON.
	rec = do(t, h, http.MethodPut, "/drivers/1", `{"full_name":`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("update broken json: got %d, want 400, body: %s", rec.Code, rec.Body.String())
	}
}

// TestDeleteDriver проверяет удаление: 204 без тела, повторное получение 404, повторное удаление 404.
func TestDeleteDriver(t *testing.T) {
	h := newHandler(NewDriverStore(), NewVehicleStore())

	// Создаём водителя.
	rec := do(t, h, http.MethodPost, "/drivers", `{"full_name":"Иван","licence_category":"B"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create status: got %d, body: %s", rec.Code, rec.Body.String())
	}

	// Удаляем: ожидаем 204 и пустое тело.
	rec = do(t, h, http.MethodDelete, "/drivers/1", "")
	if rec.Code != http.StatusNoContent {
		t.Fatalf("delete status: got %d, want 204, body: %s", rec.Code, rec.Body.String())
	}
	if rec.Body.Len() != 0 {
		t.Fatalf("delete body should be empty, got %q", rec.Body.String())
	}

	// Повторное получение → 404.
	rec = do(t, h, http.MethodGet, "/drivers/1", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("get after delete: got %d, want 404, body: %s", rec.Code, rec.Body.String())
	}

	// Повторное удаление → 404.
	rec = do(t, h, http.MethodDelete, "/drivers/1", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("delete again: got %d, want 404, body: %s", rec.Code, rec.Body.String())
	}
}

// TestListDrivers проверяет список: пустой это [] (не null), потом с данными, порядок по ID.
func TestListDrivers(t *testing.T) {
	h := newHandler(NewDriverStore(), NewVehicleStore())

	// Пустой список должен быть [] , а не null.
	rec := do(t, h, http.MethodGet, "/drivers", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("list empty status: got %d, body: %s", rec.Code, rec.Body.String())
	}
	var emptyList []Driver
	if err := json.Unmarshal(rec.Body.Bytes(), &emptyList); err != nil {
		t.Fatalf("list empty: not valid JSON: %v, body: %s", err, rec.Body.String())
	}
	if emptyList == nil {
		t.Fatalf("list empty: got null, want []")
	}
	if len(emptyList) != 0 {
		t.Fatalf("list empty: got %d items, want 0", len(emptyList))
	}

	// Создаём несколько водителей.
	names := []string{"Аня", "Борис", "Вася"}
	for _, name := range names {
		body := `{"full_name":"` + name + `","licence_category":"B"}`
		rec = do(t, h, http.MethodPost, "/drivers", body)
		if rec.Code != http.StatusCreated {
			t.Fatalf("create %s: got %d, body: %s", name, rec.Code, rec.Body.String())
		}
	}

	// Список должен содержать 3 элемента в порядке ID (1, 2, 3).
	rec = do(t, h, http.MethodGet, "/drivers", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("list status: got %d, body: %s", rec.Code, rec.Body.String())
	}
	var list []Driver
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
		t.Fatalf("list bad JSON: %v", err)
	}
	if len(list) != 3 {
		t.Fatalf("list len: got %d, want 3", len(list))
	}
	for i, d := range list {
		wantID := i + 1
		if d.ID != wantID {
			t.Fatalf("list order: index %d has id %d, want %d", i, d.ID, wantID)
		}
		if d.FullName != names[i] {
			t.Fatalf("list[%d].FullName: got %q, want %q", i, d.FullName, names[i])
		}
	}
}

// TestCreateDriver_Concurrent: 100 горутин создают водителей, потом список ровно из 100 разных ID.
func TestCreateDriver_Concurrent(t *testing.T) {
	h := newHandler(NewDriverStore(), NewVehicleStore())

	const n = 100
	var wg sync.WaitGroup
	var mu sync.Mutex
	var failCount int

	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			body := `{"full_name":"Concurrent","licence_category":"B"}`
			req := httptest.NewRequest(http.MethodPost, "/drivers", strings.NewReader(body))
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != http.StatusCreated {
				mu.Lock()
				failCount++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if failCount > 0 {
		t.Fatalf("concurrent creates failed: %d of %d", failCount, n)
	}

	// Список должен содержать ровно 100 водителей с уникальными ID.
	rec := do(t, h, http.MethodGet, "/drivers", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("list status: got %d, body: %s", rec.Code, rec.Body.String())
	}
	var list []Driver
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
		t.Fatalf("list bad JSON: %v", err)
	}
	if len(list) != n {
		t.Fatalf("list len: got %d, want %d", len(list), n)
	}

	seen := make(map[int]bool, n)
	for _, d := range list {
		if seen[d.ID] {
			t.Fatalf("duplicate id: %d", d.ID)
		}
		seen[d.ID] = true
		if d.ID < 1 {
			t.Fatalf("invalid id: %d", d.ID)
		}
	}
	if len(seen) != n {
		t.Fatalf("unique ids: got %d, want %d", len(seen), n)
	}
}
