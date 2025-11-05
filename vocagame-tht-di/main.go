package main

import (
	"fmt"
	"os"
	"voicegame-tht-di/handler"
	"voicegame-tht-di/repositories"
	"voicegame-tht-di/services"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go <input_file>")
		os.Exit(1)
	}

	filename := os.Args[1]

	repo := repositories.NewInMemoryParkingRepository()
	svc := services.NewParkingService(repo)
	cmdHandler := handler.NewCommandHandler(svc)

	if err := cmdHandler.ProcessFile(filename); err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}
}
