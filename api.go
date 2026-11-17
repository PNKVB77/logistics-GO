package main

import "net/http"

// driverAPI связывает хендлеры с хранилищем: хендлеры становятся её методами
// и обращаются к хранилищу через a.store.
type driverAPI struct {
	store *DriverStore
}

func newHandler(store *DriverStore) http.Handler {
	api := driverAPI{store: store}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", health)
	mux.HandleFunc("POST /drivers", api.createDriver)
	mux.HandleFunc("GET /drivers/{id}", api.getDriver)
	mux.HandleFunc("GET /drivers", api.getDrivers)
	mux.HandleFunc("PUT /drivers/{id}", api.updateDriver)
	mux.HandleFunc("DELETE /drivers/{id}", api.deleteDriver)
	return mux
}
