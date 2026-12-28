package domain

import "time"

const (
	StatusAvailable = "available"
	StatusResting   = "resting"
	StatusOnTrip    = "on_trip"
)

var LicenceCategories = []string{"B", "CE", "C"}

type Driver struct {
	ID              int        `json:"id" db:"id"`
	FullName        string     `json:"full_name" db:"full_name"`
	Phone           string     `json:"phone" db:"phone"`
	LicenceCategory string     `json:"licence_category" db:"licence_category"`
	Status          string     `json:"status" db:"status"`
	RestUntil       *time.Time `json:"rest_until,omitempty" db:"rest_until"`
}
