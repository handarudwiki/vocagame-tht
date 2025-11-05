package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Car struct {
	RegistrationNumber string
	SlotNumber         int
}

type ParkingLot struct {
	Capacity       int
	Slots          map[int]*Car
	CarToSlot      map[string]int
	AvailableSlots []int
}

func NewParkingLot(capacity int) *ParkingLot {
	pl := &ParkingLot{
		Capacity:       capacity,
		Slots:          make(map[int]*Car),
		CarToSlot:      make(map[string]int),
		AvailableSlots: make([]int, 0, capacity),
	}

	for i := 1; i <= capacity; i++ {
		pl.AvailableSlots = append(pl.AvailableSlots, i)
	}

	return pl
}

func (pl *ParkingLot) Park(carNumber string) {

	if _, exists := pl.CarToSlot[carNumber]; exists {
		fmt.Printf("Car %s is already parked\n", carNumber)
		return
	}

	if len(pl.AvailableSlots) == 0 {
		fmt.Println("Sorry, parking lot is full")
		return
	}

	slotNumber := pl.AvailableSlots[0]
	pl.AvailableSlots = pl.AvailableSlots[1:]

	car := &Car{
		RegistrationNumber: carNumber,
		SlotNumber:         slotNumber,
	}
	pl.Slots[slotNumber] = car
	pl.CarToSlot[carNumber] = slotNumber

	fmt.Printf("Allocated slot number: %d\n", slotNumber)
}

func (pl *ParkingLot) Leave(carNumber string, hours int) {

	slotNumber, exists := pl.CarToSlot[carNumber]
	if !exists {
		fmt.Printf("Registration number %s not found\n", carNumber)
		return
	}

	charge := pl.calculateCharge(hours)

	delete(pl.Slots, slotNumber)
	delete(pl.CarToSlot, carNumber)

	pl.addAvailableSlot(slotNumber)

	fmt.Printf("Registration number %s with Slot Number %d is free with Charge $%d\n",
		carNumber, slotNumber, charge)
}

func (pl *ParkingLot) calculateCharge(hours int) int {
	if hours <= 2 {
		return 10
	}
	return 10 + (hours-2)*10
}

func (pl *ParkingLot) addAvailableSlot(slot int) {
	pos := 0
	for pos < len(pl.AvailableSlots) && pl.AvailableSlots[pos] < slot {
		pos++
	}

	pl.AvailableSlots = append(pl.AvailableSlots, 0)
	copy(pl.AvailableSlots[pos+1:], pl.AvailableSlots[pos:])
	pl.AvailableSlots[pos] = slot
}

func (pl *ParkingLot) Status() {
	if len(pl.Slots) == 0 {
		fmt.Println("Parking lot is empty")
		return
	}

	fmt.Printf("%-12s %s\n", "Slot No.", "Registration No.")

	for i := 1; i <= pl.Capacity; i++ {
		if car, exists := pl.Slots[i]; exists {
			fmt.Printf("%-12d %s\n", i, car.RegistrationNumber)
		}
	}
}

type CommandProcessor struct {
	parkingLot *ParkingLot
}

func NewCommandProcessor() *CommandProcessor {
	return &CommandProcessor{}
}

func (cp *CommandProcessor) ProcessCommand(command string) {
	parts := strings.Fields(command)
	if len(parts) == 0 {
		return
	}

	cmd := parts[0]

	switch cmd {
	case "create_parking_lot":
		if len(parts) < 2 {
			fmt.Println("Error: create_parking_lot requires capacity")
			return
		}
		capacity, err := strconv.Atoi(parts[1])
		if err != nil {
			fmt.Printf("Error: invalid capacity %s\n", parts[1])
			return
		}
		cp.parkingLot = NewParkingLot(capacity)
		fmt.Printf("Created a parking lot with %d slots\n", capacity)

	case "park":
		if cp.parkingLot == nil {
			fmt.Println("Error: parking lot not created")
			return
		}
		if len(parts) < 2 {
			fmt.Println("Error: park requires car number")
			return
		}
		cp.parkingLot.Park(parts[1])

	case "leave":
		if cp.parkingLot == nil {
			fmt.Println("Error: parking lot not created")
			return
		}
		if len(parts) < 3 {
			fmt.Println("Error: leave requires car number and hours")
			return
		}
		hours, err := strconv.Atoi(parts[2])
		if err != nil {
			fmt.Printf("Error: invalid hours %s\n", parts[2])
			return
		}
		cp.parkingLot.Leave(parts[1], hours)

	case "status":
		if cp.parkingLot == nil {
			fmt.Println("Error: parking lot not created")
			return
		}
		cp.parkingLot.Status()

	default:
		fmt.Printf("Error: unknown command %s\n", cmd)
	}
}

func (cp *CommandProcessor) ProcessFile(filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		return fmt.Errorf("error opening file: %v", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			cp.ProcessCommand(line)
		}
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("error reading file: %v", err)
	}

	return nil
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go <input_file>")
		os.Exit(1)
	}

	filename := os.Args[1]

	processor := NewCommandProcessor()
	if err := processor.ProcessFile(filename); err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}
}
