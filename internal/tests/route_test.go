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

// Table-driven: только статус при создании маршрута.
func TestCreateRoute_Status(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantStatus int
	}{
		{"valid", `{"origin":"Москва","destination":"СПб","distance_km":700}`, http.StatusCreated},
		{"broken json", `{"origin":`, http.StatusBadRequest},
		{"empty body", `{}`, http.StatusBadRequest},
		{"unknown field", `{"origin":"Москва","destination":"СПб","distance_km":700,"zzz":1}`, http.StatusBadRequest},
		{"empty origin", `{"origin":"","destination":"СПб","distance_km":700}`, http.StatusBadRequest},
		{"empty destination", `{"origin":"Москва","destination":"","distance_km":700}`, http.StatusBadRequest},
		{"zero distance", `{"origin":"Москва","destination":"СПб","distance_km":0}`, http.StatusBadRequest},
		{"negative distance", `{"origin":"Москва","destination":"СПб","distance_km":-10}`, http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newTestHandler(t)
			rec := do(t, h, http.MethodPost, "/routes", tt.body)
			if rec.Code != tt.wantStatus {
				t.Fatalf("status: got %d, want %d, body: %s", rec.Code, tt.wantStatus, rec.Body.String())
			}
		})
	}
}

// Создали → получили, сверили поля.
func TestCreateThenGetRoute(t *testing.T) {
	h := newTestHandler(t)

	rec := do(t, h, http.MethodPost, "/routes", `{"origin":"Москва","destination":"СПб","distance_km":700}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create status: got %d, body: %s", rec.Code, rec.Body.String())
	}
	var created domain.Route
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("bad JSON in response: %v", err)
	}
	if created.ID != 1 || created.Origin != "Москва" || created.Destination != "СПб" || created.DistanceKM != 700 {
		t.Fatalf("unexpected created route: %+v", created)
	}

	rec = do(t, h, http.MethodGet, "/routes/1", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("get status: got %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Fatalf("content-type: got %q", ct)
	}
	var got domain.Route
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("bad JSON in response: %v", err)
	}
	if got != created {
		t.Fatalf("get returned %+v, want %+v", got, created)
	}
}

// Ошибки получения по id.
func TestGetRoute_Errors(t *testing.T) {
	h := newTestHandler(t)
	tests := []struct {
		name       string
		path       string
		wantStatus int
	}{
		{"not found", "/routes/999", http.StatusNotFound},
		{"invalid id abc", "/routes/abc", http.StatusBadRequest},
		{"invalid id zero", "/routes/0", http.StatusBadRequest},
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

// Update: поля меняются, ID не меняется клиентом; проверка через GET; 404 и 400.
func TestUpdateRoute(t *testing.T) {
	h := newTestHandler(t)

	// Создаём.
	rec := do(t, h, http.MethodPost, "/routes", `{"origin":"Москва","destination":"СПб","distance_km":700}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create status: got %d, body: %s", rec.Code, rec.Body.String())
	}
	var created domain.Route
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("bad JSON in create response: %v", err)
	}

	// Успешное обновление + попытка подсунуть другой id.
	body := `{"id":999,"origin":"Казань","destination":"Самара","distance_km":350}`
	rec = do(t, h, http.MethodPut, "/routes/1", body)
	if rec.Code != http.StatusOK {
		t.Fatalf("update status: got %d, body: %s", rec.Code, rec.Body.String())
	}
	var updated domain.Route
	if err := json.Unmarshal(rec.Body.Bytes(), &updated); err != nil {
		t.Fatalf("bad JSON in update response: %v", err)
	}
	if updated.ID != created.ID {
		t.Fatalf("id changed: got %d, want %d", updated.ID, created.ID)
	}
	if updated.Origin != "Казань" || updated.Destination != "Самара" || updated.DistanceKM != 350 {
		t.Fatalf("fields not updated: %+v", updated)
	}

	// Проверка через GET.
	rec = do(t, h, http.MethodGet, "/routes/1", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("get after update: got %d", rec.Code)
	}
	var got domain.Route
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("bad JSON in get: %v", err)
	}
	if got != updated {
		t.Fatalf("get after update: %+v, want %+v", got, updated)
	}

	// 404 для несуществующего.
	rec = do(t, h, http.MethodPut, "/routes/999", `{"origin":"X","destination":"Y","distance_km":1}`)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("update not found: got %d, want 404, body: %s", rec.Code, rec.Body.String())
	}

	// 400 — плохое тело (пустое origin).
	rec = do(t, h, http.MethodPut, "/routes/1", `{"origin":"","destination":"Y","distance_km":1}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("update empty origin: got %d, want 400, body: %s", rec.Code, rec.Body.String())
	}

	// 400 — сломанный JSON.
	rec = do(t, h, http.MethodPut, "/routes/1", `{"origin":`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("update broken json: got %d, want 400, body: %s", rec.Code, rec.Body.String())
	}

	// 400 — неизвестное поле.
	rec = do(t, h, http.MethodPut, "/routes/1", `{"origin":"X","destination":"Y","distance_km":1,"zzz":1}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("update unknown field: got %d, want 400, body: %s", rec.Code, rec.Body.String())
	}

	// 400 — нулевое расстояние.
	rec = do(t, h, http.MethodPut, "/routes/1", `{"origin":"X","destination":"Y","distance_km":0}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("update zero distance: got %d, want 400, body: %s", rec.Code, rec.Body.String())
	}
}

// Delete: 204 без тела, потом 404, повторный delete 404.
func TestDeleteRoute(t *testing.T) {
	h := newTestHandler(t)

	rec := do(t, h, http.MethodPost, "/routes", `{"origin":"Москва","destination":"СПб","distance_km":700}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create status: got %d, body: %s", rec.Code, rec.Body.String())
	}

	rec = do(t, h, http.MethodDelete, "/routes/1", "")
	if rec.Code != http.StatusNoContent {
		t.Fatalf("delete status: got %d, want 204, body: %s", rec.Code, rec.Body.String())
	}
	if rec.Body.Len() != 0 {
		t.Fatalf("delete body should be empty, got %q", rec.Body.String())
	}

	rec = do(t, h, http.MethodGet, "/routes/1", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("get after delete: got %d, want 404, body: %s", rec.Code, rec.Body.String())
	}

	rec = do(t, h, http.MethodDelete, "/routes/1", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("delete again: got %d, want 404, body: %s", rec.Code, rec.Body.String())
	}
}

// List: пустой [] (не null), потом с данными, порядок по ID.
func TestListRoutes(t *testing.T) {
	h := newTestHandler(t)

	rec := do(t, h, http.MethodGet, "/routes", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("list empty status: got %d, body: %s", rec.Code, rec.Body.String())
	}
	var emptyList []domain.Route
	if err := json.Unmarshal(rec.Body.Bytes(), &emptyList); err != nil {
		t.Fatalf("list empty: not valid JSON: %v, body: %s", err, rec.Body.String())
	}
	if emptyList == nil {
		t.Fatalf("list empty: got null, want []")
	}
	if len(emptyList) != 0 {
		t.Fatalf("list empty: got %d items, want 0", len(emptyList))
	}

	origins := []string{"Москва", "Казань", "Новосибирск"}
	for _, o := range origins {
		body := `{"origin":"` + o + `","destination":"СПб","distance_km":500}`
		rec = do(t, h, http.MethodPost, "/routes", body)
		if rec.Code != http.StatusCreated {
			t.Fatalf("create %s: got %d, body: %s", o, rec.Code, rec.Body.String())
		}
	}

	rec = do(t, h, http.MethodGet, "/routes", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("list status: got %d, body: %s", rec.Code, rec.Body.String())
	}
	var list []domain.Route
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
		t.Fatalf("list bad JSON: %v", err)
	}
	if len(list) != 3 {
		t.Fatalf("list len: got %d, want 3", len(list))
	}
	for i, r := range list {
		wantID := i + 1
		if r.ID != wantID {
			t.Fatalf("list order: index %d has id %d, want %d", i, r.ID, wantID)
		}
		if r.Origin != origins[i] {
			t.Fatalf("list[%d].Origin: got %q, want %q", i, r.Origin, origins[i])
		}
	}
}

// TestCreateRoute_UniqueOriginDestination: пара origin+destination уникальна.
// Та же пара → 409. Обратное направление и пары, где совпадает только один город, допустимы.
func TestCreateRoute_UniqueOriginDestination(t *testing.T) {
	const base = `{"origin":"Москва","destination":"СПб","distance_km":700}`

	tests := []struct {
		name       string
		body       string
		wantStatus int
		wantCount  int // сколько маршрутов должно быть в списке после второго POST
	}{
		{"same pair", base, http.StatusConflict, 1},
		{"same pair, other distance", `{"origin":"Москва","destination":"СПб","distance_km":701}`, http.StatusConflict, 1},
		{"reverse direction", `{"origin":"СПб","destination":"Москва","distance_km":700}`, http.StatusCreated, 2},
		{"same origin, other destination", `{"origin":"Москва","destination":"Казань","distance_km":800}`, http.StatusCreated, 2},
		{"other origin, same destination", `{"origin":"Тверь","destination":"СПб","distance_km":500}`, http.StatusCreated, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newTestHandler(t)

			rec := do(t, h, http.MethodPost, "/routes", base)
			if rec.Code != http.StatusCreated {
				t.Fatalf("first create: got %d, body: %s", rec.Code, rec.Body.String())
			}

			rec = do(t, h, http.MethodPost, "/routes", tt.body)
			if rec.Code != tt.wantStatus {
				t.Fatalf("second create: got %d, want %d, body: %s", rec.Code, tt.wantStatus, rec.Body.String())
			}

			rec = do(t, h, http.MethodGet, "/routes", "")
			if rec.Code != http.StatusOK {
				t.Fatalf("list status: got %d, body: %s", rec.Code, rec.Body.String())
			}
			var list []domain.Route
			if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
				t.Fatalf("list JSON: %v", err)
			}
			if len(list) != tt.wantCount {
				t.Fatalf("routes in list: got %d, want %d", len(list), tt.wantCount)
			}
		})
	}
}

// TestUpdateRoute_UniqueOriginDestination: PUT не может занять чужую пару (409),
// но может сохранить свою (200, база не считает маршрут дублем самого себя).
func TestUpdateRoute_UniqueOriginDestination(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantStatus int
	}{
		{"take other pair", `{"origin":"Москва","destination":"СПб","distance_km":700}`, http.StatusConflict},
		{"keep own pair, change distance", `{"origin":"Казань","destination":"Самара","distance_km":360}`, http.StatusOK},
		{"new unique pair", `{"origin":"Тверь","destination":"Омск","distance_km":100}`, http.StatusOK},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newTestHandler(t)

			for _, body := range []string{
				`{"origin":"Москва","destination":"СПб","distance_km":700}`,
				`{"origin":"Казань","destination":"Самара","distance_km":350}`,
			} {
				rec := do(t, h, http.MethodPost, "/routes", body)
				if rec.Code != http.StatusCreated {
					t.Fatalf("setup create: got %d, body: %s", rec.Code, rec.Body.String())
				}
			}

			rec := do(t, h, http.MethodPut, "/routes/2", tt.body)
			if rec.Code != tt.wantStatus {
				t.Fatalf("update: got %d, want %d, body: %s", rec.Code, tt.wantStatus, rec.Body.String())
			}
		})
	}
}

// TestCreateRoute_Concurrent: 100 горутин, разные пары → 100 разных ID.
// go test -race -run TestCreateRoute_Concurrent
func TestCreateRoute_Concurrent(t *testing.T) {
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
				`{"origin":"City%d","destination":"Dest%d","distance_km":100}`,
				i, i,
			)
			req := httptest.NewRequest(http.MethodPost, "/routes", strings.NewReader(body))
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

	rec := do(t, h, http.MethodGet, "/routes", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("list status: got %d, body: %s", rec.Code, rec.Body.String())
	}
	var list []domain.Route
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
		t.Fatalf("list JSON: %v", err)
	}
	if len(list) != n {
		t.Fatalf("list len: got %d, want %d", len(list), n)
	}
	seen := make(map[int]bool, n)
	for _, r := range list {
		if seen[r.ID] {
			t.Fatalf("duplicate id: %d", r.ID)
		}
		seen[r.ID] = true
		if r.ID < 1 {
			t.Fatalf("invalid id: %d", r.ID)
		}
	}
	if len(seen) != n {
		t.Fatalf("unique ids: got %d, want %d", len(seen), n)
	}
}
