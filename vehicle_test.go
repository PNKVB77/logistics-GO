package main

import (
	"encoding/json"
	"net/http"
	"strconv"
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
		{"unknown field", `{"zzz": 1, "plate_number":"A123BC", "capacity_tons" 10, "min_licence": "B"}`, http.StatusBadRequest},
		{"empty_body", `{""}`, http.StatusBadRequest},
		{"empty model_name", `{"model_name": "", "plate_number":"A123BC", "capacity_tons" 10, "min_licence": "B"}`, http.StatusBadRequest},
		{"empty plate_number", `{"model_name": "Kamaz", plate_number":"", "capacity_tons" 10, "min_licence": "B"}`, http.StatusBadRequest},
		{"empty min_licence", `{"model_name": "Kamaz", plate_number":"A123BC", "capacity_tons" 0, "min_licence": ""}`, http.StatusBadRequest},
		{"invalid capacity_tons", `{"model_name": "Kamaz", plate_number":"A123BC", "capacity_tons" 0, "min_licence": "B"}`, http.StatusBadRequest},
		{"invalid capacity_tons negative", `{"model_name": "Kamaz", plate_number":"A123BC", "capacity_tons" -10, "min_licence": "B"}`, http.StatusBadRequest},
		{"invalid min_licence", `{"model_name": "Kamaz", plate_number":"A123BC", "capacity_tons" 0, "min_licence": "E"}`, http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newHandler(NewDriverStore(), NewVehicleStore(), NewRouteStore())
			rec := do(t, h, http.MethodPost, "/vehicles", tt.body)
			if rec.Code != tt.wantStatus {
				t.Fatalf("status: got %d, want %d, body: %s", rec.Code, tt.wantStatus, rec.Body.String())
			}
		})
	}
}

func TestCreateThenGetVehicle(t *testing.T) {
	h := newHandler(NewDriverStore(), NewVehicleStore(), NewRouteStore())
	rec := do(t, h, http.MethodPost, "/vehicles", `{"model_name":"Kamaz","plate_number":"A123BC","capacity_tons":10.5,"min_licence":"C", "status": "on_trip"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status: got %d, body: %s", rec.Code, rec.Body.String())
	}
	var created Vehicle
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("bad JSON response: %s", err)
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

	var got Vehicle
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("bad JSON response: %s", err)
	}
	if got != created {
		t.Fatalf("get returned %+v, want %+v", got, created)
	}
}

// TestGetVehicle_Errors проверяет ошибки получения транспорта по id
func TestGetVehicle_Errors(t *testing.T) {
	h := newHandler(NewDriverStore(), NewVehicleStore(), NewRouteStore())
	tests := []struct {
		name       string
		path       string
		wantStatus int
	}{
		{"not found", "/vehicles/999", http.StatusNotFound},
		{"invalid id characters", "/vehicles/abc", http.StatusBadRequest},
		{"invalid id zero", "/vehicles/0", http.StatusBadRequest},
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

// TestUpdateVehicle проверяет обновление: статус и ID не меняются клиентом,
// 404 для несуществующего, 400 для плохого тела.
func TestUpdateVehicle(t *testing.T) {
	h := newHandler(NewDriverStore(), NewVehicleStore(), NewRouteStore())

	rec := do(t, h, http.MethodPost, "/vehicles", `{"model_name":"Kamaz","plate_number":"A123BC","capacity_tons":10.5,"min_licence":"C", "status": "on_trip"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status: got %d, body: %s", rec.Code, rec.Body.String())
	}
	var created Vehicle
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("bad JSON response: %s", err)
	}
	// Успешное обновление: меняем модель транспорта, номер, тоннаж, пытаемся подсунуть другой статус и id
	body := `{"id":1, "model_name":"Gazelle","plate_number":"A345BC","capacity_tons":12.5,"min_licence":"CE", "status": "available"}`
	rec = do(t, h, http.MethodPut, "/vehicles/1", body)
	if rec.Code != http.StatusOK {
		t.Fatalf("status: got %d, body: %s", rec.Code, rec.Body.String())
	}
	var updated Vehicle
	if err := json.Unmarshal(rec.Body.Bytes(), &updated); err != nil {
		t.Fatalf("bad JSON response: %s", err)
	}

	if updated.ID != created.ID {
		t.Fatalf("id changed: got %d, want %d", updated.ID, created.ID)
	}
	if updated.Status != created.Status {
		t.Fatalf("status changed: got %q, want %q", updated.Status, created.Status)
	}
	if updated.ModelName != "Gazelle" || updated.PlateNumber != "A345BC" || updated.CapacityTons != 12.5 || updated.MinLicence != "CE" {
		t.Fatalf("fields not updated: %+v", updated)
	}

	rec = do(t, h, http.MethodPut, "/vehicles/1", `{"model_name":"Kamaz","min_licence":"A"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("update bad body: got %d, want 400, body: %s", rec.Code, rec.Body.String())
	}
	rec = do(t, h, http.MethodPut, "/vehicles/1", `{model_name:`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("update broken json: got %d, want 400, body: %s", rec.Code, rec.Body.String())
	}
	rec = do(t, h, http.MethodPut, "/vehicles/999", `{"model_name":"Kamaz","min_licence":"B"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("update not found id: got %d, want 400, body: %s", rec.Code, rec.Body.String())
	}
}

// TestDeleteVehicle 204 без тела, повторное получение 404, повторное удаление 404.
func TestDeleteVehicle(t *testing.T) {
	h := newHandler(NewDriverStore(), NewVehicleStore(), NewRouteStore())
	rec := do(t, h, http.MethodPost, "/vehicles", `{"model_name":"Kamaz","plate_number":"A123BC","capacity_tons":10.5,"min_licence":"C", "status": "on_trip"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status: got %d, body: %s", rec.Code, rec.Body.String())
	}
	// Удаляем: ожидаем 204 и пустое тело.
	rec = do(t, h, http.MethodDelete, "/vehicles/1", "")
	if rec.Code != http.StatusNoContent {
		t.Fatalf("delete status: got %d, want 204, body: %s", rec.Code, rec.Body.String())
	}
	if rec.Body.Len() != 0 {
		t.Fatalf("delete body should be empty, got %q", rec.Body.String())
	}

	// Повторное получение → 404.
	rec = do(t, h, http.MethodGet, "/vehicles/1", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("get after delete: got %d, want 404, body: %s", rec.Code, rec.Body.String())
	}

	// Повторное удаление → 404.
	rec = do(t, h, http.MethodDelete, "/vehicles/1", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("delete again: got %d, want 404, body: %s", rec.Code, rec.Body.String())
	}
}

// TestListVehicles проверяет список: пустой это [] (не null), потом с данными, порядок по ID.
func TestListVehicles(t *testing.T) {
	h := newHandler(NewDriverStore(), NewVehicleStore(), NewRouteStore())
	rec := do(t, h, http.MethodGet, "/vehicles", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("list empty status: got %d, body: %s", rec.Code, rec.Body.String())
	}
	var emptyList []Vehicle
	if err := json.Unmarshal(rec.Body.Bytes(), &emptyList); err != nil {
		t.Fatalf("list empty: not valid JSON: %v, body: %s", err, rec.Body.String())
	}
	if emptyList == nil {
		t.Fatalf("list empty: got null, want []")
	}
	if len(emptyList) != 0 {
		t.Fatalf("list empty: got %d items, want 0", len(emptyList))
	}
	// Создаем несколько транспортов
	models := []string{"Kamaz", "Gazelle", "Man"}
	for i, model := range models {
		body := `{"model_name":"` + model + `","plate_number":"A` + strconv.Itoa(i+1) + `23BC","capacity_tons":10,"min_licence":"B"}`
		rec = do(t, h, http.MethodPost, "/vehicles", body)
		if rec.Code != http.StatusCreated {
			t.Fatalf("create %s: got %d, body: %s", model, rec.Code, rec.Body.String())
		}
	}
	rec = do(t, h, http.MethodGet, "/vehicles", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("list status: got %d, body: %s", rec.Code, rec.Body.String())
	}
	var list []Vehicle
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
		t.Fatalf("list empty: not valid JSON: %v, body: %s", err, rec.Body.String())
	}
	if len(list) != 3 {
		t.Fatalf("list length: got %d, want 3", len(list))
	}
	for i, v := range list {
		wantedID := i + 1
		if v.ID != wantedID {
			t.Fatalf("list order %d: got %d, want %d", i, v.ID, wantedID)
		}
		if v.ModelName != models[i] {
			t.Fatalf("list[%d].ModelName: got %q, want %s", i, v.ModelName, models[i])
		}
	}
}
