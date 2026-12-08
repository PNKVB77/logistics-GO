package main

import (
	"encoding/json"
	"net/http"
)

type Route struct {
	ID          int     `json:"id" db:"id"`
	Origin      string  `json:"origin" db:"origin"`
	Destination string  `json:"destination" db:"destination"`
	DistanceKM  float64 `json:"distance_km" db:"distance_km"`
}

func decodeRoute(w http.ResponseWriter, r *http.Request) (Route, bool) {
	var route Route
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if err := d.Decode(&route); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json body")
		return Route{}, false
	}
	if route.Origin == "" || route.Destination == "" {
		writeError(w, http.StatusBadRequest, "invalid origin or destination: must be set")
		return Route{}, false
	}
	if route.DistanceKM <= 0 {
		writeError(w, http.StatusBadRequest, "invalid distance: must be greater than zero")
		return Route{}, false
	}
	return route, true
}
func (route *routeAPI) createRoute(w http.ResponseWriter, r *http.Request) {
	d, ok := decodeRoute(w, r)
	if !ok {
		return
	}
	writeJSON(w, http.StatusCreated, route.store.Create(d))
}
func (route *routeAPI) getRoute(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	rt, err := route.store.Get(id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, rt)
}
func (route *routeAPI) getRoutes(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, route.store.List())
}
func (route *routeAPI) updateRoute(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	decoder, ok := decodeRoute(w, r)
	if !ok {
		return
	}
	rt, err := route.store.Update(id, decoder)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, rt)
}
func (route *routeAPI) deleteRoute(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	// TODO: Удаление запрещено, если маршрут используется в заказах
	err := route.store.Delete(id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent) // 204 нет тела. writeJSON не использую
}
