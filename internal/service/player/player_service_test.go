package service

import (
	"errors"
	"testing"
	"vyking-task/internal/domain"
)

// mockPlayerRepository implements domain.PlayerRepository for testing
type mockPlayerRepository struct {
	players []domain.Player
	err     error
}

func (m *mockPlayerRepository) FindAll(page int, perPage int) ([]domain.Player, error) {
	if m.err != nil {
		return nil, m.err
	}

	start := (page - 1) * perPage
	end := start + perPage
	if start > len(m.players) {
		return []domain.Player{}, nil
	}
	if end > len(m.players) {
		end = len(m.players)
	}

	return m.players[start:end], nil
}

func (m *mockPlayerRepository) FindByID(id int64) (*domain.Player, error) {
	if m.err != nil {
		return nil, m.err
	}
	for _, p := range m.players {
		if p.ID == id {
			return &p, nil
		}
	}
	return nil, nil
}

func (m *mockPlayerRepository) FindByEmail(email string) (*domain.Player, error) {
	if m.err != nil {
		return nil, m.err
	}
	for _, p := range m.players {
		if p.Email == email {
			return &p, nil
		}
	}
	return nil, nil
}

func (m *mockPlayerRepository) Create(player *domain.Player) error {
	if m.err != nil {
		return m.err
	}
	player.ID = int64(len(m.players) + 1)
	m.players = append(m.players, *player)
	return nil
}

func (m *mockPlayerRepository) DeleteByID(id int64) error {
	if m.err != nil {
		return m.err
	}
	for i, p := range m.players {
		if p.ID == id {
			m.players = append(m.players[:i], m.players[i+1:]...)
			return nil
		}
	}
	return errors.New("not found")
}

func TestGetPlayers(t *testing.T) {
	mockRepo := &mockPlayerRepository{
		players: []domain.Player{
			{ID: 1, Name: "Alice", Email: "alice@example.com", Balance: 10000},
			{ID: 2, Name: "Bob", Email: "bob@example.com", Balance: 20000000},
			{ID: 3, Name: "Charlie", Email: "charlie@example.com", Balance: 500},
		},
	}

	svc := NewPlayerService(mockRepo)

	players, err := svc.GetPlayers(1, 2)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(players) != 2 {
		t.Fatalf("expected 2 players, got %d", len(players))
	}
	if players[0].Name != "Alice" {
		t.Errorf("expected first player Alice, got %s", players[0].Name)
	}

	// Test second page
	players, err = svc.GetPlayers(2, 2)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(players) != 1 {
		t.Fatalf("expected 1 player on second page, got %d", len(players))
	}
	if players[0].Name != "Charlie" {
		t.Errorf("expected Charlie on page 2, got %s", players[0].Name)
	}
}

func TestGetPlayerByID(t *testing.T) {
	repo := &mockPlayerRepository{
		players: []domain.Player{{ID: 1, Name: "Alice"}},
	}
	svc := NewPlayerService(repo)

	p, err := svc.GetPlayerByID(1)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if p == nil || p.Name != "Alice" {
		t.Fatalf("expected Alice, got %#v", p)
	}

	p, err = svc.GetPlayerByID(99)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if p != nil {
		t.Fatalf("expected nil player for ID=99, got %#v", p)
	}
}

func TestGetPlayerByID_InvalidID(t *testing.T) {
	repo := &mockPlayerRepository{}
	svc := NewPlayerService(repo)

	_, err := svc.GetPlayerByID(0)
	if err == nil {
		t.Fatal("expected error for invalid ID, got nil")
	}
}

func TestAddPlayer_Success(t *testing.T) {
	repo := &mockPlayerRepository{}
	svc := NewPlayerService(repo)

	player := &domain.Player{Name: "New", Email: "new@player.com"}
	err := svc.AddPlayer(player)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if player.ID == 0 {
		t.Fatal("expected player ID to be set")
	}
}

func TestAddPlayer_InvalidInput(t *testing.T) {
	repo := &mockPlayerRepository{}
	svc := NewPlayerService(repo)

	err := svc.AddPlayer(&domain.Player{Name: "", Email: ""})
	if err == nil {
		t.Fatal("expected validation error, got nil")
	}
}

func TestDeletePlayer(t *testing.T) {
	repo := &mockPlayerRepository{
		players: []domain.Player{{ID: 1, Name: "DeleteMe"}},
	}
	svc := NewPlayerService(repo)

	err := svc.DeletePlayer(1)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(repo.players) != 0 {
		t.Fatalf("expected player to be deleted")
	}
}

func TestDeletePlayer_InvalidID(t *testing.T) {
	repo := &mockPlayerRepository{}
	svc := NewPlayerService(repo)

	err := svc.DeletePlayer(0)
	if err == nil {
		t.Fatal("expected error for invalid ID")
	}
}

func TestRepositoryErrorPropagation(t *testing.T) {
	repo := &mockPlayerRepository{err: errors.New("db error")}
	svc := NewPlayerService(repo)

	_, err := svc.GetPlayers(1, 10)
	if err == nil {
		t.Fatal("expected db error, got nil")
	}

	err = svc.AddPlayer(&domain.Player{Name: "X", Email: "x@x.com"})
	if err == nil {
		t.Fatal("expected db error, got nil")
	}

	err = svc.DeletePlayer(1)
	if err == nil {
		t.Fatal("expected db error, got nil")
	}
}
