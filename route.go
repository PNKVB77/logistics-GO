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
	created, err := route.store.Create(r.Context(), d)
	if err != nil {
		writeStoreError(w, err)
	}
	writeJSON(w, http.StatusCreated, created)
}
func (route *routeAPI) getRoute(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	rt, err := route.store.Get(r.Context(), id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, rt)
}
func (route *routeAPI) getRoutes(w http.ResponseWriter, r *http.Request) {
	rt, err := route.store.List(r.Context())
	if err != nil {
		writeStoreError(w, err)
	}
	writeJSON(w, http.StatusOK, rt)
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
	rt, err := route.store.Update(r.Context(), id, decoder)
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
	err := route.store.Delete(r.Context(), id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent) // 204 нет тела. writeJSON не использую
}
