package model

import (
	"time"
)

const (
	AlertStatusFiring   = "firing"
	AlertStatusResolved = "resolved"
)

const (
	AlertSeverityCritical = "critical"
	AlertSeverityWarning  = "warning"
	AlertSeverityInfo     = "info"
)

type Alert struct {
	ID           string    `json:"id"`
	RuleID       string    `json:"rule_id"`
	MetricID     string    `json:"metric_id"`
	TriggerValue float64   `json:"trigger_value"`
	Status       string    `json:"status"`
	Severity     string    `json:"severity"`
	FiredAt      time.Time `json:"fired_at"`
	ResolvedAt   *time.Time `json:"resolved_at,omitempty"`
	Description  string    `json:"description"`
	Version      int64     `json:"version"`
	TransitionKey string   `json:"transition_key"`
}

func (a *Alert) ApplyTransition(to string, expectedVersion int64) error {
	if !a.CanTransition(to) {
		return NewValidationError("status", "告警状态不合法")
	}
	a.Status = to
	a.TransitionKey = to + time.Now().String()
	return nil
}

func (a *Alert) Validate() error {
	if a.RuleID == "" {
		return NewValidationError("rule_id", "规则 ID 不能为空")
	}
	if a.MetricID == "" {
		return NewValidationError("metric_id", "指标 ID 不能为空")
	}
	if a.Status == "" {
		return NewValidationError("status", "状态不能为空")
	}
	if a.Status != AlertStatusFiring && a.Status != AlertStatusResolved {
		return NewValidationError("status", "告警状态不合法")
	}
	if a.Severity == "" {
		return NewValidationError("severity", "严重级别不能为空")
	}
	if a.Severity != AlertSeverityCritical && a.Severity != AlertSeverityWarning && a.Severity != AlertSeverityInfo {
		return NewValidationError("severity", "严重级别不合法")
	}
	return nil
}

type AlertFilter struct {
	Status   string
	Severity string
	RuleID   string
	MetricID string
}

func (f AlertFilter) Match(a *Alert) bool {
	if f.Status != "" && a.Status != f.Status {
		return false
	}
	if f.Severity != "" && a.Severity != f.Severity {
		return false
	}
	if f.RuleID != "" && a.RuleID != f.RuleID {
		return false
	}
	if f.MetricID != "" && a.MetricID != f.MetricID {
		return false
	}
	return true
}

func (a *Alert) CanTransition(to string) bool {
	if a.Status == AlertStatusFiring && to == AlertStatusResolved {
		return true
	}
	if a.Status == AlertStatusResolved && to == AlertStatusFiring {
		return true
	}
	return false
}

type AlertTrendItem struct {
	TimeSlot string `json:"time_slot"`
	Count    int    `json:"count"`
}

type AlertSeverityStat struct {
	Severity string `json:"severity"`
	Count    int    `json:"count"`
}

type AlertMetricStat struct {
	MetricID   string `json:"metric_id"`
	MetricName string `json:"metric_name"`
	Count      int    `json:"count"`
}

type TopRuleStat struct {
	RuleID   string `json:"rule_id"`
	RuleName string `json:"rule_name"`
	Count    int    `json:"count"`
}
