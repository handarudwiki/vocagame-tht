package errors

import "errors"

var (
	ErrParkingLotNotCreated = errors.New("parking lot not created")
	ErrParkingLotFull       = errors.New("parking lot is full")
	ErrCarNotFound          = errors.New("car not found")
	ErrCarAlreadyParked     = errors.New("car already parked")
	ErrInvalidCapacity      = errors.New("invalid capacity")
)
