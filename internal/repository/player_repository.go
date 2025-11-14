package repository

import (
	"database/sql"
	"vyking-task/internal/domain"
)

type playerRepository struct {
	db *sql.DB
}

func NewPlayerRepository(db *sql.DB) domain.PlayerRepository {

	return &playerRepository{db}
}

func (r *playerRepository) FindAll(page int, perPage int) ([]domain.Player, error) {
	offset := (page - 1) * perPage
	rows, err := r.db.Query("SELECT id, name, email, balance FROM player LIMIT ? OFFSET ?", perPage, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var players []domain.Player
	for rows.Next() {
		var p domain.Player
		if err := rows.Scan(&p.ID, &p.Name, &p.Email, &p.Balance); err != nil {
			return nil, err
		}
		players = append(players, p)
	}
	return players, nil
}

func (r *playerRepository) FindByID(id int64) (*domain.Player, error) {
	row := r.db.QueryRow("SELECT id, name, email, balance FROM player WHERE id = ?", id)
	var p domain.Player
	if err := row.Scan(&p.ID, &p.Name, &p.Email, &p.Balance); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &p, nil
}

func (r *playerRepository) FindByEmail(email string) (*domain.Player, error) {
	row := r.db.QueryRow("SELECT id, name, email, balance FROM player WHERE email LIKE ?", "%"+email+"%")
	var p domain.Player
	if err := row.Scan(&p.ID, &p.Name, &p.Email, &p.Balance); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &p, nil
}

func (r *playerRepository) Create(player *domain.Player) error {
	res, err := r.db.Exec("INSERT INTO player (name, email) VALUES (?, ?)", player.Name, player.Email)
	if err != nil {
		return err
	}
	id, _ := res.LastInsertId()
	player.ID = id
	return nil
}

func (r *playerRepository) DeleteByID(id int64) error {
	_, err := r.db.Exec("DELETE FROM player WHERE id = ?", id)
	return err
}

func (r *playerRepository) FindRankedPlayers(page int, perPage int) ([]domain.PlayerRank, error) {
	offset := (page - 1) * perPage

	query := `
		WITH ranked_players AS (
			SELECT *,
				   RANK() OVER (ORDER BY balance DESC) AS balance_rank
			FROM player
	  	)
	  	SELECT id, name, email, balance, balance_rank FROM ranked_players ORDER BY balance_rank ASC LIMIT ? OFFSET ?;
	`

	rows, err := r.db.Query(query, perPage, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var players []domain.PlayerRank
	for rows.Next() {
		var p domain.PlayerRank
		if err := rows.Scan(&p.ID, &p.Name, &p.Email, &p.Balance, &p.Rank); err != nil {
			return nil, err
		}
		players = append(players, p)
	}

	return players, nil
}
