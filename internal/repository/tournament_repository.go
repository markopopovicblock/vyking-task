package repository

import (
	"database/sql"
	"vyking-task/internal/domain"
)

type tournamentRepository struct {
	db *sql.DB
}

func NewTournamentRepository(db *sql.DB) domain.TournamentRepository {
	return &tournamentRepository{db}
}

func (r *tournamentRepository) FindAll(page int, perPage int) ([]domain.Tournament, error) {
	offset := (page - 1) * perPage
	rows, err := r.db.Query("SELECT id, name, prize, start_date, end_date FROM tournament LIMIT ? OFFSET ?", perPage, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tournaments []domain.Tournament
	for rows.Next() {
		var t domain.Tournament
		if err := rows.Scan(&t.ID, &t.Name, &t.Prize, &t.StartDate, &t.EndDate); err != nil {
			return nil, err
		}
		tournaments = append(tournaments, t)
	}
	return tournaments, nil
}

func (r *tournamentRepository) FindByID(id int64) (*domain.Tournament, error) {
	row := r.db.QueryRow("SELECT id, name, prize, start_date, end_date FROM tournament WHERE id = ?", id)
	var t domain.Tournament
	if err := row.Scan(&t.ID, &t.Name, &t.Prize, &t.StartDate, &t.EndDate); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &t, nil
}

func (r *tournamentRepository) Create(tournament *domain.Tournament) error {
	res, err := r.db.Exec("INSERT INTO tournament (name, prize, start_date, end_date) VALUES (?, ?, ?, ?, ?)", tournament.Name, tournament.Prize, tournament.StartDate, tournament.EndDate)
	if err != nil {
		return err
	}
	id, _ := res.LastInsertId()
	tournament.ID = id
	return nil
}

func (r *tournamentRepository) Finish(tx *sql.Tx, id int64) (*domain.Tournament, error) {
	_, err := tx.Exec("UPDATE tournament SET end_date = CURRENT_TIMESTAMP WHERE id = ?", id)
	if err != nil {
		return nil, err
	}

	var t domain.Tournament
	err = tx.QueryRow("SELECT id, name, prize, start_date, end_date FROM tournament WHERE id = ?", id).
		Scan(&t.ID, &t.Name, &t.Prize, &t.StartDate, &t.EndDate)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return &t, nil
}

func (r *tournamentRepository) DistributePrizeTx(tx *sql.Tx, id int64) error {
	_, err := tx.Exec("CALL distribute_tournament_prizes(?)", id)
	return err
}
func (r *tournamentRepository) Begin() (*sql.Tx, error) {
	return r.db.Begin()
}
