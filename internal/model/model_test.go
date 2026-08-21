package model

import (
	"errors"
	"testing"
	"time"
)

func TestMetric_Validate(t *testing.T) {
	m := &Metric{Name: "cpu", Type: MetricTypeGauge}
	if err := m.Validate(); err != nil {
		t.Errorf("valid metric should not error: %v", err)
	}
}

func TestMetric_Validate_EmptyName(t *testing.T) {
	m := &Metric{Type: MetricTypeGauge}
	if err := m.Validate(); err == nil {
		t.Errorf("expect error for empty name")
	}
}

func TestMetric_Validate_InvalidType(t *testing.T) {
	m := &Metric{Name: "cpu", Type: "invalid"}
	if err := m.Validate(); err == nil {
		t.Errorf("expect error for invalid type")
	}
}

func TestMetric_Validate_DefaultType(t *testing.T) {
	m := &Metric{Name: "cpu", Type: ""}
	if err := m.Validate(); err == nil {
		t.Errorf("expect error for empty type")
	}
}

func TestMetric_LabelKeys(t *testing.T) {
	m := &Metric{Labels: map[string]string{"a": "1", "b": "2"}}
	keys := m.LabelKeys()
	if len(keys) != 2 {
		t.Errorf("expect 2 keys, got %d", len(keys))
	}
}

func TestMetricFilter_Match(t *testing.T) {
	m := &Metric{Name: "cpu", Type: MetricTypeGauge, Description: "CPU usage"}
	f := MetricFilter{Name: "cpu"}
	if !f.Match(m) {
		t.Errorf("should match by name")
	}
	f = MetricFilter{Type: MetricTypeCounter}
	if f.Match(m) {
		t.Errorf("should not match by wrong type")
	}
	f = MetricFilter{Keyword: "CPU"}
	if !f.Match(m) {
		t.Errorf("should match by keyword")
	}
	f = MetricFilter{Keyword: "memory"}
	if f.Match(m) {
		t.Errorf("should not match by wrong keyword")
	}
}

func TestSample_Validate(t *testing.T) {
	s := &Sample{MetricID: "m1", Value: 10}
	if err := s.Validate(); err != nil {
		t.Errorf("valid sample should not error: %v", err)
	}
}

func TestSample_Validate_EmptyMetricID(t *testing.T) {
	s := &Sample{Value: 10}
	if err := s.Validate(); err == nil {
		t.Errorf("expect error for empty metric_id")
	}
}

func TestSampleFilter_Match(t *testing.T) {
	now := time.Now()
	s := &Sample{MetricID: "m1", Timestamp: now, Labels: map[string]string{"host": "a"}}
	f := SampleFilter{MetricID: "m1"}
	if !f.Match(s) {
		t.Errorf("should match by metric_id")
	}
	f = SampleFilter{StartTime: now.Add(time.Hour)}
	if f.Match(s) {
		t.Errorf("should not match by future start time")
	}
	f = SampleFilter{EndTime: now.Add(-time.Hour)}
	if f.Match(s) {
		t.Errorf("should not match by past end time")
	}
	f = SampleFilter{LabelKey: "host", LabelValue: "a"}
	if !f.Match(s) {
		t.Errorf("should match by label")
	}
	f = SampleFilter{LabelKey: "host", LabelValue: "b"}
	if f.Match(s) {
		t.Errorf("should not match by wrong label value")
	}
}

func TestSampleBatchRequest_Validate(t *testing.T) {
	r := SampleBatchRequest{Samples: []Sample{{MetricID: "m1", Value: 1}}}
	if err := r.Validate(); err != nil {
		t.Errorf("valid batch should not error: %v", err)
	}
}

func TestSampleBatchRequest_Validate_Empty(t *testing.T) {
	r := SampleBatchRequest{Samples: []Sample{}}
	if err := r.Validate(); err == nil {
		t.Errorf("expect error for empty batch")
	}
}

func TestAggregateRequest_Validate(t *testing.T) {
	r := AggregateRequest{MetricID: "m1", Func: AggregateSum}
	if err := r.Validate(); err != nil {
		t.Errorf("valid request should not error: %v", err)
	}
}

func TestAggregateRequest_Validate_InvalidFunc(t *testing.T) {
	r := AggregateRequest{MetricID: "m1", Func: "invalid"}
	if err := r.Validate(); err == nil {
		t.Errorf("expect error for invalid func")
	}
}

func TestValidAggregateFunc(t *testing.T) {
	if !ValidAggregateFunc(AggregateSum) {
		t.Errorf("sum should be valid")
	}
	if !ValidAggregateFunc(AggregateAvg) {
		t.Errorf("avg should be valid")
	}
	if !ValidAggregateFunc(AggregateMax) {
		t.Errorf("max should be valid")
	}
	if !ValidAggregateFunc(AggregateMin) {
		t.Errorf("min should be valid")
	}
	if !ValidAggregateFunc(AggregateCount) {
		t.Errorf("count should be valid")
	}
	if ValidAggregateFunc("invalid") {
		t.Errorf("invalid should not be valid")
	}
}

func TestSortSamplesByTime(t *testing.T) {
	now := time.Now()
	samples := []*Sample{
		{Timestamp: now.Add(time.Hour)},
		{Timestamp: now},
		{Timestamp: now.Add(2 * time.Hour)},
	}
	SortSamplesByTime(samples)
	if !samples[0].Timestamp.Equal(now) {
		t.Errorf("first should be earliest")
	}
}

func TestFilterSamplesByTime(t *testing.T) {
	now := time.Now()
	samples := []*Sample{
		{Timestamp: now.Add(-2 * time.Hour)},
		{Timestamp: now.Add(-time.Hour)},
		{Timestamp: now},
	}
	filtered := FilterSamplesByTime(samples, now.Add(-90*time.Minute), now.Add(-30*time.Minute))
	if len(filtered) != 1 {
		t.Errorf("expect 1 sample, got %d", len(filtered))
	}
}

func TestMatchLabels(t *testing.T) {
	a := map[string]string{"k1": "v1", "k2": "v2"}
	b := map[string]string{"k1": "v1", "k2": "v2"}
	if !MatchLabels(a, b) {
		t.Errorf("should match identical labels")
	}
	c := map[string]string{"k1": "v1"}
	if MatchLabels(a, c) {
		t.Errorf("should not match different length labels")
	}
	d := map[string]string{"k1": "v1", "k2": "v3"}
	if MatchLabels(a, d) {
		t.Errorf("should not match different values")
	}
}

func TestLabelsString(t *testing.T) {
	m := map[string]string{"b": "2", "a": "1"}
	s := LabelsString(m)
	if s != "a=1,b=2" {
		t.Errorf("expect sorted labels, got %s", s)
	}
	if LabelsString(nil) != "" {
		t.Errorf("expect empty string for nil map")
	}
}

func TestAlertRule_Validate(t *testing.T) {
	r := &AlertRule{Name: "rule1", MetricID: "m1", Condition: RuleConditionGT, Threshold: 80, Severity: RuleSeverityCritical}
	if err := r.Validate(); err != nil {
		t.Errorf("valid rule should not error: %v", err)
	}
}

func TestAlertRule_Validate_InvalidCondition(t *testing.T) {
	r := &AlertRule{Name: "rule1", MetricID: "m1", Condition: "invalid", Threshold: 80, Severity: RuleSeverityCritical}
	if err := r.Validate(); err == nil {
		t.Errorf("expect error for invalid condition")
	}
}

func TestAlertRule_Validate_NegativeDuration(t *testing.T) {
	r := &AlertRule{Name: "rule1", MetricID: "m1", Condition: RuleConditionGT, Threshold: 80, Duration: -1, Severity: RuleSeverityCritical}
	if err := r.Validate(); err == nil {
		t.Errorf("expect error for negative duration")
	}
}

func TestAlertRule_Validate_InvalidSeverity(t *testing.T) {
	r := &AlertRule{Name: "rule1", MetricID: "m1", Condition: RuleConditionGT, Threshold: 80, Severity: "invalid"}
	if err := r.Validate(); err == nil {
		t.Errorf("expect error for invalid severity")
	}
}

func TestAlertRule_Validate_DefaultStatus(t *testing.T) {
	r := &AlertRule{Name: "rule1", MetricID: "m1", Condition: RuleConditionGT, Threshold: 80, Severity: RuleSeverityCritical}
	r.Validate()
	if r.Status != RuleStatusEnabled {
		t.Errorf("expect default status enabled, got %s", r.Status)
	}
}

func TestAlertRuleFilter_Match(t *testing.T) {
	r := &AlertRule{MetricID: "m1", Name: "cpu", Status: RuleStatusEnabled, Severity: RuleSeverityCritical}
	f := AlertRuleFilter{MetricID: "m1"}
	if !f.Match(r) {
		t.Errorf("should match by metric_id")
	}
	f = AlertRuleFilter{Status: RuleStatusDisabled}
	if f.Match(r) {
		t.Errorf("should not match by wrong status")
	}
	f = AlertRuleFilter{Keyword: "cpu"}
	if !f.Match(r) {
		t.Errorf("should match by keyword")
	}
}

func TestEvaluateCondition(t *testing.T) {
	if !EvaluateCondition(85, 80, RuleConditionGT) {
		t.Errorf("85 > 80 should be true")
	}
	if EvaluateCondition(80, 80, RuleConditionGT) {
		t.Errorf("80 > 80 should be false")
	}
	if !EvaluateCondition(80, 80, RuleConditionGTE) {
		t.Errorf("80 >= 80 should be true")
	}
	if !EvaluateCondition(75, 80, RuleConditionLT) {
		t.Errorf("75 < 80 should be true")
	}
	if EvaluateCondition(80, 80, RuleConditionLT) {
		t.Errorf("80 < 80 should be false")
	}
	if !EvaluateCondition(80, 80, RuleConditionLTE) {
		t.Errorf("80 <= 80 should be true")
	}
	if EvaluateCondition(85, 80, "invalid") {
		t.Errorf("invalid condition should be false")
	}
}

func TestAlert_Validate(t *testing.T) {
	a := &Alert{RuleID: "r1", MetricID: "m1", Status: AlertStatusFiring, Severity: AlertSeverityCritical}
	if err := a.Validate(); err != nil {
		t.Errorf("valid alert should not error: %v", err)
	}
}

func TestAlert_Validate_InvalidStatus(t *testing.T) {
	a := &Alert{RuleID: "r1", MetricID: "m1", Status: "invalid", Severity: AlertSeverityCritical}
	if err := a.Validate(); err == nil {
		t.Errorf("expect error for invalid status")
	}
}

func TestAlert_Validate_InvalidSeverity(t *testing.T) {
	a := &Alert{RuleID: "r1", MetricID: "m1", Status: AlertStatusFiring, Severity: "invalid"}
	if err := a.Validate(); err == nil {
		t.Errorf("expect error for invalid severity")
	}
}

func TestAlertFilter_Match(t *testing.T) {
	a := &Alert{Status: AlertStatusFiring, Severity: AlertSeverityCritical, RuleID: "r1", MetricID: "m1"}
	f := AlertFilter{Status: AlertStatusFiring}
	if !f.Match(a) {
		t.Errorf("should match by status")
	}
	f = AlertFilter{Severity: AlertSeverityWarning}
	if f.Match(a) {
		t.Errorf("should not match by wrong severity")
	}
	f = AlertFilter{RuleID: "r1"}
	if !f.Match(a) {
		t.Errorf("should match by rule_id")
	}
	f = AlertFilter{MetricID: "m2"}
	if f.Match(a) {
		t.Errorf("should not match by wrong metric_id")
	}
}

func TestAlert_CanTransition(t *testing.T) {
	a := &Alert{Status: AlertStatusFiring}
	if !a.CanTransition(AlertStatusResolved) {
		t.Errorf("should allow firing -> resolved")
	}
	if a.CanTransition(AlertStatusFiring) {
		t.Errorf("should not allow firing -> firing")
	}
	a.Status = AlertStatusResolved
	if !a.CanTransition(AlertStatusFiring) {
		t.Errorf("should allow resolved -> firing")
	}
}

func TestChannel_Validate(t *testing.T) {
	c := &Channel{Name: "email", Type: ChannelTypeEmail, Address: "a@b.com"}
	if err := c.Validate(); err != nil {
		t.Errorf("valid channel should not error: %v", err)
	}
}

func TestChannel_Validate_EmptyName(t *testing.T) {
	c := &Channel{Type: ChannelTypeEmail, Address: "a@b.com"}
	if err := c.Validate(); err == nil {
		t.Errorf("expect error for empty name")
	}
}

func TestChannel_Validate_InvalidType(t *testing.T) {
	c := &Channel{Name: "ch", Type: "invalid", Address: "a@b.com"}
	if err := c.Validate(); err == nil {
		t.Errorf("expect error for invalid type")
	}
}

func TestChannel_Validate_EmptyAddress(t *testing.T) {
	c := &Channel{Name: "ch", Type: ChannelTypeEmail}
	if err := c.Validate(); err == nil {
		t.Errorf("expect error for empty address")
	}
}

func TestChannel_Validate_DefaultStatus(t *testing.T) {
	c := &Channel{Name: "ch", Type: ChannelTypeEmail, Address: "a@b.com"}
	c.Validate()
	if c.Status != ChannelStatusEnabled {
		t.Errorf("expect default status enabled, got %s", c.Status)
	}
}

func TestChannelFilter_Match(t *testing.T) {
	c := &Channel{Name: "email", Type: ChannelTypeEmail, Status: ChannelStatusEnabled}
	f := ChannelFilter{Type: ChannelTypeEmail}
	if !f.Match(c) {
		t.Errorf("should match by type")
	}
	f = ChannelFilter{Status: ChannelStatusDisabled}
	if f.Match(c) {
		t.Errorf("should not match by wrong status")
	}
	f = ChannelFilter{Keyword: "email"}
	if !f.Match(c) {
		t.Errorf("should match by keyword")
	}
}

func TestNotification_Validate(t *testing.T) {
	n := &Notification{AlertID: "a1", ChannelID: "c1"}
	if err := n.Validate(); err != nil {
		t.Errorf("valid notification should not error: %v", err)
	}
}

func TestNotification_Validate_EmptyAlertID(t *testing.T) {
	n := &Notification{ChannelID: "c1"}
	if err := n.Validate(); err == nil {
		t.Errorf("expect error for empty alert_id")
	}
}

func TestNotification_Validate_DefaultStatus(t *testing.T) {
	n := &Notification{AlertID: "a1", ChannelID: "c1"}
	n.Validate()
	if n.Status != NotificationStatusPending {
		t.Errorf("expect default status pending, got %s", n.Status)
	}
}

func TestNotificationFilter_Match(t *testing.T) {
	n := &Notification{AlertID: "a1", ChannelID: "c1", Status: NotificationStatusPending}
	f := NotificationFilter{AlertID: "a1"}
	if !f.Match(n) {
		t.Errorf("should match by alert_id")
	}
	f = NotificationFilter{ChannelID: "c2"}
	if f.Match(n) {
		t.Errorf("should not match by wrong channel_id")
	}
	f = NotificationFilter{Status: NotificationStatusSent}
	if f.Match(n) {
		t.Errorf("should not match by wrong status")
	}
}

func TestNotification_MarkSent(t *testing.T) {
	n := &Notification{Status: NotificationStatusPending}
	n.MarkSent()
	if n.Status != NotificationStatusSent {
		t.Errorf("expect sent status, got %s", n.Status)
	}
	if n.SentAt == nil {
		t.Errorf("sent_at should not be nil")
	}
}

func TestNotification_MarkFailed(t *testing.T) {
	n := &Notification{Status: NotificationStatusPending}
	n.MarkFailed()
	if n.Status != NotificationStatusFailed {
		t.Errorf("expect failed status, got %s", n.Status)
	}
}

func TestBuildNotificationContent(t *testing.T) {
	alert := &Alert{TriggerValue: 85, Status: AlertStatusFiring, Severity: AlertSeverityCritical}
	rule := &AlertRule{Name: "cpu_high"}
	metric := &Metric{Name: "cpu"}
	content := BuildNotificationContent(alert, rule, metric)
	if content == "" {
		t.Errorf("content should not be empty")
	}
}

func TestValidationError(t *testing.T) {
	e := NewValidationError("field", "message")
	if e.Error() != "field: message" {
		t.Errorf("expect 'field: message', got %s", e.Error())
	}
}

func TestValidationError_NoField(t *testing.T) {
	e := NewValidationError("", "message")
	if e.Error() != "message" {
		t.Errorf("expect 'message', got %s", e.Error())
	}
}

func TestIsValidationError(t *testing.T) {
	if !IsValidationError(NewValidationError("f", "m")) {
		t.Errorf("should be validation error")
	}
	if IsValidationError(nil) {
		t.Errorf("nil should not be validation error")
	}
	if IsValidationError(errors.New("plain error")) {
		t.Errorf("plain error should not be validation error")
	}
}
