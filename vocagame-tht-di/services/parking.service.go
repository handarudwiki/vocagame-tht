package services

import (
	"voicegame-tht-di/errors"
	"voicegame-tht-di/models"
	"voicegame-tht-di/repositories"
)

type ParkingService interface {
	CreateParkingLot(capacity int) error
	ParkCar(registrationNumber string) (int, error)
	UnparkCar(registrationNumber string, hours int) (int, int, error)
	GetParkingStatus() ([]*models.Car, error)
}

type ParkingServiceImpl struct {
	repo repositories.ParkingRepository
}

func NewParkingService(repo repositories.ParkingRepository) *ParkingServiceImpl {
	return &ParkingServiceImpl{
		repo: repo,
	}
}

func (s *ParkingServiceImpl) CreateParkingLot(capacity int) error {
	if capacity <= 0 {
		return errors.ErrInvalidCapacity
	}
	return s.repo.CreateParkingLot(capacity)
}

func (s *ParkingServiceImpl) ParkCar(registrationNumber string) (int, error) {
	_, err := s.repo.FindCarByRegistrationNumber(registrationNumber)
	if err == nil {
		return 0, errors.ErrCarAlreadyParked
	}

	slotNumber, err := s.repo.FindAvailableSlot()
	if err != nil {
		return 0, err
	}

	car := &models.Car{
		RegistrationNumber: registrationNumber,
		SlotNumber:         slotNumber,
	}

	err = s.repo.AllocateSlot(slotNumber, car)
	if err != nil {
		return 0, err
	}

	return slotNumber, nil
}

func (s *ParkingServiceImpl) UnparkCar(registrationNumber string, hours int) (int, int, error) {
	car, err := s.repo.FreeSlot(registrationNumber)
	if err != nil {
		return 0, 0, err
	}

	charge := s.calculateCharge(hours)

	return car.SlotNumber, charge, nil
}

func (s *ParkingServiceImpl) calculateCharge(hours int) int {
	if hours <= 2 {
		return 10
	}
	return 10 + (hours-2)*10
}

func (s *ParkingServiceImpl) GetParkingStatus() ([]*models.Car, error) {
	_, err := s.repo.GetParkingLot()
	if err != nil {
		return nil, err
	}

	return s.repo.GetAllOccupiedSlots(), nil
}
