package domain

import (
	"strings"
	"time"
)

func LicenceRank(category string) (int, bool) {
	category = strings.ToUpper(strings.TrimSpace(category))
	switch category {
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

func IsValidLicence(driver, required string) bool {
	driverRank, ok := LicenceRank(driver)
	if !ok {
		return false
	}
	requiredRank, ok := LicenceRank(required)
	if !ok {
		return false
	}
	return driverRank >= requiredRank
}

func RestCalculation(distance float64) time.Duration {
	if distance <= 0 {
		distance = 200
	}
	switch {
	case distance <= 300:
		return 18 * time.Hour
	case distance <= 600:
		return 24 * time.Hour
	case distance <= 1000:
		return 30 * time.Hour
	default:
		return 36 * time.Hour
	}
}
