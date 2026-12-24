package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

const (
	statusAssigned   = "assigned"
	statusInProgress = "in_progress"
	statusDone       = "done"
	statusCancelled  = "cancelled"
	statusOnTrip     = "on_trip"
)

var tripStatuses = []string{statusAssigned, statusInProgress, statusDone, statusCancelled}

var (
	ErrOrderNotNew       = errors.New("order is not new")
	ErrDriverBusy        = errors.New("driver is busy")
	ErrVehicleBusy       = errors.New("vehicle is busy")
	ErrLicenceTooLow     = errors.New("licence is too low")
	ErrOverCapacity      = errors.New("capacity is over")
	ErrInvalidTransition = errors.New("invalid transition")
)

// Ошибки правил: все дают 409 (запрос понятен, но конфликтует с состоянием).
var tripConflictErrors = []error{
	ErrOrderNotNew,
	ErrDriverBusy,
	ErrVehicleBusy,
	ErrLicenceTooLow,
	ErrOverCapacity,
	ErrInvalidTransition,
}

type Trip struct {
	ID        int        `json:"id" db:"id"`
	OrderID   int        `json:"order_id" db:"order_id"`
	DriverID  int        `json:"driver_id" db:"driver_id"`
	VehicleID int        `json:"vehicle_id" db:"vehicle_id"`
	TripDate  time.Time  `json:"trip_date" db:"trip_date"`
	Status    string     `json:"status" db:"status"`
	Notes     *string    `json:"notes" db:"notes"`
	StartedAt *time.Time `json:"started_at" db:"started_at"`
	CreatedAt time.Time  `json:"created_at" db:"created_at"`
}

type AssignInput struct {
	OrderID   int       `json:"order_id" db:"order_id"`
	DriverID  int       `json:"driver_id" db:"driver_id"`
	VehicleID int       `json:"vehicle_id" db:"vehicle_id"`
	TripDate  time.Time `json:"trip_date" db:"trip_date"`
	Notes     *string   `json:"notes" db:"notes"`
}

// assignRequest - тело POST /trips. Правила проверки заданы тегами binding.
type assignRequest struct {
	OrderID   int     `json:"order_id" binding:"required,gt=0"`
	DriverID  int     `json:"driver_id" binding:"required,gt=0"`
	VehicleID int     `json:"vehicle_id" binding:"required,gt=0"`
	TripDate  string  `json:"trip_date" binding:"required,datetime=2006-01-02"`
	Notes     *string `json:"notes" binding:"omitempty,max=255"`
}

// TripService - то, что обработчикам нужно от хранилища рейсов.
// Интерфейс объявлен здесь, рядом с потребителем: в тестах подставляем заглушку.
type TripService interface {
	Assign(ctx context.Context, in AssignInput) (Trip, error)
	Start(ctx context.Context, id int, notes *string) (Trip, error)
	Complete(ctx context.Context, id int, notes *string) (Trip, error)
	Cancel(ctx context.Context, id int, notes *string) (Trip, error)
	Get(ctx context.Context, id int) (Trip, error)
	List(ctx context.Context, status string) ([]Trip, error)
}

// tripJSON отличается от Trip только датой: в JSON это строка YYYY-MM-DD
// (так же сделано для заказов).
type tripJSON struct {
	ID        int        `json:"id"`
	OrderID   int        `json:"order_id"`
	DriverID  int        `json:"driver_id"`
	VehicleID int        `json:"vehicle_id"`
	TripDate  string     `json:"trip_date"`
	Status    string     `json:"status"`
	Notes     *string    `json:"notes"`
	StartedAt *time.Time `json:"started_at"`
}

func (t Trip) MarshalJSON() ([]byte, error) {
	return json.Marshal(tripJSON{
		ID:        t.ID,
		OrderID:   t.OrderID,
		DriverID:  t.DriverID,
		VehicleID: t.VehicleID,
		TripDate:  t.TripDate.Format(dateLayout),
		Status:    t.Status,
		Notes:     t.Notes,
		StartedAt: t.StartedAt,
	})
}

func assignTrip(store TripService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req assignRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			writeBindError(c, err)
			return
		}
		date, err := time.Parse(dateLayout, req.TripDate)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "trip_date must be YYYY-MM-DD"})
			return
		}
		trip, err := store.Assign(c.Request.Context(), AssignInput{
			OrderID:   req.OrderID,
			DriverID:  req.DriverID,
			VehicleID: req.VehicleID,
			TripDate:  date,
			Notes:     normalizeNotes(req.Notes),
		})
		if err != nil {
			writeTripError(c, err)
			return
		}
		c.JSON(http.StatusCreated, trip)
	}
}

func listTrips(store TripService) gin.HandlerFunc {
	return func(c *gin.Context) {
		status := c.Query("status")
		if status != "" && !slices.Contains(tripStatuses, status) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid status"})
			return
		}
		trips, err := store.List(c.Request.Context(), status)
		if err != nil {
			writeTripError(c, err)
			return
		}
		if trips == nil {
			trips = []Trip{} // в JSON должно быть [], а не null
		}
		c.JSON(http.StatusOK, trips)
	}
}

// tripByID реализует Get, Start, Complete и Cancel.
func tripByID(do func(ctx context.Context, id int) (Trip, error), okStatus int) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || id < 1 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
			return
		}
		trip, err := do(c.Request.Context(), id)
		if err != nil {
			writeTripError(c, err)
			return
		}
		c.JSON(okStatus, trip)
	}
}
