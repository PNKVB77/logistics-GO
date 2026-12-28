package tests

import (
	"encoding/json"
	"kultura-logistics/internal/domain"
	"net/http"
	"testing"
)

// helper: создаёт маршрут и возвращает его id (нужен для валидных заказов)
func createTestRoute(t *testing.T, h http.Handler) int {
	t.Helper()
	rec := do(t, h, http.MethodPost, "/routes",
		`{"origin":"Москва","destination":"СПб","distance_km":700}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create route: got %d, body: %s", rec.Code, rec.Body.String())
	}
	var rt domain.Route
	if err := json.Unmarshal(rec.Body.Bytes(), &rt); err != nil {
		t.Fatalf("route JSON: %v", err)
	}
	return rt.ID
}

func TestCreateOrder_Status(t *testing.T) {
	h := newTestHandler(t)
	routeID := createTestRoute(t, h)

	validBody := `{"cargo_name":"Песок","weight_tons":12.5,"order_date":"2026-12-10","route_id":` +
		itoa(routeID) + `}`

	tests := []struct {
		name       string
		body       string
		wantStatus int
	}{
		{"valid", validBody, http.StatusCreated},
		{"broken json", `{"cargo_name":`, http.StatusBadRequest},
		{"empty body", `{}`, http.StatusBadRequest},
		{"unknown field", `{"cargo_name":"Песок","weight_tons":12.5,"order_date":"2026-12-10","route_id":1,"zzz":1}`, http.StatusBadRequest},
		{"empty cargo_name", `{"cargo_name":"","weight_tons":12.5,"order_date":"2026-12-10","route_id":1}`, http.StatusBadRequest},
		{"negative weight", `{"cargo_name":"Песок","weight_tons":-1,"order_date":"2026-12-10","route_id":1}`, http.StatusBadRequest},
		{"zero weight", `{"cargo_name":"Песок","weight_tons":0,"order_date":"2026-12-10","route_id":1}`, http.StatusBadRequest},
		// дата не в YYYY-MM-DD
		{"bad date format", `{"cargo_name":"Песок","weight_tons":12.5,"order_date":"10.12.2026","route_id":1}`, http.StatusBadRequest},
		{"bad date text", `{"cargo_name":"Песок","weight_tons":12.5,"order_date":"завтра","route_id":1}`, http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// для невалидных route_id=1 может не существовать — это ок, decode должен отсечь раньше
			rec := do(t, h, http.MethodPost, "/orders", tt.body)
			if rec.Code != tt.wantStatus {
				t.Fatalf("status: got %d, want %d, body: %s", rec.Code, tt.wantStatus, rec.Body.String())
			}
		})
	}
}

func TestCreateThenGetOrder(t *testing.T) {
	h := newTestHandler(t)
	routeID := createTestRoute(t, h)

	body := `{"cargo_name":"Песок","weight_tons":12.5,"order_date":"2026-12-10","route_id":` +
		itoa(routeID) + `,"status":"done"}`
	rec := do(t, h, http.MethodPost, "/orders", body)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create status: got %d, body: %s", rec.Code, rec.Body.String())
	}
	var created domain.Order
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("bad JSON: %v", err)
	}
	if created.ID != 1 || created.CargoName != "Песок" || created.WeightTons != 12.5 {
		t.Fatalf("unexpected created order: %+v", created)
	}
	// статус при create обычно выставляет сервер (например "new" / "created")
	// if created.Status != "new" { ... }

	rec = do(t, h, http.MethodGet, "/orders/1", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("get status: got %d", rec.Code)
	}
	var got domain.Order
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("bad JSON: %v", err)
	}
	if got != created {
		t.Fatalf("get returned %+v, want %+v", got, created)
	}
}

func TestCreateOrder_InvalidRoute(t *testing.T) {
	h := newTestHandler(t)

	// route_id=999 не существует → FK → ErrInvalidRouteId
	body := `{"cargo_name":"Песок","weight_tons":12.5,"order_date":"2026-12-10","route_id":999}`
	rec := do(t, h, http.MethodPost, "/orders", body)
	if rec.Code == http.StatusCreated {
		t.Fatalf("invalid route_id should fail, got 201, body: %s", rec.Body.String())
	}
	// когда хендлер мапит ErrInvalidRouteId → 400/404/409:
	// if rec.Code != http.StatusBadRequest { ... }
}

// itoa — маленький helper, чтобы не тянуть strconv только ради одного места
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
