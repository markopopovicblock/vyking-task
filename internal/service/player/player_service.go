package service

import (
	"errors"
	"vyking-task/internal/domain"
)

type playerService struct {
	repo domain.PlayerRepository
}

func NewPlayerService(repo domain.PlayerRepository) domain.PlayerService {
	return &playerService{repo}
}

func (s *playerService) GetPlayers(page int, perPage int) ([]domain.Player, error) {
	return s.repo.FindAll(page, perPage)
}

func (s *playerService) GetPlayerByID(id int64) (*domain.Player, error) {
	if id <= 0 {
		return nil, errors.New("invalid ID")
	}
	return s.repo.FindByID(id)
}

func (s *playerService) GetPlayerByEmail(email string) (*domain.Player, error) {
	if email == "" {
		return nil, errors.New("email is required")
	}
	return s.repo.FindByEmail(email)
}

func (s *playerService) AddPlayer(player *domain.Player) error {
	if player.Name == "" || player.Email == "" {
		return errors.New("name and email required")
	}
	return s.repo.Create(player)
}

func (s *playerService) DeletePlayer(id int64) error {
	if id <= 0 {
		return errors.New("invalid ID")
	}
	return s.repo.DeleteByID(id)
}

func (s *playerService) GetRankedPlayers(page int, perPage int) ([]domain.PlayerRank, error) {
	return s.repo.FindRankedPlayers(page, perPage)
}
