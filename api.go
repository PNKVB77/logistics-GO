package main

import (
	"net/http"
)

// driverAPI связывает хендлеры с хранилищем: хендлеры становятся её методами
// и обращаются к хранилищу через a.store.
type driverAPI struct {
	store *DriverStore
}
type vehicleAPI struct {
	store *VehicleStore
}
type routeAPI struct {
	store *RouteStore
}

type orderAPI struct {
	store *OrderStore
}

type tripAPI struct {
	store *TripStore
}

// newHandler собирает ОДИН роутер на всё приложение: один сервер, один mux.
// Здесь регистрируется то, что общее (health), а маршруты каждой сущности
// добавляют свои функции register... Routes.
func newHandler(d *DriverStore, v *VehicleStore, r *RouteStore, o *OrderStore, t *TripStore) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", health)
	registerDriverHandler(mux, d)
	registerVehicleHandler(mux, v)
	registerRouteHandler(mux, r)
	registerOrderHandler(mux, o)
	registerTripHandler(mux, t)
	return mux
}
func registerDriverHandler(mux *http.ServeMux, store *DriverStore) {
	api := driverAPI{store: store}
	mux.HandleFunc("POST /drivers", api.createDriver)
	mux.HandleFunc("GET /drivers/{id}", api.getDriver)
	mux.HandleFunc("GET /drivers", api.getDrivers)
	mux.HandleFunc("PUT /drivers/{id}", api.updateDriver)
	mux.HandleFunc("DELETE /drivers/{id}", api.deleteDriver)
}

func registerVehicleHandler(mux *http.ServeMux, store *VehicleStore) {
	api := vehicleAPI{store: store}
	mux.HandleFunc("POST /vehicles", api.createVehicle)
	mux.HandleFunc("GET /vehicles/{id}", api.getVehicle)
	mux.HandleFunc("GET /vehicles", api.getVehicles)
	mux.HandleFunc("PUT /vehicles/{id}", api.updateVehicle)
	mux.HandleFunc("DELETE /vehicles/{id}", api.deleteVehicle)
}

func registerRouteHandler(mux *http.ServeMux, store *RouteStore) {
	api := routeAPI{store: store}
	mux.HandleFunc("POST /routes", api.createRoute)
	mux.HandleFunc("GET /routes/{id}", api.getRoute)
	mux.HandleFunc("GET /routes", api.getRoutes)
	mux.HandleFunc("PUT /routes/{id}", api.updateRoute)
	mux.HandleFunc("DELETE /routes/{id}", api.deleteRoute)
}

func registerOrderHandler(mux *http.ServeMux, store *OrderStore) {
	api := orderAPI{store: store}
	mux.HandleFunc("POST /orders", api.createOrder)
	mux.HandleFunc("GET /orders/{id}", api.getOrder)
	mux.HandleFunc("GET /orders", api.getOrders)
	mux.HandleFunc("PUT /orders/{id}", api.updateOrder)
	mux.HandleFunc("DELETE /orders/{id}", api.deleteOrder)
}

func registerTripHandler(mux *http.ServeMux, store *TripStore) {
	//	api := tripAPI{store: store}
	//	mux.HandleFunc("POST /trips", nil)
	//	mux.HandleFunc("GET /trips", nil)
	//	mux.HandleFunc("GET /trips/:id", nil)
	//	mux.HandleFunc("POST /trips/:id/start", nil)
	//	mux.HandleFunc("GET /trips/:id/complete", nil)
	//	mux.HandleFunc("GET /trips/:id/cancel", nil)
	//
}
