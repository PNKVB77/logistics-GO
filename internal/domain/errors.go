package domain

import "errors"

var (
	ErrNotFound = errors.New("not found")

	// ErrPlateExists Ошибки сущностей
	ErrPlateExists             = errors.New("plate already exists")
	ErrInfoExists              = errors.New("full_name or phone already in use")
	ErrOriginDestinationExists = errors.New("origin-destination already exists")
	ErrInvalidRouteID          = errors.New("invalid route id")
	ErrRouteInUse              = errors.New("route already in use")
	ErrOrderInUse              = errors.New("order already in use")
	// ErrOrderNotNew Ошибки правил рейсов (HTTP 409)
	ErrOrderNotNew       = errors.New("order is not new")
	ErrDriverBusy        = errors.New("driver is busy")
	ErrVehicleBusy       = errors.New("vehicle is busy")
	ErrLicenceTooLow     = errors.New("licence is too low")
	ErrOverCapacity      = errors.New("capacity is over")
	ErrInvalidTransition = errors.New("invalid transition")
	// ErrEmailExists Ошибки авторизации и пользователей
	ErrEmailExists        = errors.New("email already exists")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrInvalidInput       = errors.New("invalid input")
)

var TripConflictErrors = []error{
	ErrOrderNotNew,
	ErrDriverBusy,
	ErrVehicleBusy,
	ErrLicenceTooLow,
	ErrOverCapacity,
	ErrInvalidTransition,
}
