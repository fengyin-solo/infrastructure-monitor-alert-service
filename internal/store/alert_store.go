package store

import (
	"monitoralert/internal/model"
)

func (s *MemoryStore) CreateAlert(a *model.Alert) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.alerts[a.ID] = a
	return nil
}

func (s *MemoryStore) GetAlert(id string) (*model.Alert, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	a, ok := s.alerts[id]
	if !ok {
		return nil, ErrNotFound
	}
	// 返回副本，避免调用方（例如回调/重试路径）通过返回的指针改写存储的终态，
	// 导致详情与列表看到不一致的告警状态。
	cp := *a
	return &cp, nil
}

func (s *MemoryStore) ListAlerts() []*model.Alert {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Alert, 0, len(s.alerts))
	for _, a := range s.alerts {
		cp := *a
		list = append(list, &cp)
	}
	return list
}

func (s *MemoryStore) UpdateAlert(a *model.Alert) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.alerts[a.ID]; !ok {
		return ErrNotFound
	}
	s.alerts[a.ID] = a
	return nil
}

func (s *MemoryStore) DeleteAlert(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.alerts[id]; !ok {
		return ErrNotFound
	}
	delete(s.alerts, id)
	return nil
}

func (s *MemoryStore) GetAlertByRuleIDAndStatus(ruleID, status string) (*model.Alert, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, a := range s.alerts {
		if a.RuleID == ruleID && a.Status == status {
			return a, nil
		}
	}
	return nil, ErrNotFound
}
