package models

type Car struct {
	RegistrationNumber string
	SlotNumber         int
}

type ParkingLot struct {
	Capacity       int
	OccupiedSlots  map[int]*Car
	AvailableSlots []int
}
