package tournament

import (
	"database/sql"
	"errors"
	"testing"
	"time"
	"vyking-task/internal/domain"
)

// mockTournamentRepository implements domain.TournamentRepository for testing
type mockTournamentRepository struct {
	tournaments []domain.Tournament
	err         error
}

func (m *mockTournamentRepository) FindAll(page int, perPage int) ([]domain.Tournament, error) {
	start := (page - 1) * perPage
	end := start + perPage
	if start > len(m.tournaments) {
		return []domain.Tournament{}, nil
	}
	if end > len(m.tournaments) {
		end = len(m.tournaments)
	}

	return m.tournaments[start:end], nil
}

func (m *mockTournamentRepository) FindByID(id int64) (*domain.Tournament, error) {
	if m.err != nil {
		return nil, m.err
	}
	for _, t := range m.tournaments {
		if t.ID == id {
			return &t, nil
		}
	}
	return nil, nil
}

func (m *mockTournamentRepository) Create(tournament *domain.Tournament) error {
	if m.err != nil {
		return m.err
	}
	tournament.ID = int64(len(m.tournaments) + 1)
	m.tournaments = append(m.tournaments, *tournament)
	return nil
}
func (m *mockTournamentRepository) Finish(tx *sql.Tx, id int64) (*domain.Tournament, error) {
	if m.err != nil {
		return nil, m.err
	}
	for i, t := range m.tournaments {
		if t.ID == id {
			m.tournaments[i].EndDate = time.Now()
			return &m.tournaments[i], nil
		}
	}
	return nil, nil
}

func (m *mockTournamentRepository) DistributePrizeTx(tx *sql.Tx, id int64) error {
	if m.err != nil {
		return m.err
	}
	return nil
}

func (m *mockTournamentRepository) Begin() (*sql.Tx, error) {
	if m.err != nil {
		return nil, m.err
	}
	return &sql.Tx{}, nil
}
func TestGetTournaments(t *testing.T) {
	mockRepo := &mockTournamentRepository{
		tournaments: []domain.Tournament{
			{ID: 1, Name: "First", Prize: 100000, StartDate: time.Time{}, EndDate: time.Time{}},
			{ID: 2, Name: "Second", Prize: 200000, StartDate: time.Time{}, EndDate: time.Time{}},
		},
	}

	svc := NewTournamentService(mockRepo)
	tournaments, err := svc.GetTournaments(1, 2)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(tournaments) != 2 {
		t.Fatalf("expected 2 tournaments, got %d", len(tournaments))
	}

	if tournaments[0].Name != "First" {
		t.Errorf("expected tournament First, got %s", tournaments[0].Name)
	}
}

func TestGetPlayerByID(t *testing.T) {
	repo := &mockTournamentRepository{
		tournaments: []domain.Tournament{{ID: 1, Name: "First"}},
	}
	svc := NewTournamentService(repo)

	tour, err := svc.GetTournamentByID(1)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if tour == nil || tour.Name != "First" {
		t.Fatalf("expected First, got %#v", tour)
	}

	tour, err = svc.GetTournamentByID(99)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if tour != nil {
		t.Fatalf("expected nil tournament for ID=99, got %#v", tour)
	}
}

func TestGetPlayerByID_InvalidID(t *testing.T) {
	repo := &mockTournamentRepository{}
	svc := NewTournamentService(repo)

	_, err := svc.GetTournamentByID(0)
	if err == nil {
		t.Fatal("expected error for invalid ID, got nil")
	}
}

func TestAddTournament_Success(t *testing.T) {
	repo := &mockTournamentRepository{}
	svc := NewTournamentService(repo)

	tournament := &domain.Tournament{Name: "New", Prize: 10000, StartDate: time.Time{}, EndDate: time.Time{}}
	err := svc.AddTournament(tournament)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if tournament.ID == 0 {
		t.Fatal("expected tournament ID to be set")
	}
}

func TestAddTournament_InvalidInput(t *testing.T) {
	repo := &mockTournamentRepository{}
	svc := NewTournamentService(repo)

	err := svc.AddTournament(&domain.Tournament{Name: "", Prize: 0, StartDate: time.Time{}, EndDate: time.Time{}})
	if err == nil {
		t.Fatal("expected validation error, got nil")
	}
}

func TestRepositoryErrorPropagation(t *testing.T) {
	repo := &mockTournamentRepository{err: errors.New("db error")}
	svc := NewTournamentService(repo)

	_, err := svc.GetTournaments(2, 4)
	if err == nil {
		t.Fatal("expected db error, got nil")
	}

	err = svc.AddTournament(&domain.Tournament{Name: "X", Prize: 1000000})
	if err == nil {
		t.Fatal("expected db error, got nil")
	}
}
func TestFinishTournamentByID_Success(t *testing.T) {
	mockRepo := &mockTournamentRepository{
		tournaments: []domain.Tournament{
			{ID: 1, Name: "First", Prize: 1000, StartDate: time.Now()},
		},
	}

	svc := NewTournamentService(mockRepo)

	tournament, err := svc.FinishTournamentByID(1)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if tournament == nil {
		t.Fatal("expected tournament, got nil")
	}

	if tournament.EndDate.IsZero() {
		t.Fatal("expected EndDate to be set, got zero value")
	}
}

func TestFinishTournamentByID_InvalidID(t *testing.T) {
	mockRepo := &mockTournamentRepository{}
	svc := NewTournamentService(mockRepo)

	tournament, err := svc.FinishTournamentByID(0)
	if err == nil {
		t.Fatal("expected error for invalid ID, got nil")
	}
	if tournament != nil {
		t.Fatalf("expected nil tournament, got %#v", tournament)
	}
}

func TestFinishTournamentByID_NotFound(t *testing.T) {
	mockRepo := &mockTournamentRepository{
		tournaments: []domain.Tournament{
			{ID: 1, Name: "First", Prize: 1000, StartDate: time.Now()},
		},
	}

	svc := NewTournamentService(mockRepo)

	tournament, err := svc.FinishTournamentByID(99) // ID does not exist
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if tournament != nil {
		t.Fatalf("expected nil tournament, got %#v", tournament)
	}
}

func TestFinishTournamentByID_DistributePrizeError(t *testing.T) {
	mockRepo := &mockTournamentRepository{
		tournaments: []domain.Tournament{
			{ID: 1, Name: "First", Prize: 1000, StartDate: time.Now()},
		},
		err: errors.New("distribute prize failed"),
	}

	svc := NewTournamentService(mockRepo)

	tournament, err := svc.FinishTournamentByID(1)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if tournament != nil {
		t.Fatalf("expected nil tournament due to error, got %#v", tournament)
	}
}
