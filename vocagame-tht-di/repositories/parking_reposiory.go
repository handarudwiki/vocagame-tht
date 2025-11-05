package repositories

import (
	"voicegame-tht-di/errors"
	"voicegame-tht-di/models"
)

type ParkingRepository interface {
	CreateParkingLot(capacity int) error
	GetParkingLot() (*models.ParkingLot, error)
	FindCarByRegistrationNumber(regNum string) (*models.Car, error)
	FindAvailableSlot() (int, error)
	AllocateSlot(slotNumber int, car *models.Car) error
	FreeSlot(regNum string) (*models.Car, error)
	GetAllOccupiedSlots() []*models.Car
}

type InMemoryParkingRepository struct {
	parkingLot *models.ParkingLot
	carToSlot  map[string]int
}

func NewInMemoryParkingRepository() *InMemoryParkingRepository {
	return &InMemoryParkingRepository{
		carToSlot: make(map[string]int),
	}
}

func (r *InMemoryParkingRepository) CreateParkingLot(capacity int) error {
	slots := make([]int, capacity)
	for i := 0; i < capacity; i++ {
		slots[i] = i + 1
	}

	r.parkingLot = &models.ParkingLot{
		Capacity:       capacity,
		OccupiedSlots:  make(map[int]*models.Car),
		AvailableSlots: slots,
	}
	r.carToSlot = make(map[string]int)

	return nil
}

func (r *InMemoryParkingRepository) GetParkingLot() (*models.ParkingLot, error) {
	if r.parkingLot == nil {
		return nil, errors.ErrParkingLotNotCreated
	}
	return r.parkingLot, nil
}

func (r *InMemoryParkingRepository) FindCarByRegistrationNumber(regNumber string) (*models.Car, error) {
	slotNumber, exists := r.carToSlot[regNumber]
	if !exists {
		return nil, errors.ErrCarNotFound
	}

	car := r.parkingLot.OccupiedSlots[slotNumber]
	return car, nil
}

func (r *InMemoryParkingRepository) FindAvailableSlot() (int, error) {
	if r.parkingLot == nil {
		return 0, errors.ErrParkingLotNotCreated
	}

	if len(r.parkingLot.AvailableSlots) == 0 {
		return 0, errors.ErrParkingLotFull
	}

	return r.parkingLot.AvailableSlots[0], nil
}

func (r *InMemoryParkingRepository) AllocateSlot(slotNumber int, car *models.Car) error {
	if r.parkingLot == nil {
		return errors.ErrParkingLotNotCreated
	}

	r.parkingLot.AvailableSlots = r.parkingLot.AvailableSlots[1:]
	r.parkingLot.OccupiedSlots[slotNumber] = car
	r.carToSlot[car.RegistrationNumber] = slotNumber

	return nil
}

func (r *InMemoryParkingRepository) FreeSlot(regNumber string) (*models.Car, error) {
	slotNumber, exists := r.carToSlot[regNumber]
	if !exists {
		return nil, errors.ErrCarNotFound
	}

	car := r.parkingLot.OccupiedSlots[slotNumber]

	delete(r.parkingLot.OccupiedSlots, slotNumber)
	delete(r.carToSlot, regNumber)

	r.addAvailableSlot(slotNumber)

	return car, nil
}

func (r *InMemoryParkingRepository) addAvailableSlot(slot int) {
	pos := 0
	for pos < len(r.parkingLot.AvailableSlots) && r.parkingLot.AvailableSlots[pos] < slot {
		pos++
	}

	r.parkingLot.AvailableSlots = append(r.parkingLot.AvailableSlots, 0)
	copy(r.parkingLot.AvailableSlots[pos+1:], r.parkingLot.AvailableSlots[pos:])
	r.parkingLot.AvailableSlots[pos] = slot
}

func (r *InMemoryParkingRepository) GetAllOccupiedSlots() []*models.Car {
	if r.parkingLot == nil {
		return []*models.Car{}
	}

	cars := make([]*models.Car, 0, len(r.parkingLot.OccupiedSlots))
	for i := 1; i <= r.parkingLot.Capacity; i++ {
		if car, exists := r.parkingLot.OccupiedSlots[i]; exists {
			cars = append(cars, car)
		}
	}
	return cars
}
