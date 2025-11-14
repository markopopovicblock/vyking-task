package seed

import (
	"database/sql"
	"fmt"
	"github.com/brianvoe/gofakeit/v7"
	"time"
)

func SeedPlayers(db *sql.DB, count int) ([]int64, error) {
	playerIDs := make([]int64, 0, count)
	for i := 0; i < count; i++ {
		res, err := db.Exec(`
			INSERT INTO player (name, email, balance)
			VALUES (?, ?, ?)
		`, gofakeit.Name(), gofakeit.Email(), gofakeit.Int32())
		if err != nil {
			return nil, fmt.Errorf("failed to insert player: %w", err)
		}
		id, _ := res.LastInsertId()
		playerIDs = append(playerIDs, id)
	}
	return playerIDs, nil
}

func SeedTournaments(db *sql.DB, count int) ([]int, error) {
	tournamentIDs := make([]int, 0, count)
	for i := 0; i < count; i++ {
		res, err := db.Exec(`
			INSERT INTO tournament (name, prize, start_date, end_date)
			VALUES (?, ?, ?, ?)
		`, gofakeit.Company(), gofakeit.Int32(),
			time.Now(), time.Now().Add(7*24*time.Hour))
		if err != nil {
			return nil, fmt.Errorf("failed to insert tournament: %w", err)
		}
		id, _ := res.LastInsertId()
		tournamentIDs = append(tournamentIDs, int(id))
	}
	return tournamentIDs, nil
}
func SeedTournamentPlayer(db *sql.DB, tournamentIDs []int, playerIDs []int64) error {
	for _, tournamentID := range tournamentIDs {
		for _, playerID := range playerIDs {
			_, err := db.Exec(`
				INSERT INTO tournament_player (tournament_id, player_id, bet, joined_at)
				VALUES (?, ?, ?, ?)
			`, tournamentID, playerID, gofakeit.Number(10, 10000), time.Now())
			if err != nil {
				return fmt.Errorf("failed to insert tournament_player: %w", err)
			}
		}
	}
	return nil
}
