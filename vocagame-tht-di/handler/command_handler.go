package handler

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"voicegame-tht-di/errors"
	"voicegame-tht-di/services"
)

type CommandHandler struct {
	service services.ParkingService
}

func NewCommandHandler(service services.ParkingService) *CommandHandler {
	return &CommandHandler{
		service: service,
	}
}

func (h *CommandHandler) HandleCommand(command string) {
	parts := strings.Fields(command)
	if len(parts) == 0 {
		return
	}

	cmd := parts[0]

	switch cmd {
	case "create_parking_lot":
		h.handleCreateParkingLot(parts)
	case "park":
		h.handlePark(parts)
	case "leave":
		h.handleLeave(parts)
	case "status":
		h.handleStatus()
	default:
		fmt.Printf("Error: unknown command %s\n", cmd)
	}
}

func (h *CommandHandler) handleCreateParkingLot(parts []string) {
	if len(parts) < 2 {
		fmt.Println("Error: create_parking_lot requires capacity")
		return
	}

	capacity, err := strconv.Atoi(parts[1])
	if err != nil {
		fmt.Printf("Error: invalid capacity %s\n", parts[1])
		return
	}

	err = h.service.CreateParkingLot(capacity)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Printf("Created a parking lot with %d slots\n", capacity)
}

func (h *CommandHandler) handlePark(parts []string) {
	if len(parts) < 2 {
		fmt.Println("Error: park requires car number")
		return
	}

	slotNumber, err := h.service.ParkCar(parts[1])
	if err != nil {
		if err == errors.ErrParkingLotFull {
			fmt.Println("Sorry, parking lot is full")
		} else {
			fmt.Printf("Error: %v\n", err)
		}
		return
	}

	fmt.Printf("Allocated slot number: %d\n", slotNumber)
}

func (h *CommandHandler) handleLeave(parts []string) {
	if len(parts) < 3 {
		fmt.Println("Error: leave requires car number and hours")
		return
	}

	hours, err := strconv.Atoi(parts[2])
	if err != nil {
		fmt.Printf("Error: invalid hours %s\n", parts[2])
		return
	}

	slotNumber, charge, err := h.service.UnparkCar(parts[1], hours)
	if err != nil {
		if err == errors.ErrCarNotFound {
			fmt.Printf("Registration number %s not found\n", parts[1])
		} else {
			fmt.Printf("Error: %v\n", err)
		}
		return
	}

	fmt.Printf("Registration number %s with Slot Number %d is free with Charge $%d\n",
		parts[1], slotNumber, charge)
}

func (h *CommandHandler) handleStatus() {
	cars, err := h.service.GetParkingStatus()
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	if len(cars) == 0 {
		fmt.Println("Parking lot is empty")
		return
	}

	fmt.Printf("%-12s %s\n", "Slot No.", "Registration No.")
	for _, car := range cars {
		fmt.Printf("%-12d %s\n", car.SlotNumber, car.RegistrationNumber)
	}
}

func (h *CommandHandler) ProcessFile(filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		return fmt.Errorf("error opening file: %v", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			h.HandleCommand(line)
		}
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("error reading file: %v", err)
	}

	return nil
}
