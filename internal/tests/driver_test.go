package tests

import (
	"encoding/json"
	"fmt"
	"kultura-logistics/internal/domain"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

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
			h := newTestHandler(t)
			rec := do(t, h, http.MethodPost, "/drivers", tt.body)
			if rec.Code != tt.wantStatus {
				t.Fatalf("status: got %d, want %d, body: %s", rec.Code, tt.wantStatus, rec.Body.String())
			}
		})
	}
}

// Образец теста с проверкой тела: создали, получили, сравнили поля.
func TestCreateThenGetDriver(t *testing.T) {
	h := newTestHandler(t)

	rec := do(t, h, http.MethodPost, "/drivers", `{"full_name":"Иван","phone":"123","licence_category":"CE","status":"resting"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create status: got %d, body: %s", rec.Code, rec.Body.String())
	}
	var created domain.Driver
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
	var got domain.Driver
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("bad JSON in response: %v", err)
	}
	if got != created {
		t.Fatalf("get returned %+v, want %+v", got, created)
	}
}

// TestGetDriver_Errors проверяет ошибки получения водителя по id.
func TestGetDriver_Errors(t *testing.T) {
	h := newTestHandler(t)
	tests := []struct {
		name       string
		path       string
		wantStatus int
	}{
		{"not found", "/drivers/999", http.StatusNotFound},
		{"invalid id abc", "/drivers/abc", http.StatusBadRequest},
		{"invalid id zero", "/drivers/0", http.StatusBadRequest},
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
	h := newTestHandler(t)

	// Сначала создаём водителя.
	rec := do(t, h, http.MethodPost, "/drivers", `{"full_name":"Иван","phone":"123","licence_category":"B"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create status: got %d, body: %s", rec.Code, rec.Body.String())
	}
	var created domain.Driver
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("bad JSON in create response: %v", err)
	}

	// Успешное обновление: меняем имя и телефон, пытаемся подсунуть другой status и id.
	body := `{"id":999,"full_name":"Пётр","phone":"456","licence_category":"CE","status":"resting"}`
	rec = do(t, h, http.MethodPut, "/drivers/1", body)
	if rec.Code != http.StatusOK {
		t.Fatalf("update status: got %d, body: %s", rec.Code, rec.Body.String())
	}
	var updated domain.Driver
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
	h := newTestHandler(t)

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
	h := newTestHandler(t)

	// Пустой список должен быть [] , а не null.
	rec := do(t, h, http.MethodGet, "/drivers", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("list empty status: got %d, body: %s", rec.Code, rec.Body.String())
	}
	var emptyList []domain.Driver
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
	for i, name := range names {
		// phone UNIQUE: у каждого водителя свой номер
		body := fmt.Sprintf(`{"full_name":"%s","phone":"7900000000%d","licence_category":"B"}`, name, i)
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
	var list []domain.Driver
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

// TestCreateDriver_UniqueInfo: full_name и phone уникальны. Дубль любого из них → 409,
// в базе остаётся одна запись. Другое имя и другой телефон → 201.
func TestCreateDriver_UniqueInfo(t *testing.T) {
	const base = `{"full_name":"Иван Уникальный","phone":"79001112233","licence_category":"B"}`

	tests := []struct {
		name       string
		body       string
		wantStatus int
		wantCount  int // сколько водителей должно быть в списке после второго POST
	}{
		{"same full_name and phone", base, http.StatusConflict, 1},
		{"same full_name, other phone", `{"full_name":"Иван Уникальный","phone":"79009998877","licence_category":"B"}`, http.StatusConflict, 1},
		{"other full_name, same phone", `{"full_name":"Пётр Другой","phone":"79001112233","licence_category":"B"}`, http.StatusConflict, 1},
		{"other full_name and phone", `{"full_name":"Пётр Другой","phone":"79009998877","licence_category":"B"}`, http.StatusCreated, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newTestHandler(t)

			rec := do(t, h, http.MethodPost, "/drivers", base)
			if rec.Code != http.StatusCreated {
				t.Fatalf("first create: got %d, body: %s", rec.Code, rec.Body.String())
			}

			rec = do(t, h, http.MethodPost, "/drivers", tt.body)
			if rec.Code != tt.wantStatus {
				t.Fatalf("second create: got %d, want %d, body: %s", rec.Code, tt.wantStatus, rec.Body.String())
			}

			rec = do(t, h, http.MethodGet, "/drivers", "")
			if rec.Code != http.StatusOK {
				t.Fatalf("list status: got %d, body: %s", rec.Code, rec.Body.String())
			}
			var list []domain.Driver
			if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
				t.Fatalf("list JSON: %v", err)
			}
			if len(list) != tt.wantCount {
				t.Fatalf("drivers in list: got %d, want %d", len(list), tt.wantCount)
			}
		})
	}
}

// TestUpdateDriver_UniqueInfo: PUT не может занять чужие full_name или phone (409),
// но может оставить свои без изменений (200).
func TestUpdateDriver_UniqueInfo(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		body       string
		wantStatus int
	}{
		{"take other full_name", "/drivers/2", `{"full_name":"Первый","phone":"79000000002","licence_category":"B"}`, http.StatusConflict},
		{"take other phone", "/drivers/2", `{"full_name":"Второй","phone":"79000000001","licence_category":"B"}`, http.StatusConflict},
		{"keep own full_name and phone", "/drivers/2", `{"full_name":"Второй","phone":"79000000002","licence_category":"CE"}`, http.StatusOK},
		{"new unique full_name and phone", "/drivers/2", `{"full_name":"Третий","phone":"79000000003","licence_category":"B"}`, http.StatusOK},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newTestHandler(t)

			for _, body := range []string{
				`{"full_name":"Первый","phone":"79000000001","licence_category":"B"}`,
				`{"full_name":"Второй","phone":"79000000002","licence_category":"B"}`,
			} {
				rec := do(t, h, http.MethodPost, "/drivers", body)
				if rec.Code != http.StatusCreated {
					t.Fatalf("setup create: got %d, body: %s", rec.Code, rec.Body.String())
				}
			}

			rec := do(t, h, http.MethodPut, tt.path, tt.body)
			if rec.Code != tt.wantStatus {
				t.Fatalf("update: got %d, want %d, body: %s", rec.Code, tt.wantStatus, rec.Body.String())
			}
		})
	}
}

// TestCreateDriver_Concurrent: 100 горутин, разные ФИО/телефоны → 100 разных ID.
// go test -race -run TestCreateDriver_Concurrent
func TestCreateDriver_Concurrent(t *testing.T) {
	h := newTestHandler(t)
	const n = 100
	var wg sync.WaitGroup
	var mu sync.Mutex
	var failCount int

	for i := 0; i < n; i++ {
		wg.Add(1)
		i := i
		go func() {
			defer wg.Done()
			body := fmt.Sprintf(
				`{"full_name":"Driver%d","phone":"%d","licence_category":"B"}`,
				i, 79000000000+i,
			)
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

	rec := do(t, h, http.MethodGet, "/drivers", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("list status: got %d, body: %s", rec.Code, rec.Body.String())
	}
	var list []domain.Driver
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
		t.Fatalf("list JSON: %v", err)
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
