package main

import (
	"fmt"
	"log"
	"os"
	"vyking-task/internal/database"
	"vyking-task/internal/database/seed"
)

func main() {
	fmt.Println("Hello Vyking!")

	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go [seed|run]")
		return
	}
	db := database.CreateConn()
	defer db.Close()

	command := os.Args[1]
	switch command {
	case "seed":
		fmt.Println("Seeding database...")
		_, err := seed.SeedPlayers(db, 1000)
		if err != nil {
			log.Fatalf("Failed to seed players: %v", err)
		}
		_, err = seed.SeedTournaments(db, 10)
		if err != nil {
			log.Fatalf("Failed to seed tournaments: %v", err)
		}

		fmt.Println("Seeding completed successfully!")
	default:
		fmt.Println("Unknown command:", command)
	}
}
