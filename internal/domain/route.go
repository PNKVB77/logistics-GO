package domain

type Route struct {
	ID          int     `json:"id" db:"id"`
	Origin      string  `json:"origin" db:"origin"`
	Destination string  `json:"destination" db:"destination"`
	DistanceKM  float64 `json:"distance_km" db:"distance_km"`
}
