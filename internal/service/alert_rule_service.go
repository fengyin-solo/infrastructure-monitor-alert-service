package service

import (
	"sort"
	"time"

	"monitoralert/internal/model"
	"monitoralert/pkg/idgen"
)

func (s *Service) CreateAlertRule(input model.AlertRule) (*model.AlertRule, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetMetric(input.MetricID); err != nil {
		return nil, model.NewValidationError("metric_id", "指标不存在")
	}
	for _, cid := range input.ChannelIDs {
		if _, err := s.store.GetChannel(cid); err != nil {
			return nil, model.NewValidationError("channel_ids", "通知渠道不存在: "+cid)
		}
	}
	r := &model.AlertRule{
		ID:         idgen.Hex(),
		MetricID:   input.MetricID,
		Name:       input.Name,
		Condition:  input.Condition,
		Threshold:  input.Threshold,
		Duration:   input.Duration,
		Severity:   input.Severity,
		Status:     input.Status,
		ChannelIDs: input.ChannelIDs,
		CreatedAt:  time.Now(),
	}
	if err := s.store.CreateAlertRule(r); err != nil {
		return nil, err
	}
	return r, nil
}

func (s *Service) GetAlertRule(id string) (*model.AlertRule, error) {
	return s.store.GetAlertRule(id)
}

func (s *Service) ListAlertRules(filter model.AlertRuleFilter, page, size int) ([]*model.AlertRule, int, error) {
	all := s.store.ListAlertRules()
	matched := make([]*model.AlertRule, 0, len(all))
	for _, r := range all {
		if filter.Match(r) {
			matched = append(matched, r)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.AlertRule{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateAlertRule(id string, input model.AlertRule) (*model.AlertRule, error) {
	r, err := s.store.GetAlertRule(id)
	if err != nil {
		return nil, err
	}
	if input.Name != "" {
		r.Name = input.Name
	}
	if input.MetricID != "" {
		if _, err := s.store.GetMetric(input.MetricID); err != nil {
			return nil, model.NewValidationError("metric_id", "指标不存在")
		}
		r.MetricID = input.MetricID
	}
	if input.Condition != "" {
		r.Condition = input.Condition
	}
	r.Threshold = input.Threshold
	if input.Duration >= 0 {
		r.Duration = input.Duration
	}
	if input.Severity != "" {
		r.Severity = input.Severity
	}
	if input.Status != "" {
		r.Status = input.Status
	}
	if input.ChannelIDs != nil {
		for _, cid := range input.ChannelIDs {
			if _, err := s.store.GetChannel(cid); err != nil {
				return nil, model.NewValidationError("channel_ids", "通知渠道不存在: "+cid)
			}
		}
		r.ChannelIDs = input.ChannelIDs
	}
	if err := r.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateAlertRule(r); err != nil {
		return nil, err
	}
	return r, nil
}

func (s *Service) DeleteAlertRule(id string) error {
	return s.store.DeleteAlertRule(id)
}
