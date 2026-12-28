package handler

import (
	"context"
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"

	"kultura-logistics/internal/domain"
)

type TripService interface {
	Assign(ctx context.Context, in domain.AssignInput) (domain.Trip, error)
	Start(ctx context.Context, id int) (domain.Trip, error)
	Complete(ctx context.Context, id int) (domain.Trip, error)
	Cancel(ctx context.Context, id int) (domain.Trip, error)
	Get(ctx context.Context, id int) (domain.Trip, error)
	List(ctx context.Context, status string) ([]domain.Trip, error)
}

type assignRequest struct {
	OrderID   int    `json:"order_id" binding:"required,gt=0"`
	DriverID  int    `json:"driver_id" binding:"required,gt=0"`
	VehicleID int    `json:"vehicle_id" binding:"required,gt=0"`
	TripDate  string `json:"trip_date" binding:"required,datetime=2006-01-02"`
}

func NewTripEngine(svc TripService) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	binding.EnableDecoderDisallowUnknownFields = true
	useJSONFieldNames()

	engine := gin.New()
	engine.RedirectTrailingSlash = false
	engine.HandleMethodNotAllowed = true

	engine.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
	})
	engine.NoMethod(func(c *gin.Context) {
		c.JSON(http.StatusMethodNotAllowed, gin.H{"error": "method not allowed"})
	})

	engine.POST("/trips", assignTrip(svc))
	engine.GET("/trips", listTrips(svc))
	engine.GET("/trips/:id", tripByID(svc.Get, http.StatusOK))
	engine.POST("/trips/:id/start", tripByID(svc.Start, http.StatusOK))
	engine.POST("/trips/:id/complete", tripByID(svc.Complete, http.StatusOK))
	engine.POST("/trips/:id/cancel", tripByID(svc.Cancel, http.StatusOK))
	return engine
}

func assignTrip(svc TripService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req assignRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			writeBindError(c, err)
			return
		}
		date, err := time.Parse(domain.DateLayout, req.TripDate)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "trip_date must be YYYY-MM-DD"})
			return
		}
		trip, err := svc.Assign(c.Request.Context(), domain.AssignInput{
			OrderID:   req.OrderID,
			DriverID:  req.DriverID,
			VehicleID: req.VehicleID,
			TripDate:  date,
		})
		if err != nil {
			writeTripError(c, err)
			return
		}
		c.JSON(http.StatusCreated, trip)
	}
}

func listTrips(svc TripService) gin.HandlerFunc {
	return func(c *gin.Context) {
		status := c.Query("status")
		if status != "" && !slices.Contains(domain.TripStatuses, status) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid status"})
			return
		}
		trips, err := svc.List(c.Request.Context(), status)
		if err != nil {
			writeTripError(c, err)
			return
		}
		if trips == nil {
			trips = []domain.Trip{}
		}
		c.JSON(http.StatusOK, trips)
	}
}

func tripByID(do func(ctx context.Context, id int) (domain.Trip, error), okStatus int) gin.HandlerFunc {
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
