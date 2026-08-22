package store

import (
	"example.com/aquaculture-water-service/domain"
	"sync"
)

type Store struct {
	mu    sync.RWMutex
	ponds map[string]*domain.Pond
}

func New() *Store {
	items := []*domain.Pond{
		{ID: "pond-01", Name: "Hatchery North", Species: "tilapia", DissolvedOxygen: 4.8, PH: 7.2, WaterState: "attention"},
		{ID: "pond-02", Name: "Grow-out East", Species: "shrimp", DissolvedOxygen: 6.1, PH: 7.8, WaterState: "stable"},
	}
	ponds := make(map[string]*domain.Pond, len(items))
	for _, p := range items {
		ponds[p.ID] = p
	}
	return &Store{ponds: ponds}
}

func NewEmpty() *Store {
	return &Store{}
}

func (s *Store) List() []domain.Pond {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var result []domain.Pond
	for _, pond := range s.ponds {
		result = append(result, *pond)
	}
	return result
}

func (s *Store) Intervene(id, action string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	pond, ok := s.ponds[id]
	if !ok {
		return domain.ErrPondNotFound
	}
	return domain.ApplyIntervention(pond, action)
}

func (s *Store) CreatePond(pond *domain.Pond) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ponds[pond.ID] = pond
	return nil
}
