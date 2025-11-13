package domain

import "time"

type Player struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Balance   int64     `json:"balance"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type PlayerRepository interface {
	FindAll(page int, perPage int) ([]Player, error)
	FindByID(id int64) (*Player, error)
	FindByEmail(email string) (*Player, error)
	Create(player *Player) error
	DeleteByID(id int64) error
}

type PlayerService interface {
	GetPlayers(page int, perPage int) ([]Player, error)
	GetPlayerByID(id int64) (*Player, error)
	GetPlayerByEmail(email string) (*Player, error)
	AddPlayer(player *Player) error
	DeletePlayer(id int64) error
}
