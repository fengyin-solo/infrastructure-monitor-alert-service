package store

import (
	"monitoralert/internal/model"
)

func (s *MemoryStore) CreateAlertRule(r *model.AlertRule) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.alertRules {
		if exist.Name == r.Name {
			return ErrConflict
		}
	}
	s.alertRules[r.ID] = r
	return nil
}

func (s *MemoryStore) GetAlertRule(id string) (*model.AlertRule, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	r, ok := s.alertRules[id]
	if !ok {
		return nil, ErrNotFound
	}
	return r, nil
}

func (s *MemoryStore) ListAlertRules() []*model.AlertRule {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.AlertRule, 0, len(s.alertRules))
	for _, r := range s.alertRules {
		list = append(list, r)
	}
	return list
}

func (s *MemoryStore) UpdateAlertRule(r *model.AlertRule) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.alertRules[r.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.alertRules {
		if exist.ID != r.ID && exist.Name == r.Name {
			return ErrConflict
		}
	}
	s.alertRules[r.ID] = r
	return nil
}

func (s *MemoryStore) DeleteAlertRule(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.alertRules[id]; !ok {
		return ErrNotFound
	}
	delete(s.alertRules, id)
	return nil
}
