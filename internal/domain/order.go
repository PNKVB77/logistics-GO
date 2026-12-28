package domain

import (
	"bytes"
	"encoding/json"
	"fmt"
	"time"
)

const (
	StatusNew  = "new"
	DateLayout = "2006-01-02"
)

type Order struct {
	ID         int       `json:"id" db:"id"`
	CargoName  string    `json:"cargo_name" db:"cargo_name"`
	WeightTons float64   `json:"weight_tons" db:"weight_tons"`
	OrderDate  time.Time `json:"order_date" db:"order_date"`
	RouteID    int       `json:"route_id" db:"route_id"`
	Status     string    `json:"status" db:"status"`
}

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
		OrderDate:  o.OrderDate.Format(DateLayout),
		RouteID:    o.RouteID,
		Status:     o.Status,
	})
}

func (o *Order) UnmarshalJSON(data []byte) error {
	var j orderJSON
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&j); err != nil {
		return err
	}
	var date time.Time
	if j.OrderDate != "" {
		var err error
		date, err = time.Parse(DateLayout, j.OrderDate)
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
