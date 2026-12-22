package main

import (
	"errors"
	"strings"
	"time"
)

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

const (
	statusAssigned   = "assigned"
	statusInProgress = "in_progress"
	statusDone       = "done"
	statusCancelled  = "cancelled"
	statusOnTrip     = "on_trip"
)

var (
	ErrOrderNotNew       = errors.New("order is not new")
	ErrDriverBusy        = errors.New("driver is busy")
	ErrVehicleBusy       = errors.New("vehicle is busy")
	ErrLicenceTooLow     = errors.New("licence is too low")
	ErrOverCapacity      = errors.New("capacity is over")
	ErrInvalidTransition = errors.New("invalid transition")
	//ErrNotFound          = errors.New("not found") -> 'ErrNotFound' redeclared in this package
)

func licenceRank(categories string) (int, bool) {
	categories = strings.ToUpper(strings.TrimSpace(categories))

	switch categories {
	case "B":
		return 1, true
	case "C":
		return 2, true
	case "CE":
		return 3, true
	default:
		return 0, false

	}

}
func isValidLicence(driver, required string) bool {
	driverRank, ok := licenceRank(driver)
	if !ok {
		return false
	}
	requiredRank, ok := licenceRank(required)
	if !ok {
		return false
	}
	return driverRank >= requiredRank
}

func restCalculation(distance float64) time.Duration {
	if distance <= 0 {
		distance = 200
	}
	if distance <= 300 {
		return 18 * time.Hour
	} else if distance <= 600 {
		return 24 * time.Hour
	} else if distance <= 1000 {
		return 30 * time.Hour
	}
	return 36 * time.Hour
}
