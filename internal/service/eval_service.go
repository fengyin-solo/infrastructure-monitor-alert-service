package service

import (
	"fmt"
	"sort"
	"time"

	"monitoralert/internal/model"
	"monitoralert/internal/store"
	"monitoralert/pkg/idgen"
)

func (s *Service) EvaluateRules() error {
	rules := s.store.ListAlertRules()
	for _, rule := range rules {
		if rule.Status != model.RuleStatusEnabled {
			continue
		}
		if err := s.evaluateRule(rule); err != nil {
			s.log.Errorf("评估规则 %s 失败: %v", rule.ID, err)
		}
	}
	return nil
}

func (s *Service) evaluateRule(rule *model.AlertRule) error {
	samples := s.store.ListSamplesByMetricID(rule.MetricID)
	if len(samples) == 0 {
		return nil
	}

	window := time.Duration(rule.Duration) * time.Second
	if window <= 0 {
		window = 60 * time.Second
	}
	cutoff := time.Now().Add(-window)
	var recent []*model.Sample
	for _, samp := range samples {
		if samp.Timestamp.After(cutoff) {
			recent = append(recent, samp)
		}
	}
	if len(recent) == 0 {
		return nil
	}

	var sum float64
	max := recent[0].Value
	min := recent[0].Value
	for _, samp := range recent {
		sum += samp.Value
		if samp.Value > max {
			max = samp.Value
		}
		if samp.Value < min {
			min = samp.Value
		}
	}
	avg := sum / float64(len(recent))

	value := avg
	triggered := model.EvaluateCondition(value, rule.Threshold, rule.Condition)

	exist, err := s.store.GetAlertByRuleIDAndStatus(rule.ID, model.AlertStatusFiring)
	if err != nil && err != store.ErrNotFound {
		return err
	}

	if triggered {
		if exist != nil {
			exist.TriggerValue = value
			exist.Description = fmt.Sprintf("规则 %s 持续触发，当前值 %.4f", rule.Name, value)
			return s.store.UpdateAlert(exist)
		}
		alert := &model.Alert{
			ID:           idgen.Hex(),
			RuleID:       rule.ID,
			MetricID:     rule.MetricID,
			TriggerValue: value,
			Status:       model.AlertStatusFiring,
			Severity:     rule.Severity,
			FiredAt:      time.Now(),
			Description:  fmt.Sprintf("规则 %s 触发，当前值 %.4f", rule.Name, value),
			Version:      1,
		}
		if err := s.store.CreateAlert(alert); err != nil {
			return err
		}
		if err := s.sendNotifications(alert, rule); err != nil {
			s.log.Errorf("发送通知失败: %v", err)
		}
	} else {
		if exist != nil {
			now := time.Now()
			exist.Status = model.AlertStatusResolved
			exist.ResolvedAt = &now
			exist.Description = fmt.Sprintf("规则 %s 已恢复，当前值 %.4f", rule.Name, value)
			return s.store.UpdateAlert(exist)
		}
	}
	return nil
}

func (s *Service) sendNotifications(alert *model.Alert, rule *model.AlertRule) error {
	metric, err := s.store.GetMetric(rule.MetricID)
	if err != nil {
		metric = &model.Metric{Name: "unknown"}
	}
	content := model.BuildNotificationContent(alert, rule, metric)
	for _, cid := range rule.ChannelIDs {
		ch, err := s.store.GetChannel(cid)
		if err != nil || ch.Status != model.ChannelStatusEnabled {
			continue
		}
		n := &model.Notification{
			ID:        idgen.Hex(),
			AlertID:   alert.ID,
			ChannelID: cid,
			Status:    model.NotificationStatusPending,
			Content:   content,
			CreatedAt: time.Now(),
		}
		if err := s.store.CreateNotification(n); err != nil {
			s.log.Errorf("创建通知记录失败: %v", err)
		}
	}
	return nil
}

func (s *Service) AlertSeverityStats() ([]model.AlertSeverityStat, error) {
	all := s.store.ListAlerts()
	counts := make(map[string]int)
	for _, a := range all {
		counts[a.Severity]++
	}
	stats := make([]model.AlertSeverityStat, 0, len(counts))
	for sev, cnt := range counts {
		stats = append(stats, model.AlertSeverityStat{Severity: sev, Count: cnt})
	}
	sort.Slice(stats, func(i, j int) bool {
		return stats[i].Count > stats[j].Count
	})
	return stats, nil
}

func (s *Service) AlertMetricStats() ([]model.AlertMetricStat, error) {
	all := s.store.ListAlerts()
	counts := make(map[string]int)
	for _, a := range all {
		counts[a.MetricID]++
	}
	stats := make([]model.AlertMetricStat, 0, len(counts))
	for mid, cnt := range counts {
		name := mid
		if m, err := s.store.GetMetric(mid); err == nil {
			name = m.Name
		}
		stats = append(stats, model.AlertMetricStat{MetricID: mid, MetricName: name, Count: cnt})
	}
	sort.Slice(stats, func(i, j int) bool {
		return stats[i].Count > stats[j].Count
	})
	return stats, nil
}

func (s *Service) AlertTrend(start, end time.Time, slotMinutes int) ([]model.AlertTrendItem, error) {
	if slotMinutes <= 0 {
		slotMinutes = 60
	}
	all := s.store.ListAlerts()
	filtered := make([]*model.Alert, 0, len(all))
	for _, a := range all {
		if !start.IsZero() && a.FiredAt.Before(start) {
			continue
		}
		if !end.IsZero() && a.FiredAt.After(end) {
			continue
		}
		filtered = append(filtered, a)
	}

	slots := make(map[string]int)
	for _, a := range filtered {
		slot := truncateToSlot(a.FiredAt, slotMinutes)
		slots[slot]++
	}

	items := make([]model.AlertTrendItem, 0, len(slots))
	for slot, cnt := range slots {
		items = append(items, model.AlertTrendItem{TimeSlot: slot, Count: cnt})
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].TimeSlot < items[j].TimeSlot
	})
	return items, nil
}

func truncateToSlot(t time.Time, slotMinutes int) string {
	min := (t.Minute() / slotMinutes) * slotMinutes
	return t.Truncate(time.Hour).Add(time.Duration(min) * time.Minute).Format("2006-01-02 15:04")
}

func (s *Service) TopFiringRules(n int) ([]model.TopRuleStat, error) {
	if n <= 0 {
		n = 10
	}
	all := s.store.ListAlerts()
	counts := make(map[string]int)
	for _, a := range all {
		if a.Status == model.AlertStatusFiring {
			counts[a.RuleID]++
		}
	}
	stats := make([]model.TopRuleStat, 0, len(counts))
	for rid, cnt := range counts {
		name := rid
		if r, err := s.store.GetAlertRule(rid); err == nil {
			name = r.Name
		}
		stats = append(stats, model.TopRuleStat{RuleID: rid, RuleName: name, Count: cnt})
	}
	sort.Slice(stats, func(i, j int) bool {
		if stats[i].Count != stats[j].Count {
			return stats[i].Count > stats[j].Count
		}
		return stats[i].RuleName < stats[j].RuleName
	})
	if len(stats) > n {
		stats = stats[:n]
	}
	return stats, nil
}
