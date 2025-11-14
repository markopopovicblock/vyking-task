package domain

import (
	"database/sql"
	"time"
)

type Tournament struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Prize     int64     `json:"prize"`
	StartDate time.Time `json:"startDate"`
	EndDate   time.Time `json:"endDate"`
}

type TournamentRepository interface {
	FindAll(page int, perPage int) ([]Tournament, error)
	FindByID(id int64) (*Tournament, error)
	Create(tournament *Tournament) error

	Begin() (*sql.Tx, error)
	DistributePrizeTx(tx *sql.Tx, id int64) error
	Finish(tx *sql.Tx, id int64) (*Tournament, error)
}

type TournamentService interface {
	GetTournaments(page int, perPage int) ([]Tournament, error)
	GetTournamentByID(id int64) (*Tournament, error)
	AddTournament(tournament *Tournament) error

	FinishTournamentByID(id int64) (*Tournament, error)
}
