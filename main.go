package main

import (
	"fmt"
	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	echoSwagger "github.com/swaggo/echo-swagger"
	"log"
	"os"
	customMiddleware "vyking-task/cmd/middleware"
	"vyking-task/internal/api/handler"
	"vyking-task/internal/database"
	"vyking-task/internal/database/seed"
	"vyking-task/internal/repository"
	pService "vyking-task/internal/service/player"
	tService "vyking-task/internal/service/tournament"
)

func main() {
	fmt.Println("Hello Vyking!")

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	port := os.Getenv("PORT")
	driver := os.Getenv("DB_DRIVER")
	username := os.Getenv("DB_USERNAME")
	password := os.Getenv("DB_PASSWORD")
	host := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	dbName := os.Getenv("DB_NAME")

	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go [seed|run]")
		return
	}
	db := database.CreateConn(driver, username, password, host, dbPort, dbName)
	defer db.Close()

	command := os.Args[1]
	switch command {
	case "seed":
		fmt.Println("Seeding database...")
		playerIDs, err := seed.SeedPlayers(db, 1000)
		if err != nil {
			log.Fatalf("Failed to seed players: %v", err)
		}

		tournamentIDs, err := seed.SeedTournaments(db, 10)
		if err != nil {
			log.Fatalf("Failed to seed tournaments: %v", err)
		}

		if err := seed.SeedTournamentPlayer(db, tournamentIDs, playerIDs); err != nil {
			log.Fatalf("Failed to seed tournament players: %v", err)
		}

		fmt.Println("Seeding completed successfully!")
	default:
		fmt.Println("Unknown command:", command)
	}

	e := echo.New()

	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	e.HTTPErrorHandler = customMiddleware.HttpErrorHandler

	playerRepo := repository.NewPlayerRepository(db)
	playerService := pService.NewPlayerService(playerRepo)
	tournamentRepo := repository.NewTournamentRepository(db)
	tournamentService := tService.NewTournamentService(tournamentRepo)

	handler.NewPlayerHandler(e, playerService)
	handler.NewTournamentHandler(e, tournamentService)

	e.GET("/swagger/*", echoSwagger.WrapHandler)

	e.Logger.Fatal(e.Start(":" + port))
}
