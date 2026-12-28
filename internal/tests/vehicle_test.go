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

func TestCreateVehicle_Status(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantStatus int
	}{
		{"valid", `{"model_name":"Kamaz","plate_number":"A123BC","capacity_tons":10,"min_licence":"C"}`, http.StatusCreated},
		{"broken json", `{"model_name":`, http.StatusBadRequest},
		{"unknown field", `{"zzz":1,"model_name":"Kamaz","plate_number":"A123BC","capacity_tons":10,"min_licence":"B"}`, http.StatusBadRequest},
		{"empty body", `{}`, http.StatusBadRequest},
		{"empty model_name", `{"model_name":"","plate_number":"A123BC","capacity_tons":10,"min_licence":"B"}`, http.StatusBadRequest},
		{"empty plate_number", `{"model_name":"Kamaz","plate_number":"","capacity_tons":10,"min_licence":"B"}`, http.StatusBadRequest},
		{"empty min_licence", `{"model_name":"Kamaz","plate_number":"A123BC","capacity_tons":10,"min_licence":""}`, http.StatusCreated},
		{"invalid capacity zero", `{"model_name":"Kamaz","plate_number":"A123BC","capacity_tons":0,"min_licence":"B"}`, http.StatusBadRequest},
		{"invalid capacity negative", `{"model_name":"Kamaz","plate_number":"A123BC","capacity_tons":-10,"min_licence":"B"}`, http.StatusBadRequest},
		{"invalid min_licence", `{"model_name":"Kamaz","plate_number":"A123BC","capacity_tons":10,"min_licence":"E"}`, http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newTestHandler(t)
			rec := do(t, h, http.MethodPost, "/vehicles", tt.body)
			if rec.Code != tt.wantStatus {
				t.Fatalf("status: got %d, want %d, body: %s", rec.Code, tt.wantStatus, rec.Body.String())
			}
		})
	}
}
func TestCreateVehicle_DefaultLicence(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantStatus int
	}{
		{"empty_min_licence", `{"model_name":"Kamaz","plate_number":"A123BC","capacity_tons":10,"min_licence":""}`, http.StatusCreated},
		{"missing_min_licence", `{"model_name":"Kamaz","plate_number":"A123BC","capacity_tons":10}`, http.StatusCreated},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newTestHandler(t)
			rec := do(t, h, http.MethodPost, "/vehicles", tt.body)
			if rec.Code != tt.wantStatus {
				t.Fatalf("status: got %d, want %d, body: %s", rec.Code, tt.wantStatus, rec.Body.String())
			}
			var createdVehicle domain.Vehicle
			if err := json.Unmarshal(rec.Body.Bytes(), &createdVehicle); err != nil {
				t.Fatalf("failed to unmarshal vehicle: %v", err)
			}
			if createdVehicle.MinLicence != "B" {
				t.Errorf("min_licence: got %s, want %s", createdVehicle.MinLicence, "B")
			}
		})
	}
}
func TestCreateThenGetVehicle(t *testing.T) {
	h := newTestHandler(t)

	rec := do(t, h, http.MethodPost, "/vehicles",
		`{"model_name":"Kamaz","plate_number":"A123BC","capacity_tons":10.5,"min_licence":"C","status":"on_trip"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create status: got %d, body: %s", rec.Code, rec.Body.String())
	}
	var created domain.Vehicle
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("bad JSON: %v", err)
	}
	if created.ID != 1 || created.ModelName != "Kamaz" || created.Status != "available" {
		t.Fatalf("unexpected created vehicle: %+v", created)
	}

	rec = do(t, h, http.MethodGet, "/vehicles/1", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("get status: got %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Fatalf("content-type: got %q", ct)
	}
	var got domain.Vehicle
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("bad JSON: %v", err)
	}
	if got != created {
		t.Fatalf("get returned %+v, want %+v", got, created)
	}
}

func TestGetVehicle_Errors(t *testing.T) {
	h := newTestHandler(t)

	tests := []struct {
		name       string
		path       string
		wantStatus int
	}{
		{"not found", "/vehicles/999", http.StatusNotFound},
		{"invalid id abc", "/vehicles/abc", http.StatusBadRequest},
		{"id zero", "/vehicles/0", http.StatusBadRequest},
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

func TestUpdateVehicle(t *testing.T) {
	h := newTestHandler(t)

	rec := do(t, h, http.MethodPost, "/vehicles",
		`{"model_name":"Kamaz","plate_number":"A123BC","capacity_tons":10.5,"min_licence":"C","status":"on_trip"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create status: got %d, body: %s", rec.Code, rec.Body.String())
	}
	var created domain.Vehicle
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("bad JSON: %v", err)
	}

	// Меняем поля, пытаемся подсунуть другой status и id
	body := `{"id":999,"model_name":"Gazelle","plate_number":"A345BC","capacity_tons":12.5,"min_licence":"CE","status":"busy"}`
	rec = do(t, h, http.MethodPut, "/vehicles/1", body)
	if rec.Code != http.StatusOK {
		t.Fatalf("update status: got %d, body: %s", rec.Code, rec.Body.String())
	}
	var updated domain.Vehicle
	if err := json.Unmarshal(rec.Body.Bytes(), &updated); err != nil {
		t.Fatalf("bad JSON: %v", err)
	}
	if updated.ID != created.ID {
		t.Fatalf("id changed: got %d, want %d", updated.ID, created.ID)
	}
	if updated.Status != created.Status {
		t.Fatalf("status changed: got %q, want %q", updated.Status, created.Status)
	}
	if updated.ModelName != "Gazelle" || updated.PlateNumber != "A345BC" ||
		updated.CapacityTons != 12.5 || updated.MinLicence != "CE" {
		t.Fatalf("fields not updated: %+v", updated)
	}

	// 400 — плохая категория
	rec = do(t, h, http.MethodPut, "/vehicles/1",
		`{"model_name":"Kamaz","plate_number":"A123BC","capacity_tons":10,"min_licence":"A"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("update bad body: got %d, want 400, body: %s", rec.Code, rec.Body.String())
	}

	// 400 — сломанный JSON
	rec = do(t, h, http.MethodPut, "/vehicles/1", `{"model_name":`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("update broken json: got %d, want 400, body: %s", rec.Code, rec.Body.String())
	}

	// 404 — несуществующий id (тело валидное)
	rec = do(t, h, http.MethodPut, "/vehicles/999",
		`{"model_name":"Kamaz","plate_number":"A123BC","capacity_tons":10,"min_licence":"B"}`)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("update not found: got %d, want 404, body: %s", rec.Code, rec.Body.String())
	}
}

func TestDeleteVehicle(t *testing.T) {
	h := newTestHandler(t)

	rec := do(t, h, http.MethodPost, "/vehicles",
		`{"model_name":"Kamaz","plate_number":"A123BC","capacity_tons":10.5,"min_licence":"C"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create status: got %d, body: %s", rec.Code, rec.Body.String())
	}

	rec = do(t, h, http.MethodDelete, "/vehicles/1", "")
	if rec.Code != http.StatusNoContent {
		t.Fatalf("delete status: got %d, want 204, body: %s", rec.Code, rec.Body.String())
	}
	if rec.Body.Len() != 0 {
		t.Fatalf("delete body should be empty, got %q", rec.Body.String())
	}

	rec = do(t, h, http.MethodGet, "/vehicles/1", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("get after delete: got %d, want 404", rec.Code)
	}

	rec = do(t, h, http.MethodDelete, "/vehicles/1", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("delete again: got %d, want 404", rec.Code)
	}
}

func TestListVehicles(t *testing.T) {
	h := newTestHandler(t)

	// Пустой список → [] (не null)
	rec := do(t, h, http.MethodGet, "/vehicles", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("list empty status: got %d, body: %s", rec.Code, rec.Body.String())
	}
	var emptyList []domain.Vehicle
	if err := json.Unmarshal(rec.Body.Bytes(), &emptyList); err != nil {
		t.Fatalf("list empty JSON: %v", err)
	}
	if emptyList == nil {
		t.Fatalf("list empty: got null, want []")
	}
	if len(emptyList) != 0 {
		t.Fatalf("list empty: got %d items", len(emptyList))
	}

	models := []string{"Kamaz", "Gazelle", "Man"}
	for _, model := range models {
		body := `{"model_name":"` + model + `","plate_number":"P` + model + `","capacity_tons":10,"min_licence":"B"}`
		rec = do(t, h, http.MethodPost, "/vehicles", body)
		if rec.Code != http.StatusCreated {
			t.Fatalf("create %s: got %d, body: %s", model, rec.Code, rec.Body.String())
		}
	}

	rec = do(t, h, http.MethodGet, "/vehicles", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("list status: got %d", rec.Code)
	}
	var list []domain.Vehicle
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
		t.Fatalf("list JSON: %v", err)
	}
	if len(list) != 3 {
		t.Fatalf("list len: got %d, want 3", len(list))
	}
	for i, v := range list {
		if v.ID != i+1 {
			t.Fatalf("list order: index %d has id %d, want %d", i, v.ID, i+1)
		}
		if v.ModelName != models[i] {
			t.Fatalf("list[%d].ModelName: got %q, want %q", i, v.ModelName, models[i])
		}
	}
}

// TestCreateVehicle_UniquePlate проверяет уникальность номера.
func TestCreateVehicle_UniquePlate(t *testing.T) {
	h := newTestHandler(t)

	body := `{"model_name":"Kamaz","plate_number":"UNIQUE1","capacity_tons":10,"min_licence":"C"}`
	rec := do(t, h, http.MethodPost, "/vehicles", body)
	if rec.Code != http.StatusCreated {
		t.Fatalf("first create: got %d, body: %s", rec.Code, rec.Body.String())
	}

	// Тот же номер — ожидаем ошибку (409 Conflict, если хендлер мапит ErrPlateExists,
	// иначе 500.
	rec = do(t, h, http.MethodPost, "/vehicles", body)
	if rec.Code == http.StatusCreated {
		t.Fatalf("duplicate plate should fail, got 201, body: %s", rec.Body.String())
	}
	// В списке должна остаться ровно одна машина с этим номером.
	rec = do(t, h, http.MethodGet, "/vehicles", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("list status: got %d", rec.Code)
	}
	var list []domain.Vehicle
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
		t.Fatalf("list JSON: %v", err)
	}
	count := 0
	for _, v := range list {
		if v.PlateNumber == "UNIQUE1" {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("plate UNIQUE1 count: got %d, want 1", count)
	}
}

// TestCreateVehicle_Concurrent: 50 горутин создают машины с разными номерами.
func TestCreateVehicle_Concurrent(t *testing.T) {
	h := newTestHandler(t)

	const n = 50
	var wg sync.WaitGroup
	var mu sync.Mutex
	var failCount int

	for i := 0; i < n; i++ {
		wg.Add(1)
		i := i
		go func() {
			defer wg.Done()
			// Уникальный plate_number, чтобы не поймать ErrPlateExists
			body := fmt.Sprintf(
				`{"model_name":"Concurrent","plate_number":"P%03d","capacity_tons":5,"min_licence":"B"}`,
				i,
			)
			req := httptest.NewRequest(http.MethodPost, "/vehicles", strings.NewReader(body))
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

	rec := do(t, h, http.MethodGet, "/vehicles", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("list status: got %d, body: %s", rec.Code, rec.Body.String())
	}
	var list []domain.Vehicle
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
		t.Fatalf("list JSON: %v", err)
	}
	if len(list) != n {
		t.Fatalf("list len: got %d, want %d", len(list), n)
	}

	seen := make(map[int]bool, n)
	for _, v := range list {
		if seen[v.ID] {
			t.Fatalf("duplicate id: %d", v.ID)
		}
		seen[v.ID] = true
		if v.ID < 1 {
			t.Fatalf("invalid id: %d", v.ID)
		}
	}
	if len(seen) != n {
		t.Fatalf("unique ids: got %d, want %d", len(seen), n)
	}
}
