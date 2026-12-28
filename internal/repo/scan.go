package repo

import "kultura-logistics/internal/domain"

const tripColumns = "id, order_id, driver_id, vehicle_id, trip_date, status, notes, started_at"

type rowScanner interface {
	Scan(dest ...any) error
}

func scanTrip(row rowScanner, trip *domain.Trip) error {
	return row.Scan(
		&trip.ID, &trip.OrderID, &trip.DriverID, &trip.VehicleID,
		&trip.TripDate, &trip.Status, &trip.Notes, &trip.StartedAt,
	)
}
