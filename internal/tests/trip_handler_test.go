package tests

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"kultura-logistics/internal/domain"
	"kultura-logistics/internal/handler"
)

const validAssignBody = `{"order_id":1,"driver_id":2,"vehicle_id":3,"trip_date":"2026-12-25"}`

// fakeTripService — заглушка сервиса: возвращает заранее заданный результат
// и запоминает, с чем её вызвали.
type fakeTripService struct {
	trip  domain.Trip
	trips []domain.Trip
	err   error

	gotAssign domain.AssignInput
	gotID     int
	gotStatus string
}

func (f *fakeTripService) Assign(_ context.Context, in domain.AssignInput) (domain.Trip, error) {
	f.gotAssign = in
	return f.trip, f.err
}
func (f *fakeTripService) Start(_ context.Context, id int) (domain.Trip, error) {
	f.gotID = id
	return f.trip, f.err
}
func (f *fakeTripService) Complete(_ context.Context, id int) (domain.Trip, error) {
	f.gotID = id
	return f.trip, f.err
}
func (f *fakeTripService) Cancel(_ context.Context, id int) (domain.Trip, error) {
	f.gotID = id
	return f.trip, f.err
}
func (f *fakeTripService) Get(_ context.Context, id int) (domain.Trip, error) {
	f.gotID = id
	return f.trip, f.err
}
func (f *fakeTripService) List(_ context.Context, status string) ([]domain.Trip, error) {
	f.gotStatus = status
	return f.trips, f.err
}

func TestTripAPI_Assign(t *testing.T) {
	tests := []struct {
		name     string
		body     string
		err      error
		wantCode int
		wantBody string
	}{
		{"created", validAssignBody, nil, http.StatusCreated, `"trip_date":"2026-12-25"`},
		{"empty body", ``, nil, http.StatusBadRequest, "invalid json body"},
		{"broken json", `{`, nil, http.StatusBadRequest, "invalid json body"},
		{"unknown field", `{"order_id":1,"driver_id":2,"vehicle_id":3,"trip_date":"2026-12-25","zzz":1}`,
			nil, http.StatusBadRequest, "invalid json body"},
		{"order_id zero", `{"order_id":0,"driver_id":2,"vehicle_id":3,"trip_date":"2026-12-25"}`,
			nil, http.StatusBadRequest, "order_id is required"},
		{"driver_id negative", `{"order_id":1,"driver_id":-5,"vehicle_id":3,"trip_date":"2026-12-25"}`,
			nil, http.StatusBadRequest, "driver_id must be greater than 0"},
		{"vehicle_id missing", `{"order_id":1,"driver_id":2,"trip_date":"2026-12-25"}`,
			nil, http.StatusBadRequest, "vehicle_id is required"},
		{"bad date", `{"order_id":1,"driver_id":2,"vehicle_id":3,"trip_date":"25.12.2026"}`,
			nil, http.StatusBadRequest, "trip_date must be YYYY-MM-DD"},
		{"missing date", `{"order_id":1,"driver_id":2,"vehicle_id":3}`,
			nil, http.StatusBadRequest, "trip_date is required"},
		{"not found", validAssignBody, domain.ErrNotFound, http.StatusNotFound, "not found"},
		{"order not new", validAssignBody, domain.ErrOrderNotNew, http.StatusConflict, "order is not new"},
		{"driver busy", validAssignBody, domain.ErrDriverBusy, http.StatusConflict, "driver is busy"},
		{"vehicle busy", validAssignBody, domain.ErrVehicleBusy, http.StatusConflict, "vehicle is busy"},
		{"licence too low", validAssignBody, domain.ErrLicenceTooLow, http.StatusConflict, "licence is too low"},
		{"over capacity", validAssignBody, domain.ErrOverCapacity, http.StatusConflict, "capacity is over"},
		{"wrapped domain error", validAssignBody, errors.Join(errors.New("ctx"), domain.ErrDriverBusy),
			http.StatusConflict, "driver is busy"},
		{"unknown error hidden", validAssignBody, errors.New("boom: secret details"),
			http.StatusInternalServerError, "internal error"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := &fakeTripService{trip: sampleTrip(), err: tt.err}
			rec := doTrip(handler.NewTripEngine(fake), http.MethodPost, "/trips", tt.body)

			if rec.Code != tt.wantCode {
				t.Fatalf("code: got %d, want %d, body=%s", rec.Code, tt.wantCode, rec.Body.String())
			}
			if !strings.Contains(rec.Body.String(), tt.wantBody) {
				t.Fatalf("body %q does not contain %q", rec.Body.String(), tt.wantBody)
			}
			if tt.wantCode == http.StatusInternalServerError && strings.Contains(rec.Body.String(), "secret") {
				t.Fatalf("internal details leaked: %s", rec.Body.String())
			}
		})
	}
}

func TestTripAPI_Assign_PassesInput(t *testing.T) {
	fake := &fakeTripService{trip: sampleTrip()}
	rec := doTrip(handler.NewTripEngine(fake), http.MethodPost, "/trips", validAssignBody)
	if rec.Code != http.StatusCreated {
		t.Fatalf("code: %d, body=%s", rec.Code, rec.Body.String())
	}
	got := fake.gotAssign
	if got.OrderID != 1 || got.DriverID != 2 || got.VehicleID != 3 {
		t.Fatalf("input: %+v", got)
	}
	if got.TripDate.Format(domain.DateLayout) != "2026-12-25" {
		t.Fatalf("trip date: %v", got.TripDate)
	}
}

func TestTripAPI_ByID(t *testing.T) {
	actions := []struct {
		name   string
		method string
		suffix string
	}{
		{"get", http.MethodGet, ""},
		{"start", http.MethodPost, "/start"},
		{"complete", http.MethodPost, "/complete"},
		{"cancel", http.MethodPost, "/cancel"},
	}
	cases := []struct {
		name     string
		id       string
		err      error
		wantCode int
	}{
		{"ok", "7", nil, http.StatusOK},
		{"not found", "999", domain.ErrNotFound, http.StatusNotFound},
		{"invalid transition", "7", domain.ErrInvalidTransition, http.StatusConflict},
		{"id not a number", "abc", nil, http.StatusBadRequest},
		{"id zero", "0", nil, http.StatusBadRequest},
		{"id negative", "-3", nil, http.StatusBadRequest},
	}
	for _, a := range actions {
		for _, c := range cases {
			if a.name == "get" && errors.Is(c.err, domain.ErrInvalidTransition) {
				continue
			}
			t.Run(a.name+"/"+c.name, func(t *testing.T) {
				fake := &fakeTripService{trip: sampleTrip(), err: c.err}
				rec := doTrip(handler.NewTripEngine(fake), a.method, "/trips/"+c.id+a.suffix, "")
				if rec.Code != c.wantCode {
					t.Fatalf("code: got %d, want %d, body=%s", rec.Code, c.wantCode, rec.Body.String())
				}
				if c.wantCode == http.StatusOK && fake.gotID != 7 {
					t.Fatalf("service got id %d, want 7", fake.gotID)
				}
				if c.wantCode == http.StatusBadRequest && fake.gotID != 0 {
					t.Fatalf("service must not be called on bad id, got id %d", fake.gotID)
				}
			})
		}
	}
}

func TestTripAPI_List(t *testing.T) {
	t.Run("all", func(t *testing.T) {
		fake := &fakeTripService{trips: []domain.Trip{sampleTrip()}}
		rec := doTrip(handler.NewTripEngine(fake), http.MethodGet, "/trips", "")
		if rec.Code != http.StatusOK {
			t.Fatalf("code: %d", rec.Code)
		}
		if fake.gotStatus != "" {
			t.Fatalf("status filter: %q", fake.gotStatus)
		}
		if !strings.Contains(rec.Body.String(), `"id":7`) {
			t.Fatalf("body: %s", rec.Body.String())
		}
	})
	t.Run("filter passed to service", func(t *testing.T) {
		fake := &fakeTripService{}
		rec := doTrip(handler.NewTripEngine(fake), http.MethodGet, "/trips?status=done", "")
		if rec.Code != http.StatusOK || fake.gotStatus != domain.StatusDone {
			t.Fatalf("code=%d status=%q", rec.Code, fake.gotStatus)
		}
	})
	t.Run("empty list is [] not null", func(t *testing.T) {
		fake := &fakeTripService{trips: nil}
		rec := doTrip(handler.NewTripEngine(fake), http.MethodGet, "/trips", "")
		if strings.TrimSpace(rec.Body.String()) != "[]" {
			t.Fatalf("body: %q", rec.Body.String())
		}
	})
	t.Run("invalid status", func(t *testing.T) {
		rec := doTrip(handler.NewTripEngine(&fakeTripService{}), http.MethodGet, "/trips?status=oops", "")
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("code: %d", rec.Code)
		}
	})
	t.Run("service error", func(t *testing.T) {
		fake := &fakeTripService{err: errors.New("db down")}
		rec := doTrip(handler.NewTripEngine(fake), http.MethodGet, "/trips", "")
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("code: %d", rec.Code)
		}
	})
}

func TestTripAPI_Routing(t *testing.T) {
	engine := handler.NewTripEngine(&fakeTripService{trip: sampleTrip()})

	if rec := doTrip(engine, http.MethodGet, "/trips/", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("trailing slash: got %d, want 404", rec.Code)
	}
	if rec := doTrip(engine, http.MethodGet, "/trips/7/unknown", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("unknown path: got %d, want 404", rec.Code)
	}
	if rec := doTrip(engine, http.MethodDelete, "/trips/7", ""); rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("wrong method: got %d, want 405", rec.Code)
	}
	rec := doTrip(engine, http.MethodGet, "/trips/zzz/start", "")
	if !strings.Contains(rec.Header().Get("Content-Type"), "application/json") {
		t.Fatalf("errors must be JSON, got %q", rec.Header().Get("Content-Type"))
	}
}

func TestWithTrips(t *testing.T) {
	rest := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTeapot)
	})
	engine := handler.NewTripEngine(&fakeTripService{trip: sampleTrip(), trips: []domain.Trip{sampleTrip()}})
	h := http.NewServeMux()
	h.Handle("/trips", engine)
	h.Handle("/trips/", engine)
	h.Handle("/", rest)

	tests := []struct {
		name     string
		method   string
		path     string
		wantCode int
	}{
		{"trips list", http.MethodGet, "/trips", http.StatusOK},
		{"trip by id", http.MethodGet, "/trips/7", http.StatusOK},
		{"trip start", http.MethodPost, "/trips/7/start", http.StatusOK},
		{"old drivers", http.MethodGet, "/drivers", http.StatusTeapot},
		{"old orders by id", http.MethodGet, "/orders/1", http.StatusTeapot},
		{"old health", http.MethodGet, "/health", http.StatusTeapot},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := doTrip(h, tt.method, tt.path, "")
			if rec.Code != tt.wantCode {
				t.Fatalf("code: got %d, want %d", rec.Code, tt.wantCode)
			}
		})
	}
}
