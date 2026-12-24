package main

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

// transitionRequest - необязательное тело для start/complete/cancel.
type transitionRequest struct {
	Notes *string `json:"notes" binding:"omitempty,max=500"`
}

// отвечает JSON error с нужным статусом
func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// переводит ошибку хранилища в HTTP-response
func writeStoreError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		writeError(w, http.StatusNotFound, "not found")
	case errors.Is(err, ErrPlateExists):
		writeError(w, http.StatusConflict, "plate already exists")
	case errors.Is(err, ErrInfoExists):
		writeError(w, http.StatusConflict, "full name or phone already exists")
	case errors.Is(err, ErrOriginDestinationExists):
		writeError(w, http.StatusConflict, "origin-destination already in use")
	case errors.Is(err, ErrInvalidRouteId):
		writeError(w, http.StatusBadRequest, "invalid route id")
	case errors.Is(err, ErrRouteInUse):
		writeError(w, http.StatusConflict, "route is used in orders")
	default:
		slog.Error("store error", "error", err)
		writeError(w, http.StatusInternalServerError, "internal error")
	}
}

// writeTripError превращает ошибку домена в HTTP-ответ.
func writeTripError(c *gin.Context, err error) {
	if errors.Is(err, ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	for _, rule := range tripConflictErrors {
		if errors.Is(err, rule) {
			c.JSON(http.StatusConflict, gin.H{"error": rule.Error()})
			return
		}
	}
	slog.Error("trip error", "error", err)
	c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
}

// writeBindError отвечает 400: для ошибки проверки называет поле, для битого JSON даёт общий текст.
func writeBindError(c *gin.Context, err error) {
	var verrs validator.ValidationErrors
	if errors.As(err, &verrs) && len(verrs) > 0 {
		fe := verrs[0]
		var msg string
		switch fe.Tag() {
		case "required":
			msg = fe.Field() + " is required"
		case "gt":
			msg = fe.Field() + " must be greater than " + fe.Param()
		case "datetime":
			msg = fe.Field() + " must be YYYY-MM-DD"
		default:
			msg = fe.Field() + " is invalid"
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": msg})
		return
	}
	c.JSON(http.StatusBadRequest, gin.H{"error": "invalid json body"})
}

// парсит id из пути. Сама возвращает ответ и выходить с false
func parseID(w http.ResponseWriter, r *http.Request) (int, bool) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		writeError(w, http.StatusBadRequest, "invalid id")
		return 0, false
	}
	return id, true
}
func licenceRank(categories string) (int, bool) {
	categories = strings.ToUpper(strings.TrimSpace(categories))

	switch categories {
	case "B":
		return 1, true
	case "C":
		return 2, true
	case "CE":
		return 3, true
	default:
		return 0, false

	}

}
func isValidLicence(driver, required string) bool {
	driverRank, ok := licenceRank(driver)
	if !ok {
		return false
	}
	requiredRank, ok := licenceRank(required)
	if !ok {
		return false
	}
	return driverRank >= requiredRank
}
func restCalculation(distance float64) time.Duration {
	if distance <= 0 {
		distance = 200
	}
	if distance <= 300 {
		return 18 * time.Hour
	} else if distance <= 600 {
		return 24 * time.Hour
	} else if distance <= 1000 {
		return 30 * time.Hour
	}
	return 36 * time.Hour
}

// useJSONFieldNames просит валидатор называть поля по тегу json (order_id), а не по Go-имени (OrderID).
func useJSONFieldNames() {
	v, ok := binding.Validator.Engine().(*validator.Validate)
	if !ok {
		return
	}
	v.RegisterTagNameFunc(func(f reflect.StructField) string {
		name := strings.Split(f.Tag.Get("json"), ",")[0]
		if name == "" || name == "-" {
			return f.Name
		}
		return name
	})
}

// normalizeNotes обрезает пробелы; пустая строка означает «не передано».
func normalizeNotes(n *string) *string {
	if n == nil {
		return nil
	}
	s := strings.TrimSpace(*n)
	if s == "" {
		return nil
	}
	return &s
}

// tripAction реализует start, complete и cancel. Тело необязательно,
// но для reasonRequired (cancel) заметка обязательна.
func tripAction(do func(ctx context.Context, id int, notes *string) (Trip, error), reasonRequired bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || id < 1 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
			return
		}
		var req transitionRequest
		if err := c.ShouldBindJSON(&req); err != nil && !errors.Is(err, io.EOF) { // io.EOF: тела нет, это нормально
			writeBindError(c, err)
			return
		}
		notes := normalizeNotes(req.Notes)
		if reasonRequired && notes == nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "notes is required"})
			return
		}
		trip, err := do(c.Request.Context(), id, notes)
		if err != nil {
			writeTripError(c, err)
			return
		}
		c.JSON(http.StatusOK, trip)
	}
}
