// Package store 定义数据访问接口与内存实现。
package store

import (
	"errors"

	"monitoralert/internal/model"
)

var (
	ErrNotFound = errors.New("记录不存在")
	ErrConflict = errors.New("记录已存在或状态冲突")
)

// Store 聚合全部实体的数据访问方法，便于测试时替换实现。
type Store interface {
	// Metric
	CreateMetric(m *model.Metric) error
	GetMetric(id string) (*model.Metric, error)
	GetMetricByName(name string) (*model.Metric, error)
	ListMetrics() []*model.Metric
	UpdateMetric(m *model.Metric) error
	DeleteMetric(id string) error

	// Sample
	CreateSample(s *model.Sample) error
	GetSample(id string) (*model.Sample, error)
	ListSamples() []*model.Sample
	ListSamplesByMetricID(metricID string) []*model.Sample
	DeleteSample(id string) error
	DeleteSamplesByMetricID(metricID string) error

	// AlertRule
	CreateAlertRule(r *model.AlertRule) error
	GetAlertRule(id string) (*model.AlertRule, error)
	ListAlertRules() []*model.AlertRule
	UpdateAlertRule(r *model.AlertRule) error
	DeleteAlertRule(id string) error

	// Alert
	CreateAlert(a *model.Alert) error
	GetAlert(id string) (*model.Alert, error)
	ListAlerts() []*model.Alert
	UpdateAlert(a *model.Alert) error
	DeleteAlert(id string) error
	GetAlertByRuleIDAndStatus(ruleID, status string) (*model.Alert, error)

	// Channel
	CreateChannel(c *model.Channel) error
	GetChannel(id string) (*model.Channel, error)
	ListChannels() []*model.Channel
	UpdateChannel(c *model.Channel) error
	DeleteChannel(id string) error

	// Notification
	CreateNotification(n *model.Notification) error
	GetNotification(id string) (*model.Notification, error)
	ListNotifications() []*model.Notification
	UpdateNotification(n *model.Notification) error
	DeleteNotification(id string) error
}
