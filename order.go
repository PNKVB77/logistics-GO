package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

const statusNew = "new"
const dateLayout = "2006-01-02"

type Order struct {
	ID         int       `json:"id" db:"id"`
	CargoName  string    `json:"cargo_name" db:"cargo_name"`
	WeightTons float64   `json:"weight_tons" db:"weight_tons"`
	OrderDate  time.Time `json:"order_date" db:"order_date"`
	RouteID    int       `json:"route_id" db:"route_id"`
	Status     string    `json:"status" db:"status"`
}

// orderJSON отличается от Order только датой: в JSON это строка YYYY-MM-DD.
// дата в GET выходит как 2026-12-10;
// на входе 2026-12-10 принимается, 10.12.2026 даёт ошибку, битый JSON тоже;
// неизвестное поле (zzz) даёт ошибку;
// если поля order_date нет, дата остаётся нулевой;
// id и status в теле принимаются, как в твоих тестах для других сущностей.
type orderJSON struct {
	ID         int     `json:"id"`
	CargoName  string  `json:"cargo_name"`
	WeightTons float64 `json:"weight_tons"`
	OrderDate  string  `json:"order_date"`
	RouteID    int     `json:"route_id"`
	Status     string  `json:"status"`
}

func (o Order) MarshalJSON() ([]byte, error) {
	return json.Marshal(orderJSON{
		ID:         o.ID,
		CargoName:  o.CargoName,
		WeightTons: o.WeightTons,
		OrderDate:  o.OrderDate.Format(dateLayout),
		RouteID:    o.RouteID,
		Status:     o.Status,
	})
}

func (o *Order) UnmarshalJSON(data []byte) error {
	var j orderJSON
	// DisallowUnknownFields внешнего декодера сюда не доходит, поэтому повторяем его здесь.
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&j); err != nil {
		return err
	}
	var date time.Time
	if j.OrderDate != "" {
		var err error
		date, err = time.Parse(dateLayout, j.OrderDate)
		if err != nil {
			return fmt.Errorf("order_date must be YYYY-MM-DD: %w", err)
		}
	}
	*o = Order{
		ID:         j.ID,
		CargoName:  j.CargoName,
		WeightTons: j.WeightTons,
		OrderDate:  date,
		RouteID:    j.RouteID,
		Status:     j.Status,
	}
	return nil
}

func decodeOrder(w http.ResponseWriter, r *http.Request) (Order, bool) {
	var order Order
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if err := d.Decode(&order); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json body")
		return Order{}, false
	}
	if strings.TrimSpace(order.CargoName) == "" {
		writeError(w, http.StatusBadRequest, "cargo name is required")
		return Order{}, false
	}
	if order.WeightTons <= 0 {
		writeError(w, http.StatusBadRequest, "weight tons must be set and greater than zero")
		return Order{}, false
	}
	if order.OrderDate.IsZero() {
		writeError(w, http.StatusBadRequest, "order date is required")
		return Order{}, false
	}
	if order.RouteID <= 0 {
		writeError(w, http.StatusBadRequest, "route id is required")
		return Order{}, false
	}
	return order, true
}

func (o *orderAPI) createOrder(w http.ResponseWriter, r *http.Request) {
	order, ok := decodeOrder(w, r)
	if !ok {
		return
	}
	order.Status = statusNew
	created, err := o.store.Create(r.Context(), order)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (o *orderAPI) getOrder(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	order, err := o.store.Get(r.Context(), id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, order)
}

func (o *orderAPI) getOrders(w http.ResponseWriter, r *http.Request) {
	orders, err := o.store.List(r.Context(), r.URL.Query().Get("status"))
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, orders)
}

func (o *orderAPI) updateOrder(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	decoder, ok := decodeOrder(w, r)
	if !ok {
		return
	}
	ord, err := o.store.Update(r.Context(), id, decoder)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, ord)
}

func (o *orderAPI) deleteOrder(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	err := o.store.Delete(r.Context(), id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
