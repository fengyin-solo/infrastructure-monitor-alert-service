package service

import (
	"testing"
	"time"

	"monitoralert/internal/config"
	"monitoralert/internal/model"
	"monitoralert/internal/store"
	"monitoralert/pkg/idgen"
	"monitoralert/pkg/logger"
)

func newTestService() *Service {
	cfg := &config.Config{MaxPageSize: 100}
	log := logger.NewLevel(logger.LevelError)
	return New(store.NewMemoryStore(), log, cfg)
}

func TestService_CreateMetricAndList(t *testing.T) {
	svc := newTestService()
	m, err := svc.CreateMetric(model.Metric{Name: "cpu", Type: model.MetricTypeGauge})
	if err != nil {
		t.Fatalf("create metric: %v", err)
	}
	if m.ID == "" {
		t.Errorf("metric id empty")
	}
	got, err := svc.GetMetric(m.ID)
	if err != nil {
		t.Fatalf("get metric: %v", err)
	}
	if got.Name != "cpu" {
		t.Errorf("name mismatch")
	}
	items, total, err := svc.ListMetrics(model.MetricFilter{}, 1, 10)
	if err != nil {
		t.Fatalf("list metrics: %v", err)
	}
	if total != 1 || len(items) != 1 {
		t.Errorf("expect 1 metric, got %d", total)
	}
}

func TestService_CreateMetricValidation(t *testing.T) {
	svc := newTestService()
	_, err := svc.CreateMetric(model.Metric{Name: "", Type: model.MetricTypeGauge})
	if !model.IsValidationError(err) {
		t.Errorf("expect validation error, got %v", err)
	}
	_, err = svc.CreateMetric(model.Metric{Name: "x", Type: "unknown"})
	if !model.IsValidationError(err) {
		t.Errorf("expect validation error for type, got %v", err)
	}
}

func TestService_CreateMetricConflict(t *testing.T) {
	svc := newTestService()
	svc.CreateMetric(model.Metric{Name: "cpu", Type: model.MetricTypeGauge})
	_, err := svc.CreateMetric(model.Metric{Name: "cpu", Type: model.MetricTypeCounter})
	if err == nil {
		t.Errorf("expect conflict")
	}
}

func TestService_UpdateMetric(t *testing.T) {
	svc := newTestService()
	m, _ := svc.CreateMetric(model.Metric{Name: "cpu", Type: model.MetricTypeGauge})
	updated, err := svc.UpdateMetric(m.ID, model.Metric{Name: "cpu_v2", Type: model.MetricTypeCounter})
	if err != nil {
		t.Fatalf("update metric: %v", err)
	}
	if updated.Name != "cpu_v2" {
		t.Errorf("name not updated")
	}
	if updated.Type != model.MetricTypeCounter {
		t.Errorf("type not updated")
	}
}

func TestService_ListMetrics_Filter(t *testing.T) {
	svc := newTestService()
	svc.CreateMetric(model.Metric{Name: "cpu", Type: model.MetricTypeGauge})
	svc.CreateMetric(model.Metric{Name: "mem", Type: model.MetricTypeGauge})
	svc.CreateMetric(model.Metric{Name: "disk", Type: model.MetricTypeCounter})
	items, total, _ := svc.ListMetrics(model.MetricFilter{Type: model.MetricTypeGauge}, 1, 10)
	if total != 2 || len(items) != 2 {
		t.Errorf("expect 2 gauge metrics, got %d", total)
	}
	items, total, _ = svc.ListMetrics(model.MetricFilter{Keyword: "cpu"}, 1, 10)
	if total != 1 {
		t.Errorf("expect 1 metric for keyword cpu, got %d", total)
	}
}

func TestService_CreateSample_Validation(t *testing.T) {
	svc := newTestService()
	_, err := svc.CreateSample(model.Sample{MetricID: "", Value: 1})
	if !model.IsValidationError(err) {
		t.Errorf("expect validation error, got %v", err)
	}
	_, err = svc.CreateSample(model.Sample{MetricID: "not-exist", Value: 1})
	if !model.IsValidationError(err) {
		t.Errorf("expect validation error for missing metric, got %v", err)
	}
}

func TestService_BatchCreateSamples(t *testing.T) {
	svc := newTestService()
	m, _ := svc.CreateMetric(model.Metric{Name: "mem", Type: model.MetricTypeGauge})
	req := model.SampleBatchRequest{
		Samples: []model.Sample{
			{MetricID: m.ID, Value: 10},
			{MetricID: m.ID, Value: 20},
			{MetricID: m.ID, Value: 30},
		},
	}
	results, err := svc.BatchCreateSamples(req)
	if err != nil {
		t.Fatalf("batch create: %v", err)
	}
	if len(results) != 3 {
		t.Errorf("expect 3 samples, got %d", len(results))
	}
}

func TestService_BatchCreateSamples_Empty(t *testing.T) {
	svc := newTestService()
	_, err := svc.BatchCreateSamples(model.SampleBatchRequest{Samples: []model.Sample{}})
	if !model.IsValidationError(err) {
		t.Errorf("expect validation error for empty batch, got %v", err)
	}
}

func TestService_SampleAggregation(t *testing.T) {
	svc := newTestService()
	m, _ := svc.CreateMetric(model.Metric{Name: "disk", Type: model.MetricTypeGauge})
	now := time.Now()
	svc.store.CreateSample(&model.Sample{ID: idgen.Hex(), MetricID: m.ID, Value: 10, Timestamp: now.Add(-3 * time.Minute)})
	svc.store.CreateSample(&model.Sample{ID: idgen.Hex(), MetricID: m.ID, Value: 20, Timestamp: now.Add(-2 * time.Minute)})
	svc.store.CreateSample(&model.Sample{ID: idgen.Hex(), MetricID: m.ID, Value: 30, Timestamp: now.Add(-1 * time.Minute)})

	agg, err := svc.AggregateSamples(model.AggregateRequest{MetricID: m.ID, Func: model.AggregateSum})
	if err != nil {
		t.Fatalf("aggregate sum: %v", err)
	}
	if agg.Value != 60 {
		t.Errorf("sum expect 60, got %f", agg.Value)
	}

	agg, err = svc.AggregateSamples(model.AggregateRequest{MetricID: m.ID, Func: model.AggregateAvg})
	if err != nil {
		t.Fatalf("aggregate avg: %v", err)
	}
	if agg.Value != 20 {
		t.Errorf("avg expect 20, got %f", agg.Value)
	}

	agg, err = svc.AggregateSamples(model.AggregateRequest{MetricID: m.ID, Func: model.AggregateMax})
	if err != nil {
		t.Fatalf("aggregate max: %v", err)
	}
	if agg.Value != 30 {
		t.Errorf("max expect 30, got %f", agg.Value)
	}

	agg, err = svc.AggregateSamples(model.AggregateRequest{MetricID: m.ID, Func: model.AggregateMin})
	if err != nil {
		t.Fatalf("aggregate min: %v", err)
	}
	if agg.Value != 10 {
		t.Errorf("min expect 10, got %f", agg.Value)
	}

	agg, err = svc.AggregateSamples(model.AggregateRequest{MetricID: m.ID, Func: model.AggregateCount})
	if err != nil {
		t.Fatalf("aggregate count: %v", err)
	}
	if agg.Value != 3 {
		t.Errorf("count expect 3, got %f", agg.Value)
	}
}

func TestService_SampleAggregation_Empty(t *testing.T) {
	svc := newTestService()
	m, _ := svc.CreateMetric(model.Metric{Name: "empty", Type: model.MetricTypeGauge})
	agg, err := svc.AggregateSamples(model.AggregateRequest{MetricID: m.ID, Func: model.AggregateSum})
	if err != nil {
		t.Fatalf("aggregate empty: %v", err)
	}
	if agg.Value != 0 || agg.Count != 0 {
		t.Errorf("expect 0 for empty aggregation")
	}
}

func TestService_SampleAggregation_InvalidFunc(t *testing.T) {
	svc := newTestService()
	m, _ := svc.CreateMetric(model.Metric{Name: "x", Type: model.MetricTypeGauge})
	_, err := svc.AggregateSamples(model.AggregateRequest{MetricID: m.ID, Func: "invalid"})
	if !model.IsValidationError(err) {
		t.Errorf("expect validation error for invalid func, got %v", err)
	}
}

func TestService_ListSamples_Filter(t *testing.T) {
	svc := newTestService()
	m, _ := svc.CreateMetric(model.Metric{Name: "cpu", Type: model.MetricTypeGauge})
	now := time.Now()
	svc.store.CreateSample(&model.Sample{ID: idgen.Hex(), MetricID: m.ID, Value: 10, Timestamp: now.Add(-10 * time.Minute)})
	svc.store.CreateSample(&model.Sample{ID: idgen.Hex(), MetricID: m.ID, Value: 20, Timestamp: now.Add(-5 * time.Minute)})
	svc.store.CreateSample(&model.Sample{ID: idgen.Hex(), MetricID: m.ID, Value: 30, Timestamp: now})

	items, _, _ := svc.ListSamples(model.SampleFilter{MetricID: m.ID, StartTime: now.Add(-6 * time.Minute)}, 1, 10)
	if len(items) != 2 {
		t.Errorf("expect 2 samples, got %d", len(items))
	}
	items, _, _ = svc.ListSamples(model.SampleFilter{MetricID: m.ID, StartTime: now.Add(-11 * time.Minute), EndTime: now.Add(-1 * time.Minute)}, 1, 10)
	if len(items) != 2 {
		t.Errorf("expect 2 samples in range, got %d", len(items))
	}
}

func TestService_CreateAlertRule_WithChannel(t *testing.T) {
	svc := newTestService()
	m, _ := svc.CreateMetric(model.Metric{Name: "net", Type: model.MetricTypeGauge})
	ch, _ := svc.CreateChannel(model.Channel{Name: "webhook", Type: model.ChannelTypeWebhook, Address: "http://a"})
	_, err := svc.CreateAlertRule(model.AlertRule{MetricID: m.ID, Name: "rule1", Condition: model.RuleConditionGT, Threshold: 100, Severity: model.RuleSeverityCritical, ChannelIDs: []string{"bad-id"}})
	if !model.IsValidationError(err) {
		t.Errorf("expect validation error for bad channel, got %v", err)
	}
	r, err := svc.CreateAlertRule(model.AlertRule{MetricID: m.ID, Name: "rule1", Condition: model.RuleConditionGT, Threshold: 100, Severity: model.RuleSeverityCritical, ChannelIDs: []string{ch.ID}})
	if err != nil {
		t.Fatalf("create rule: %v", err)
	}
	if len(r.ChannelIDs) != 1 {
		t.Errorf("expect 1 channel")
	}
}

func TestService_CreateAlertRule_Validation(t *testing.T) {
	svc := newTestService()
	_, err := svc.CreateAlertRule(model.AlertRule{Name: "", Condition: model.RuleConditionGT, Threshold: 80, Severity: model.RuleSeverityCritical})
	if !model.IsValidationError(err) {
		t.Errorf("expect validation error for empty name, got %v", err)
	}
}

func TestService_ListAlertRules_Filter(t *testing.T) {
	svc := newTestService()
	m, _ := svc.CreateMetric(model.Metric{Name: "cpu", Type: model.MetricTypeGauge})
	svc.CreateAlertRule(model.AlertRule{MetricID: m.ID, Name: "rule1", Condition: model.RuleConditionGT, Threshold: 80, Severity: model.RuleSeverityCritical, Status: model.RuleStatusEnabled})
	svc.CreateAlertRule(model.AlertRule{MetricID: m.ID, Name: "rule2", Condition: model.RuleConditionLT, Threshold: 10, Severity: model.RuleSeverityWarning, Status: model.RuleStatusDisabled})

	enabled, _, _ := svc.ListAlertRules(model.AlertRuleFilter{Status: model.RuleStatusEnabled}, 1, 10)
	if len(enabled) != 1 {
		t.Errorf("expect 1 enabled rule, got %d", len(enabled))
	}
	warning, _, _ := svc.ListAlertRules(model.AlertRuleFilter{Severity: model.RuleSeverityWarning}, 1, 10)
	if len(warning) != 1 {
		t.Errorf("expect 1 warning rule, got %d", len(warning))
	}
	byMetric, _, _ := svc.ListAlertRules(model.AlertRuleFilter{MetricID: m.ID}, 1, 10)
	if len(byMetric) != 2 {
		t.Errorf("expect 2 rules by metric, got %d", len(byMetric))
	}
}

func TestService_UpdateAlertRule(t *testing.T) {
	svc := newTestService()
	m, _ := svc.CreateMetric(model.Metric{Name: "cpu", Type: model.MetricTypeGauge})
	r, _ := svc.CreateAlertRule(model.AlertRule{MetricID: m.ID, Name: "cpu_high", Condition: model.RuleConditionGT, Threshold: 80, Severity: model.RuleSeverityCritical, Status: model.RuleStatusEnabled})
	updated, err := svc.UpdateAlertRule(r.ID, model.AlertRule{Name: "cpu_high_v2", Threshold: 90, Status: model.RuleStatusDisabled})
	if err != nil {
		t.Fatalf("update rule: %v", err)
	}
	if updated.Name != "cpu_high_v2" {
		t.Errorf("name mismatch")
	}
	if updated.Threshold != 90 {
		t.Errorf("threshold mismatch")
	}
	if updated.Status != model.RuleStatusDisabled {
		t.Errorf("status mismatch")
	}
}

func TestService_AlertStateMachine(t *testing.T) {
	svc := newTestService()
	m, _ := svc.CreateMetric(model.Metric{Name: "load", Type: model.MetricTypeGauge})
	r, _ := svc.CreateAlertRule(model.AlertRule{MetricID: m.ID, Name: "high_load", Condition: model.RuleConditionGT, Threshold: 50, Severity: model.RuleSeverityWarning})
	a, _ := svc.CreateAlert(model.Alert{RuleID: r.ID, MetricID: m.ID, TriggerValue: 60, Status: model.AlertStatusFiring, Severity: model.AlertSeverityWarning})

	updated, err := svc.UpdateAlert(a.ID, model.Alert{Status: model.AlertStatusResolved})
	if err != nil {
		t.Fatalf("resolve alert: %v", err)
	}
	if updated.Status != model.AlertStatusResolved {
		t.Errorf("expect resolved, got %s", updated.Status)
	}
	if updated.ResolvedAt == nil {
		t.Errorf("resolved_at nil")
	}

	reFired, err := svc.UpdateAlert(a.ID, model.Alert{Status: model.AlertStatusFiring})
	if err != nil {
		t.Fatalf("re-fire alert: %v", err)
	}
	if reFired.Status != model.AlertStatusFiring {
		t.Errorf("expect firing after re-fire, got %s", reFired.Status)
	}
}

func TestService_ListAlerts_Filter(t *testing.T) {
	svc := newTestService()
	m, _ := svc.CreateMetric(model.Metric{Name: "cpu", Type: model.MetricTypeGauge})
	r, _ := svc.CreateAlertRule(model.AlertRule{MetricID: m.ID, Name: "cpu_high", Condition: model.RuleConditionGT, Threshold: 80, Duration: 0, Severity: model.RuleSeverityCritical, Status: model.RuleStatusEnabled})
	now := time.Now()
	svc.store.CreateAlert(&model.Alert{ID: idgen.Hex(), RuleID: r.ID, MetricID: m.ID, TriggerValue: 90, Status: model.AlertStatusFiring, Severity: model.AlertSeverityCritical, FiredAt: now})
	svc.store.CreateAlert(&model.Alert{ID: idgen.Hex(), RuleID: r.ID, MetricID: m.ID, TriggerValue: 85, Status: model.AlertStatusResolved, Severity: model.AlertSeverityWarning, FiredAt: now.Add(time.Second)})

	firing, _, _ := svc.ListAlerts(model.AlertFilter{Status: model.AlertStatusFiring}, 1, 10)
	if len(firing) != 1 {
		t.Errorf("expect 1 firing alert, got %d", len(firing))
	}
	critical, _, _ := svc.ListAlerts(model.AlertFilter{Severity: model.AlertSeverityCritical}, 1, 10)
	if len(critical) != 1 {
		t.Errorf("expect 1 critical alert, got %d", len(critical))
	}
	byRule, _, _ := svc.ListAlerts(model.AlertFilter{RuleID: r.ID}, 1, 10)
	if len(byRule) != 2 {
		t.Errorf("expect 2 alerts by rule, got %d", len(byRule))
	}
}

func TestService_EvaluateRule_Trigger(t *testing.T) {
	svc := newTestService()
	m, _ := svc.CreateMetric(model.Metric{Name: "cpu", Type: model.MetricTypeGauge})
	ch, _ := svc.CreateChannel(model.Channel{Name: "email", Type: model.ChannelTypeEmail, Address: "a@b.com"})
	r, _ := svc.CreateAlertRule(model.AlertRule{MetricID: m.ID, Name: "cpu_high", Condition: model.RuleConditionGT, Threshold: 80, Duration: 0, Severity: model.RuleSeverityCritical, Status: model.RuleStatusEnabled, ChannelIDs: []string{ch.ID}})

	now := time.Now()
	svc.store.CreateSample(&model.Sample{ID: idgen.Hex(), MetricID: m.ID, Value: 90, Timestamp: now})

	if err := svc.EvaluateRules(); err != nil {
		t.Fatalf("evaluate: %v", err)
	}

	alerts, _, _ := svc.ListAlerts(model.AlertFilter{RuleID: r.ID}, 1, 10)
	if len(alerts) != 1 {
		t.Fatalf("expect 1 alert, got %d", len(alerts))
	}
	if alerts[0].Status != model.AlertStatusFiring {
		t.Errorf("expect firing, got %s", alerts[0].Status)
	}

	notes, _, _ := svc.ListNotifications(model.NotificationFilter{AlertID: alerts[0].ID}, 1, 10)
	if len(notes) != 1 {
		t.Errorf("expect 1 notification, got %d", len(notes))
	}
}

func TestService_EvaluateRule_Dedup(t *testing.T) {
	svc := newTestService()
	m, _ := svc.CreateMetric(model.Metric{Name: "cpu", Type: model.MetricTypeGauge})
	r, _ := svc.CreateAlertRule(model.AlertRule{MetricID: m.ID, Name: "cpu_high", Condition: model.RuleConditionGT, Threshold: 80, Duration: 0, Severity: model.RuleSeverityCritical, Status: model.RuleStatusEnabled})

	now := time.Now()
	svc.store.CreateSample(&model.Sample{ID: idgen.Hex(), MetricID: m.ID, Value: 90, Timestamp: now})
	svc.EvaluateRules()
	svc.store.CreateSample(&model.Sample{ID: idgen.Hex(), MetricID: m.ID, Value: 95, Timestamp: now.Add(time.Second)})
	svc.EvaluateRules()

	alerts, _, _ := svc.ListAlerts(model.AlertFilter{RuleID: r.ID}, 1, 10)
	if len(alerts) != 1 {
		t.Errorf("expect 1 alert (dedup), got %d", len(alerts))
	}
	expectedValue := (90.0 + 95.0) / 2.0
	if alerts[0].TriggerValue != expectedValue {
		t.Errorf("expect trigger value updated to %f, got %f", expectedValue, alerts[0].TriggerValue)
	}
}

func TestService_EvaluateRule_Resolve(t *testing.T) {
	svc := newTestService()
	m, _ := svc.CreateMetric(model.Metric{Name: "cpu", Type: model.MetricTypeGauge})
	r, _ := svc.CreateAlertRule(model.AlertRule{MetricID: m.ID, Name: "cpu_high", Condition: model.RuleConditionGT, Threshold: 80, Duration: 0, Severity: model.RuleSeverityCritical, Status: model.RuleStatusEnabled})

	now := time.Now()
	svc.store.CreateSample(&model.Sample{ID: idgen.Hex(), MetricID: m.ID, Value: 90, Timestamp: now})
	svc.EvaluateRules()

	svc.store.CreateSample(&model.Sample{ID: idgen.Hex(), MetricID: m.ID, Value: 70, Timestamp: now.Add(time.Second)})
	svc.EvaluateRules()

	alerts, _, _ := svc.ListAlerts(model.AlertFilter{RuleID: r.ID}, 1, 10)
	if len(alerts) != 1 {
		t.Fatalf("expect 1 alert, got %d", len(alerts))
	}
	if alerts[0].Status != model.AlertStatusResolved {
		t.Errorf("expect resolved, got %s", alerts[0].Status)
	}
}

func TestService_EvaluateRule_ReFire(t *testing.T) {
	svc := newTestService()
	m, _ := svc.CreateMetric(model.Metric{Name: "cpu", Type: model.MetricTypeGauge})
	r, _ := svc.CreateAlertRule(model.AlertRule{MetricID: m.ID, Name: "cpu_high", Condition: model.RuleConditionGT, Threshold: 80, Duration: 0, Severity: model.RuleSeverityCritical, Status: model.RuleStatusEnabled})

	now := time.Now()
	svc.store.CreateSample(&model.Sample{ID: idgen.Hex(), MetricID: m.ID, Value: 90, Timestamp: now})
	svc.EvaluateRules()
	svc.store.CreateSample(&model.Sample{ID: idgen.Hex(), MetricID: m.ID, Value: 70, Timestamp: now.Add(time.Second)})
	svc.EvaluateRules()
	svc.store.CreateSample(&model.Sample{ID: idgen.Hex(), MetricID: m.ID, Value: 95, Timestamp: now.Add(2 * time.Second)})
	svc.EvaluateRules()

	alerts, _, _ := svc.ListAlerts(model.AlertFilter{RuleID: r.ID}, 1, 10)
	if len(alerts) != 2 {
		t.Errorf("expect 2 alerts (resolved + re-fire), got %d", len(alerts))
	}
}

func TestService_EvaluateRule_Disabled(t *testing.T) {
	svc := newTestService()
	m, _ := svc.CreateMetric(model.Metric{Name: "cpu", Type: model.MetricTypeGauge})
	r, _ := svc.CreateAlertRule(model.AlertRule{MetricID: m.ID, Name: "cpu_high", Condition: model.RuleConditionGT, Threshold: 80, Duration: 0, Severity: model.RuleSeverityCritical, Status: model.RuleStatusDisabled})
	svc.store.CreateSample(&model.Sample{ID: idgen.Hex(), MetricID: m.ID, Value: 90, Timestamp: time.Now()})
	svc.EvaluateRules()
	alerts, _, _ := svc.ListAlerts(model.AlertFilter{RuleID: r.ID}, 1, 10)
	if len(alerts) != 0 {
		t.Errorf("expect 0 alert for disabled rule, got %d", len(alerts))
	}
}

func TestService_EvaluateRule_NoSample(t *testing.T) {
	svc := newTestService()
	m, _ := svc.CreateMetric(model.Metric{Name: "cpu", Type: model.MetricTypeGauge})
	r, _ := svc.CreateAlertRule(model.AlertRule{MetricID: m.ID, Name: "cpu_high", Condition: model.RuleConditionGT, Threshold: 80, Duration: 0, Severity: model.RuleSeverityCritical, Status: model.RuleStatusEnabled})
	svc.EvaluateRules()
	alerts, _, _ := svc.ListAlerts(model.AlertFilter{RuleID: r.ID}, 1, 10)
	if len(alerts) != 0 {
		t.Errorf("expect 0 alert when no samples, got %d", len(alerts))
	}
}

func TestService_AlertSeverityStats(t *testing.T) {
	svc := newTestService()
	m, _ := svc.CreateMetric(model.Metric{Name: "cpu", Type: model.MetricTypeGauge})
	r, _ := svc.CreateAlertRule(model.AlertRule{MetricID: m.ID, Name: "cpu_high", Condition: model.RuleConditionGT, Threshold: 80, Duration: 0, Severity: model.RuleSeverityCritical, Status: model.RuleStatusEnabled})
	now := time.Now()
	svc.store.CreateAlert(&model.Alert{ID: idgen.Hex(), RuleID: r.ID, MetricID: m.ID, TriggerValue: 90, Status: model.AlertStatusFiring, Severity: model.AlertSeverityCritical, FiredAt: now})
	svc.store.CreateAlert(&model.Alert{ID: idgen.Hex(), RuleID: r.ID, MetricID: m.ID, TriggerValue: 85, Status: model.AlertStatusResolved, Severity: model.AlertSeverityWarning, FiredAt: now})
	svc.store.CreateAlert(&model.Alert{ID: idgen.Hex(), RuleID: r.ID, MetricID: m.ID, TriggerValue: 70, Status: model.AlertStatusFiring, Severity: model.AlertSeverityInfo, FiredAt: now})

	stats, err := svc.AlertSeverityStats()
	if err != nil {
		t.Fatalf("severity stats: %v", err)
	}
	if len(stats) != 3 {
		t.Errorf("expect 3 severity stats, got %d", len(stats))
	}
}

func TestService_AlertMetricStats(t *testing.T) {
	svc := newTestService()
	m, _ := svc.CreateMetric(model.Metric{Name: "cpu", Type: model.MetricTypeGauge})
	r, _ := svc.CreateAlertRule(model.AlertRule{MetricID: m.ID, Name: "cpu_high", Condition: model.RuleConditionGT, Threshold: 80, Duration: 0, Severity: model.RuleSeverityCritical, Status: model.RuleStatusEnabled})
	now := time.Now()
	svc.store.CreateAlert(&model.Alert{ID: idgen.Hex(), RuleID: r.ID, MetricID: m.ID, TriggerValue: 90, Status: model.AlertStatusFiring, Severity: model.AlertSeverityCritical, FiredAt: now})

	stats, err := svc.AlertMetricStats()
	if err != nil {
		t.Fatalf("metric stats: %v", err)
	}
	if len(stats) != 1 {
		t.Errorf("expect 1 metric stat, got %d", len(stats))
	}
	if stats[0].MetricName != "cpu" {
		t.Errorf("expect metric name cpu, got %s", stats[0].MetricName)
	}
}

func TestService_AlertTrend(t *testing.T) {
	svc := newTestService()
	m, _ := svc.CreateMetric(model.Metric{Name: "cpu", Type: model.MetricTypeGauge})
	r, _ := svc.CreateAlertRule(model.AlertRule{MetricID: m.ID, Name: "cpu_high", Condition: model.RuleConditionGT, Threshold: 80, Duration: 0, Severity: model.RuleSeverityCritical, Status: model.RuleStatusEnabled})
	now := time.Now()
	svc.store.CreateAlert(&model.Alert{ID: idgen.Hex(), RuleID: r.ID, MetricID: m.ID, TriggerValue: 90, Status: model.AlertStatusFiring, Severity: model.AlertSeverityCritical, FiredAt: now.Add(-2 * time.Hour)})
	svc.store.CreateAlert(&model.Alert{ID: idgen.Hex(), RuleID: r.ID, MetricID: m.ID, TriggerValue: 95, Status: model.AlertStatusFiring, Severity: model.AlertSeverityCritical, FiredAt: now.Add(-1 * time.Hour)})

	trend, err := svc.AlertTrend(now.Add(-3*time.Hour), now, 60)
	if err != nil {
		t.Fatalf("trend: %v", err)
	}
	if len(trend) < 1 {
		t.Errorf("expect at least 1 trend item, got %d", len(trend))
	}
}

func TestService_TopFiringRules(t *testing.T) {
	svc := newTestService()
	m, _ := svc.CreateMetric(model.Metric{Name: "cpu", Type: model.MetricTypeGauge})
	r1, _ := svc.CreateAlertRule(model.AlertRule{MetricID: m.ID, Name: "cpu_high", Condition: model.RuleConditionGT, Threshold: 80, Duration: 0, Severity: model.RuleSeverityCritical, Status: model.RuleStatusEnabled})
	r2, _ := svc.CreateAlertRule(model.AlertRule{MetricID: m.ID, Name: "cpu_low", Condition: model.RuleConditionLT, Threshold: 10, Duration: 0, Severity: model.RuleSeverityWarning, Status: model.RuleStatusEnabled})
	now := time.Now()
	svc.store.CreateAlert(&model.Alert{ID: idgen.Hex(), RuleID: r1.ID, MetricID: m.ID, TriggerValue: 90, Status: model.AlertStatusFiring, Severity: model.AlertSeverityCritical, FiredAt: now})
	svc.store.CreateAlert(&model.Alert{ID: idgen.Hex(), RuleID: r1.ID, MetricID: m.ID, TriggerValue: 95, Status: model.AlertStatusFiring, Severity: model.AlertSeverityCritical, FiredAt: now.Add(time.Second)})
	svc.store.CreateAlert(&model.Alert{ID: idgen.Hex(), RuleID: r2.ID, MetricID: m.ID, TriggerValue: 5, Status: model.AlertStatusFiring, Severity: model.AlertSeverityWarning, FiredAt: now})

	top, err := svc.TopFiringRules(10)
	if err != nil {
		t.Fatalf("top rules: %v", err)
	}
	if len(top) != 2 {
		t.Errorf("expect 2 rules, got %d", len(top))
	}
	if top[0].RuleName != "cpu_high" {
		t.Errorf("expect top rule cpu_high, got %s", top[0].RuleName)
	}
	if top[0].Count != 2 {
		t.Errorf("expect count 2, got %d", top[0].Count)
	}
}

func TestService_CreateChannel(t *testing.T) {
	svc := newTestService()
	c, err := svc.CreateChannel(model.Channel{Name: "webhook", Type: model.ChannelTypeWebhook, Address: "http://x"})
	if err != nil {
		t.Fatalf("create channel: %v", err)
	}
	if c.Status != model.ChannelStatusEnabled {
		t.Errorf("expect default enabled, got %s", c.Status)
	}
	_, err = svc.CreateChannel(model.Channel{Name: "webhook", Type: model.ChannelTypeEmail, Address: "a@b.com"})
	if err == nil {
		t.Errorf("expect conflict for duplicate name")
	}
}

func TestService_ListChannels_Filter(t *testing.T) {
	svc := newTestService()
	svc.CreateChannel(model.Channel{Name: "email_ch", Type: model.ChannelTypeEmail, Address: "a@b.com", Status: model.ChannelStatusEnabled})
	svc.CreateChannel(model.Channel{Name: "webhook_ch", Type: model.ChannelTypeWebhook, Address: "http://x", Status: model.ChannelStatusDisabled})
	email, _, _ := svc.ListChannels(model.ChannelFilter{Type: model.ChannelTypeEmail}, 1, 10)
	if len(email) != 1 {
		t.Errorf("expect 1 email channel, got %d", len(email))
	}
	disabled, _, _ := svc.ListChannels(model.ChannelFilter{Status: model.ChannelStatusDisabled}, 1, 10)
	if len(disabled) != 1 {
		t.Errorf("expect 1 disabled channel, got %d", len(disabled))
	}
}

func TestService_CreateNotification(t *testing.T) {
	svc := newTestService()
	m, _ := svc.CreateMetric(model.Metric{Name: "cpu", Type: model.MetricTypeGauge})
	r, _ := svc.CreateAlertRule(model.AlertRule{MetricID: m.ID, Name: "cpu_high", Condition: model.RuleConditionGT, Threshold: 80, Severity: model.RuleSeverityCritical, Status: model.RuleStatusEnabled})
	a, _ := svc.CreateAlert(model.Alert{RuleID: r.ID, MetricID: m.ID, TriggerValue: 90, Status: model.AlertStatusFiring, Severity: model.AlertSeverityCritical})
	ch, _ := svc.CreateChannel(model.Channel{Name: "email", Type: model.ChannelTypeEmail, Address: "a@b.com"})

	n, err := svc.CreateNotification(model.Notification{AlertID: a.ID, ChannelID: ch.ID})
	if err != nil {
		t.Fatalf("create notification: %v", err)
	}
	if n.Status != model.NotificationStatusPending {
		t.Errorf("expect pending, got %s", n.Status)
	}
	updated, _ := svc.UpdateNotificationStatus(n.ID, model.NotificationStatusSent)
	if updated.Status != model.NotificationStatusSent {
		t.Errorf("expect sent, got %s", updated.Status)
	}
	if updated.SentAt == nil {
		t.Errorf("sent_at nil")
	}
	failed, _ := svc.UpdateNotificationStatus(n.ID, model.NotificationStatusFailed)
	if failed.Status != model.NotificationStatusFailed {
		t.Errorf("expect failed, got %s", failed.Status)
	}
}

func TestService_CreateNotification_Validation(t *testing.T) {
	svc := newTestService()
	_, err := svc.CreateNotification(model.Notification{AlertID: "bad", ChannelID: "bad"})
	if !model.IsValidationError(err) {
		t.Errorf("expect validation error for missing alert/channel, got %v", err)
	}
}

func TestService_Pagination(t *testing.T) {
	svc := newTestService()
	for i := 0; i < 25; i++ {
		svc.CreateMetric(model.Metric{Name: "metric_" + string(rune('a'+i)), Type: model.MetricTypeGauge})
	}
	page1, total, _ := svc.ListMetrics(model.MetricFilter{}, 1, 10)
	if len(page1) != 10 {
		t.Errorf("expect 10 items on page 1, got %d", len(page1))
	}
	if total != 25 {
		t.Errorf("expect total 25, got %d", total)
	}
	page3, _, _ := svc.ListMetrics(model.MetricFilter{}, 3, 10)
	if len(page3) != 5 {
		t.Errorf("expect 5 items on page 3, got %d", len(page3))
	}
}
