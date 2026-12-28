package handler

import "net/http"

func Health(w http.ResponseWriter, _ *http.Request) {
	WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func NewHandler(
	d DriverService,
	v VehicleService,
	r RouteService,
	o OrderService,
	t TripService,
) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", Health)

	NewDriverHandler(d).RegisterRoutes(mux)
	NewVehicleHandler(v).RegisterRoutes(mux)
	NewRouteHandler(r).RegisterRoutes(mux)
	NewOrderHandler(o).RegisterRoutes(mux)

	tripEngine := NewTripEngine(t)
	mux.Handle("/trips", tripEngine)
	mux.Handle("/trips/", tripEngine)

	return mux
}
