package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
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

// newHandler собирает ОДИН роутер на всё приложение: один сервер, один mux.
// Здесь регистрируется то, что общее (health), а маршруты каждой сущности
// добавляют свои функции register... Routes
func newHandler(d *DriverStore, v *VehicleStore, r *RouteStore, o *OrderStore) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", health)
	registerDriverHandler(mux, d)
	registerVehicleHandler(mux, v)
	registerRouteHandler(mux, r)
	registerOrderHandler(mux, o)
	return mux
}

// withTrips отдаёт /trips Gin-движку, а всё остальное прежнему обработчику.
func withTrips(rest http.Handler, store TripService) http.Handler {
	engine := newTripEngine(store)
	mux := http.NewServeMux()
	mux.Handle("/trips", engine)
	mux.Handle("/trips/", engine)
	mux.Handle("/", rest)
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

// newTripEngine собирает Gin-движок только для рейсов.
func newTripEngine(store TripService) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	binding.EnableDecoderDisallowUnknownFields = true // неизвестное поле в теле даёт 400, как у заказов
	useJSONFieldNames()

	engine := gin.New() // без Default(): логирование и recovery подключим на весь сервер позже
	engine.RedirectTrailingSlash = false
	engine.HandleMethodNotAllowed = true

	engine.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
	})
	engine.NoMethod(func(c *gin.Context) {
		c.JSON(http.StatusMethodNotAllowed, gin.H{"error": "method not allowed"})
	})

	engine.POST("/trips", assignTrip(store))
	engine.GET("/trips", listTrips(store))
	engine.GET("/trips/:id", tripByID(store.Get, http.StatusOK))
	engine.POST("/trips/:id/start", tripByID(store.Start, http.StatusOK))
	engine.POST("/trips/:id/complete", tripByID(store.Complete, http.StatusOK))
	engine.POST("/trips/:id/cancel", tripByID(store.Cancel, http.StatusOK))
	return engine
}
