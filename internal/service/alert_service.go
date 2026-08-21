package service

import (
	"fmt"
	"sort"
	"time"

	"monitoralert/internal/model"
	"monitoralert/pkg/idgen"
)

func (s *Service) CreateAlert(input model.Alert) (*model.Alert, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetAlertRule(input.RuleID); err != nil {
		return nil, model.NewValidationError("rule_id", "规则不存在")
	}
	if _, err := s.store.GetMetric(input.MetricID); err != nil {
		return nil, model.NewValidationError("metric_id", "指标不存在")
	}
	a := &model.Alert{
		ID:           idgen.Hex(),
		RuleID:       input.RuleID,
		MetricID:     input.MetricID,
		TriggerValue: input.TriggerValue,
		Status:       input.Status,
		Severity:     input.Severity,
		FiredAt:      time.Now(),
		Description:  input.Description,
		Version:      1,
	}
	if err := s.store.CreateAlert(a); err != nil {
		return nil, err
	}
	return a, nil
}

func (s *Service) GetAlert(id string) (*model.Alert, error) {
	return s.store.GetAlert(id)
}

func (s *Service) ListAlerts(filter model.AlertFilter, page, size int) ([]*model.Alert, int, error) {
	all := s.store.ListAlerts()
	matched := make([]*model.Alert, 0, len(all))
	for _, a := range all {
		if filter.Match(a) {
			matched = append(matched, a)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].FiredAt.After(matched[j].FiredAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Alert{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateAlert(id string, input model.Alert) (*model.Alert, error) {
	a, err := s.store.GetAlert(id)
	if err != nil {
		return nil, err
	}
	if input.Status != "" && a.Status != input.Status {
		if !a.CanTransition(input.Status) {
			return nil, model.NewValidationError("status", fmt.Sprintf("无法从 %s 切换到 %s", a.Status, input.Status))
		}
		if err := a.ApplyTransition(input.Status, input.Version); err != nil {
			return nil, err
		}
		if input.Status == model.AlertStatusResolved {
			now := time.Now()
			a.ResolvedAt = &now
		}
	}
	if input.TriggerValue != 0 {
		a.TriggerValue = input.TriggerValue
	}
	if input.Description != "" {
		a.Description = input.Description
	}
	if err := s.store.UpdateAlert(a); err != nil {
		return nil, err
	}
	return a, nil
}

func (s *Service) DeleteAlert(id string) error {
	return s.store.DeleteAlert(id)
}
