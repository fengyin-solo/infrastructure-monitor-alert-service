package model

import (
	"strings"
	"time"
)

const (
	RuleConditionGT  = "gt"
	RuleConditionGTE = "gte"
	RuleConditionLT  = "lt"
	RuleConditionLTE = "lte"
)

const (
	RuleSeverityCritical = "critical"
	RuleSeverityWarning  = "warning"
	RuleSeverityInfo     = "info"
)

const (
	RuleStatusEnabled  = "enabled"
	RuleStatusDisabled = "disabled"
)

type AlertRule struct {
	ID         string    `json:"id"`
	MetricID   string    `json:"metric_id"`
	Name       string    `json:"name"`
	Condition  string    `json:"condition"`
	Threshold  float64   `json:"threshold"`
	Duration   int       `json:"duration"`
	Severity   string    `json:"severity"`
	Status     string    `json:"status"`
	ChannelIDs []string  `json:"channel_ids"`
	CreatedAt  time.Time `json:"created_at"`
}

func (r *AlertRule) Validate() error {
	r.Name = strings.TrimSpace(r.Name)
	if r.Name == "" {
		return NewValidationError("name", "规则名称不能为空")
	}
	if r.MetricID == "" {
		return NewValidationError("metric_id", "指标 ID 不能为空")
	}
	if r.Condition == "" {
		return NewValidationError("condition", "条件不能为空")
	}
	if r.Condition != RuleConditionGT && r.Condition != RuleConditionGTE &&
		r.Condition != RuleConditionLT && r.Condition != RuleConditionLTE {
		return NewValidationError("condition", "条件不合法，支持 gt/gte/lt/lte")
	}
	if r.Duration < 0 {
		return NewValidationError("duration", "持续时间不能为负数")
	}
	if r.Severity == "" {
		return NewValidationError("severity", "严重级别不能为空")
	}
	if r.Severity != RuleSeverityCritical && r.Severity != RuleSeverityWarning && r.Severity != RuleSeverityInfo {
		return NewValidationError("severity", "严重级别不合法")
	}
	if r.Status == "" {
		r.Status = RuleStatusEnabled
	}
	if r.Status != RuleStatusEnabled && r.Status != RuleStatusDisabled {
		return NewValidationError("status", "状态不合法")
	}
	return nil
}

type AlertRuleFilter struct {
	MetricID string
	Status   string
	Severity string
	Keyword  string
}

func (f AlertRuleFilter) Match(r *AlertRule) bool {
	if f.MetricID != "" && r.MetricID != f.MetricID {
		return false
	}
	if f.Status != "" && r.Status != f.Status {
		return false
	}
	if f.Severity != "" && r.Severity != f.Severity {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(r.Name), k) {
			return false
		}
	}
	return true
}

func EvaluateCondition(value, threshold float64, condition string) bool {
	switch condition {
	case RuleConditionGT:
		return value > threshold
	case RuleConditionGTE:
		return value >= threshold
	case RuleConditionLT:
		return value < threshold
	case RuleConditionLTE:
		return value <= threshold
	}
	return false
}
