package tournament

import (
	"errors"
	"vyking-task/internal/domain"
)

type tournamentService struct {
	repo domain.TournamentRepository
}

func NewTournamentService(repo domain.TournamentRepository) domain.TournamentService {
	return &tournamentService{repo}
}

func (s *tournamentService) GetTournaments(page int, perPage int) ([]domain.Tournament, error) {
	return s.repo.FindAll(page, perPage)
}

func (s *tournamentService) GetTournamentByID(id int64) (*domain.Tournament, error) {
	if id <= 0 {
		return nil, errors.New("invalid ID")
	}
	return s.repo.FindByID(id)
}

func (s *tournamentService) AddTournament(tournament *domain.Tournament) error {
	//TODO: Expand check
	if tournament.Name == "" {
		return errors.New("name is required")
	}
	return s.repo.Create(tournament)
}
