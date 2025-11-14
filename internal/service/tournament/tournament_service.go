package tournament

import (
	"errors"
	"fmt"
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

func (s *tournamentService) FinishTournamentByID(id int64) (*domain.Tournament, error) {
	if id <= 0 {
		return nil, errors.New("invalid ID")
	}

	tx, err := s.repo.Begin()
	if err != nil {
		return nil, err
	}

	tournament, err := s.repo.Finish(tx, id)
	if err != nil {
		tx.Rollback()
		return nil, err
	}

	err = s.repo.DistributePrizeTx(tx, id)
	if err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("failed to distribute prizes: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return tournament, nil
}
