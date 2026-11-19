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

// newHandler собирает ОДИН роутер на всё приложение: один сервер, один mux.
// Здесь регистрируется то, что общее (health), а маршруты каждой сущности
// добавляют свои функции register...Routes.
func newHandler(d *DriverStore, v *VehicleStore) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", health)
	registerDriverHandler(mux, d)
	registerVehicleHandler(mux, v)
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
