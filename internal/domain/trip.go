package domain

import (
	"encoding/json"
	"time"
)

const (
	StatusAssigned   = "assigned"
	StatusInProgress = "in_progress"
	StatusDone       = "done"
	StatusCancelled  = "cancelled"
)

var TripStatuses = []string{StatusAssigned, StatusInProgress, StatusDone, StatusCancelled}

type Trip struct {
	ID        int        `json:"id" db:"id"`
	OrderID   int        `json:"order_id" db:"order_id"`
	DriverID  int        `json:"driver_id" db:"driver_id"`
	VehicleID int        `json:"vehicle_id" db:"vehicle_id"`
	TripDate  time.Time  `json:"trip_date" db:"trip_date"`
	Status    string     `json:"status" db:"status"`
	Notes     *string    `json:"notes" db:"notes"`
	StartedAt *time.Time `json:"started_at" db:"started_at"`
	CreatedAt time.Time  `json:"created_at" db:"created_at"`
}

type AssignInput struct {
	OrderID   int       `json:"order_id" db:"order_id"`
	DriverID  int       `json:"driver_id" db:"driver_id"`
	VehicleID int       `json:"vehicle_id" db:"vehicle_id"`
	TripDate  time.Time `json:"trip_date" db:"trip_date"`
}

type tripJSON struct {
	ID        int        `json:"id"`
	OrderID   int        `json:"order_id"`
	DriverID  int        `json:"driver_id"`
	VehicleID int        `json:"vehicle_id"`
	TripDate  string     `json:"trip_date"`
	Status    string     `json:"status"`
	Notes     *string    `json:"notes"`
	StartedAt *time.Time `json:"started_at"`
}

func (t Trip) MarshalJSON() ([]byte, error) {
	return json.Marshal(tripJSON{
		ID:        t.ID,
		OrderID:   t.OrderID,
		DriverID:  t.DriverID,
		VehicleID: t.VehicleID,
		TripDate:  t.TripDate.Format(DateLayout),
		Status:    t.Status,
		Notes:     t.Notes,
		StartedAt: t.StartedAt,
	})
}
