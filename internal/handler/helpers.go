package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"reflect"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"

	"kultura-logistics/internal/domain"
)

func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("error writing response", "error", err)
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	WriteJSON(w, status, map[string]string{"error": msg})
}

func writeStoreError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		writeError(w, http.StatusNotFound, "not found")
	case errors.Is(err, domain.ErrPlateExists):
		writeError(w, http.StatusConflict, "plate already exists")
	case errors.Is(err, domain.ErrInfoExists):
		writeError(w, http.StatusConflict, "full name or phone already exists")
	case errors.Is(err, domain.ErrOriginDestinationExists):
		writeError(w, http.StatusConflict, "origin-destination already in use")
	case errors.Is(err, domain.ErrInvalidRouteID):
		writeError(w, http.StatusBadRequest, "invalid route id")
	case errors.Is(err, domain.ErrRouteInUse):
		writeError(w, http.StatusConflict, "route is used in orders")
	case errors.Is(err, domain.ErrOrderInUse):
		writeError(w, http.StatusConflict, "order is used in trips")
	default:
		slog.Error("store error", "error", err)
		writeError(w, http.StatusInternalServerError, "internal error")
	}
}

func writeTripError(c *gin.Context, err error) {
	if errors.Is(err, domain.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	for _, rule := range domain.TripConflictErrors {
		if errors.Is(err, rule) {
			c.JSON(http.StatusConflict, gin.H{"error": rule.Error()})
			return
		}
	}
	slog.Error("trip error", "error", err)
	c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
}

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

func parseID(w http.ResponseWriter, r *http.Request) (int, bool) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		writeError(w, http.StatusBadRequest, "invalid id")
		return 0, false
	}
	return id, true
}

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
