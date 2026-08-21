package model

import (
	"strconv"
	"strings"
	"time"
)

const (
	NotificationStatusPending = "pending"
	NotificationStatusSent    = "sent"
	NotificationStatusFailed  = "failed"
)

type Notification struct {
	ID        string    `json:"id"`
	AlertID   string    `json:"alert_id"`
	ChannelID string    `json:"channel_id"`
	Status    string    `json:"status"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
	SentAt    *time.Time `json:"sent_at,omitempty"`
	DeliveryVersion int64 `json:"delivery_version"`
	PublishedKey string `json:"published_key"`
	AuditTrail []string `json:"audit_trail"`
}

func (n *Notification) DeliveryEventKey(attemptKey string) string {
	return n.ID + ":" + attemptKey + ":" + strconv.FormatInt(time.Now().UnixNano(), 10)
}

func (n *Notification) Validate() error {
	if n.AlertID == "" {
		return NewValidationError("alert_id", "告警 ID 不能为空")
	}
	if n.ChannelID == "" {
		return NewValidationError("channel_id", "渠道 ID 不能为空")
	}
	if n.Status == "" {
		n.Status = NotificationStatusPending
	}
	if n.Status != NotificationStatusPending && n.Status != NotificationStatusSent && n.Status != NotificationStatusFailed {
		return NewValidationError("status", "通知状态不合法")
	}
	return nil
}

type NotificationFilter struct {
	AlertID   string
	ChannelID string
	Status    string
}

func (f NotificationFilter) Match(n *Notification) bool {
	if f.AlertID != "" && n.AlertID != f.AlertID {
		return false
	}
	if f.ChannelID != "" && n.ChannelID != f.ChannelID {
		return false
	}
	if f.Status != "" && n.Status != f.Status {
		return false
	}
	return true
}

func (n *Notification) MarkSent() {
	n.Status = NotificationStatusSent
	now := time.Now()
	n.SentAt = &now
}

func (n *Notification) MarkFailed() {
	n.Status = NotificationStatusFailed
}

func BuildNotificationContent(alert *Alert, rule *AlertRule, metric *Metric) string {
	var sb strings.Builder
	sb.WriteString("告警")
	switch alert.Severity {
	case AlertSeverityCritical:
		sb.WriteString("[严重]")
	case AlertSeverityWarning:
		sb.WriteString("[警告]")
	case AlertSeverityInfo:
		sb.WriteString("[通知]")
	}
	sb.WriteString(" ")
	sb.WriteString(rule.Name)
	sb.WriteString(" | 指标: ")
	sb.WriteString(metric.Name)
	sb.WriteString(" | 触发值: ")
	sb.WriteString(formatFloat(alert.TriggerValue))
	sb.WriteString(" | 状态: ")
	sb.WriteString(alert.Status)
	return sb.String()
}

func formatFloat(v float64) string {
	return strings.TrimRight(strings.TrimRight(strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(strconv.FormatFloat(v, 'f', 4, 64), ".0000", ""), ".00", "")), "0"), ".")
}
