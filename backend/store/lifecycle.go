package store

import "example.com/aquaculture-water-service/domain"

// Transition 通过领域生命周期状态机推进池塘状态。
func (s *Store) Transition(id string, target domain.PondState) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	pond, ok := s.ponds[id]
	if !ok {
		return domain.ErrPondNotFound
	}
	return domain.NewPondLifecycle().Apply(pond, target)
}
