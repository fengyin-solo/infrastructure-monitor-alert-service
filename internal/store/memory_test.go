package store

import (
	"testing"

	"monitoralert/internal/model"
	"monitoralert/pkg/idgen"
)

func TestMemoryStore_Metric(t *testing.T) {
	s := NewMemoryStore()
	m := &model.Metric{ID: idgen.Hex(), Name: "cpu_usage", Type: model.MetricTypeGauge, Unit: "%", Description: "CPU usage"}

	if err := s.CreateMetric(m); err != nil {
		t.Fatalf("create metric: %v", err)
	}
	got, err := s.GetMetric(m.ID)
	if err != nil {
		t.Fatalf("get metric: %v", err)
	}
	if got.Name != m.Name {
		t.Errorf("name mismatch, want %s got %s", m.Name, got.Name)
	}
	if got.Type != m.Type {
		t.Errorf("type mismatch")
	}

	_, err = s.GetMetric("not-exist")
	if err != ErrNotFound {
		t.Errorf("expect ErrNotFound, got %v", err)
	}

	if err := s.CreateMetric(&model.Metric{ID: idgen.Hex(), Name: "cpu_usage", Type: model.MetricTypeCounter}); err != ErrConflict {
		t.Errorf("expect ErrConflict, got %v", err)
	}

	m.Name = "cpu_usage_updated"
	if err := s.UpdateMetric(m); err != nil {
		t.Fatalf("update metric: %v", err)
	}
	updated, _ := s.GetMetric(m.ID)
	if updated.Name != "cpu_usage_updated" {
		t.Errorf("update failed")
	}

	if err := s.DeleteMetric(m.ID); err != nil {
		t.Fatalf("delete metric: %v", err)
	}
	if _, err := s.GetMetric(m.ID); err != ErrNotFound {
		t.Errorf("expect ErrNotFound after delete, got %v", err)
	}
	if err := s.DeleteMetric(m.ID); err != ErrNotFound {
		t.Errorf("expect ErrNotFound deleting non-existent, got %v", err)
	}
}

func TestMemoryStore_GetMetricByName(t *testing.T) {
	s := NewMemoryStore()
	m := &model.Metric{ID: idgen.Hex(), Name: "mem_usage", Type: model.MetricTypeGauge}
	s.CreateMetric(m)
	got, err := s.GetMetricByName("mem_usage")
	if err != nil {
		t.Fatalf("get by name: %v", err)
	}
	if got.ID != m.ID {
		t.Errorf("id mismatch")
	}
	_, err = s.GetMetricByName("not_exist")
	if err != ErrNotFound {
		t.Errorf("expect ErrNotFound, got %v", err)
	}
}

func TestMemoryStore_ListMetrics(t *testing.T) {
	s := NewMemoryStore()
	s.CreateMetric(&model.Metric{ID: idgen.Hex(), Name: "m1", Type: model.MetricTypeGauge})
	s.CreateMetric(&model.Metric{ID: idgen.Hex(), Name: "m2", Type: model.MetricTypeCounter})
	s.CreateMetric(&model.Metric{ID: idgen.Hex(), Name: "m3", Type: model.MetricTypeHistogram})
	list := s.ListMetrics()
	if len(list) != 3 {
		t.Errorf("expect 3 metrics, got %d", len(list))
	}
}

func TestMemoryStore_UpdateMetricConflict(t *testing.T) {
	s := NewMemoryStore()
	m1 := &model.Metric{ID: idgen.Hex(), Name: "cpu", Type: model.MetricTypeGauge}
	m2 := &model.Metric{ID: idgen.Hex(), Name: "mem", Type: model.MetricTypeGauge}
	s.CreateMetric(m1)
	s.CreateMetric(m2)
	m2.Name = "cpu"
	if err := s.UpdateMetric(m2); err != ErrConflict {
		t.Errorf("expect ErrConflict, got %v", err)
	}
}

func TestMemoryStore_Sample(t *testing.T) {
	s := NewMemoryStore()
	samp := &model.Sample{ID: idgen.Hex(), MetricID: "m1", Value: 10.5, Labels: map[string]string{"host": "a"}}
	if err := s.CreateSample(samp); err != nil {
		t.Fatalf("create sample: %v", err)
	}
	got, err := s.GetSample(samp.ID)
	if err != nil {
		t.Fatalf("get sample: %v", err)
	}
	if got.Value != samp.Value {
		t.Errorf("value mismatch")
	}
	if got.Labels["host"] != "a" {
		t.Errorf("label mismatch")
	}

	list := s.ListSamplesByMetricID("m1")
	if len(list) != 1 {
		t.Errorf("expect 1 sample, got %d", len(list))
	}
	all := s.ListSamples()
	if len(all) != 1 {
		t.Errorf("expect 1 sample in list, got %d", len(all))
	}

	if err := s.DeleteSample(samp.ID); err != nil {
		t.Fatalf("delete sample: %v", err)
	}
	_, err = s.GetSample(samp.ID)
	if err != ErrNotFound {
		t.Errorf("expect ErrNotFound after delete, got %v", err)
	}
}

func TestMemoryStore_DeleteSamplesByMetricID(t *testing.T) {
	s := NewMemoryStore()
	s.CreateSample(&model.Sample{ID: idgen.Hex(), MetricID: "m1", Value: 1})
	s.CreateSample(&model.Sample{ID: idgen.Hex(), MetricID: "m1", Value: 2})
	s.CreateSample(&model.Sample{ID: idgen.Hex(), MetricID: "m2", Value: 3})
	if err := s.DeleteSamplesByMetricID("m1"); err != nil {
		t.Fatalf("delete by metric id: %v", err)
	}
	if len(s.ListSamplesByMetricID("m1")) != 0 {
		t.Errorf("expect 0 samples for m1")
	}
	if len(s.ListSamplesByMetricID("m2")) != 1 {
		t.Errorf("expect 1 sample for m2")
	}
}

func TestMemoryStore_AlertRule(t *testing.T) {
	s := NewMemoryStore()
	r := &model.AlertRule{ID: idgen.Hex(), MetricID: "m1", Name: "high_cpu", Condition: model.RuleConditionGT, Threshold: 80, Severity: model.RuleSeverityWarning, Status: model.RuleStatusEnabled}
	if err := s.CreateAlertRule(r); err != nil {
		t.Fatalf("create rule: %v", err)
	}
	got, err := s.GetAlertRule(r.ID)
	if err != nil {
		t.Fatalf("get rule: %v", err)
	}
	if got.Name != r.Name {
		t.Errorf("name mismatch")
	}
	if got.Threshold != r.Threshold {
		t.Errorf("threshold mismatch")
	}

	if err := s.CreateAlertRule(&model.AlertRule{ID: idgen.Hex(), MetricID: "m1", Name: "high_cpu", Condition: model.RuleConditionGT, Threshold: 90, Severity: model.RuleSeverityCritical}); err != ErrConflict {
		t.Errorf("expect ErrConflict, got %v", err)
	}

	r.Threshold = 85
	if err := s.UpdateAlertRule(r); err != nil {
		t.Fatalf("update rule: %v", err)
	}
	updated, _ := s.GetAlertRule(r.ID)
	if updated.Threshold != 85 {
		t.Errorf("threshold not updated")
	}

	if err := s.DeleteAlertRule(r.ID); err != nil {
		t.Fatalf("delete rule: %v", err)
	}
	if _, err := s.GetAlertRule(r.ID); err != ErrNotFound {
		t.Errorf("expect ErrNotFound after delete, got %v", err)
	}
}

func TestMemoryStore_AlertRuleUpdateConflict(t *testing.T) {
	s := NewMemoryStore()
	r1 := &model.AlertRule{ID: idgen.Hex(), MetricID: "m1", Name: "rule1", Condition: model.RuleConditionGT, Threshold: 80, Severity: model.RuleSeverityWarning}
	r2 := &model.AlertRule{ID: idgen.Hex(), MetricID: "m1", Name: "rule2", Condition: model.RuleConditionGT, Threshold: 90, Severity: model.RuleSeverityCritical}
	s.CreateAlertRule(r1)
	s.CreateAlertRule(r2)
	r2.Name = "rule1"
	if err := s.UpdateAlertRule(r2); err != ErrConflict {
		t.Errorf("expect ErrConflict, got %v", err)
	}
}

func TestMemoryStore_Alert(t *testing.T) {
	s := NewMemoryStore()
	a := &model.Alert{ID: idgen.Hex(), RuleID: "r1", MetricID: "m1", TriggerValue: 85, Status: model.AlertStatusFiring, Severity: model.AlertSeverityWarning}
	if err := s.CreateAlert(a); err != nil {
		t.Fatalf("create alert: %v", err)
	}
	got, err := s.GetAlert(a.ID)
	if err != nil {
		t.Fatalf("get alert: %v", err)
	}
	if got.Status != a.Status {
		t.Errorf("status mismatch")
	}

	exist, err := s.GetAlertByRuleIDAndStatus("r1", model.AlertStatusFiring)
	if err != nil {
		t.Fatalf("get alert by rule: %v", err)
	}
	if exist.ID != a.ID {
		t.Errorf("alert id mismatch")
	}

	_, err = s.GetAlertByRuleIDAndStatus("r1", model.AlertStatusResolved)
	if err != ErrNotFound {
		t.Errorf("expect ErrNotFound, got %v", err)
	}

	a.Status = model.AlertStatusResolved
	if err := s.UpdateAlert(a); err != nil {
		t.Fatalf("update alert: %v", err)
	}
	updated, _ := s.GetAlert(a.ID)
	if updated.Status != model.AlertStatusResolved {
		t.Errorf("status not updated")
	}

	if err := s.DeleteAlert(a.ID); err != nil {
		t.Fatalf("delete alert: %v", err)
	}
	if _, err := s.GetAlert(a.ID); err != ErrNotFound {
		t.Errorf("expect ErrNotFound after delete, got %v", err)
	}
}

func TestMemoryStore_Channel(t *testing.T) {
	s := NewMemoryStore()
	c := &model.Channel{ID: idgen.Hex(), Name: "email_ch", Type: model.ChannelTypeEmail, Address: "a@b.com", Status: model.ChannelStatusEnabled}
	if err := s.CreateChannel(c); err != nil {
		t.Fatalf("create channel: %v", err)
	}
	got, err := s.GetChannel(c.ID)
	if err != nil {
		t.Fatalf("get channel: %v", err)
	}
	if got.Name != c.Name {
		t.Errorf("name mismatch")
	}

	if err := s.CreateChannel(&model.Channel{ID: idgen.Hex(), Name: "email_ch", Type: model.ChannelTypeWebhook, Address: "http://x"}); err != ErrConflict {
		t.Errorf("expect ErrConflict, got %v", err)
	}

	c.Address = "b@c.com"
	if err := s.UpdateChannel(c); err != nil {
		t.Fatalf("update channel: %v", err)
	}
	updated, _ := s.GetChannel(c.ID)
	if updated.Address != "b@c.com" {
		t.Errorf("address not updated")
	}

	if err := s.DeleteChannel(c.ID); err != nil {
		t.Fatalf("delete channel: %v", err)
	}
}

func TestMemoryStore_ChannelUpdateConflict(t *testing.T) {
	s := NewMemoryStore()
	c1 := &model.Channel{ID: idgen.Hex(), Name: "ch1", Type: model.ChannelTypeEmail, Address: "a@b.com"}
	c2 := &model.Channel{ID: idgen.Hex(), Name: "ch2", Type: model.ChannelTypeEmail, Address: "b@c.com"}
	s.CreateChannel(c1)
	s.CreateChannel(c2)
	c2.Name = "ch1"
	if err := s.UpdateChannel(c2); err != ErrConflict {
		t.Errorf("expect ErrConflict, got %v", err)
	}
}

func TestMemoryStore_Notification(t *testing.T) {
	s := NewMemoryStore()
	n := &model.Notification{ID: idgen.Hex(), AlertID: "a1", ChannelID: "c1", Status: model.NotificationStatusPending, Content: "alert"}
	if err := s.CreateNotification(n); err != nil {
		t.Fatalf("create notification: %v", err)
	}
	got, err := s.GetNotification(n.ID)
	if err != nil {
		t.Fatalf("get notification: %v", err)
	}
	if got.Status != n.Status {
		t.Errorf("status mismatch")
	}

	n.Status = model.NotificationStatusSent
	if err := s.UpdateNotification(n); err != nil {
		t.Fatalf("update notification: %v", err)
	}
	updated, _ := s.GetNotification(n.ID)
	if updated.Status != model.NotificationStatusSent {
		t.Errorf("status not updated")
	}

	if err := s.DeleteNotification(n.ID); err != nil {
		t.Fatalf("delete notification: %v", err)
	}
	if _, err := s.GetNotification(n.ID); err != ErrNotFound {
		t.Errorf("expect ErrNotFound after delete, got %v", err)
	}
}

func TestMemoryStore_ConcurrentAccess(t *testing.T) {
	s := NewMemoryStore()
	for i := 0; i < 100; i++ {
		m := &model.Metric{ID: idgen.Hex(), Name: "metric_" + idgen.Hex(), Type: model.MetricTypeGauge}
		s.CreateMetric(m)
	}
	if len(s.ListMetrics()) != 100 {
		t.Errorf("expect 100 metrics, got %d", len(s.ListMetrics()))
	}
}
