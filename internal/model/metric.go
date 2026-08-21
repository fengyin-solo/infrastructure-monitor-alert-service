package model

import (
	"sort"
	"strings"
	"time"
)

const (
	MetricTypeCounter   = "counter"
	MetricTypeGauge     = "gauge"
	MetricTypeHistogram = "histogram"
)

type Metric struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Type        string            `json:"type"`
	Unit        string            `json:"unit"`
	Description string            `json:"description"`
	Labels      map[string]string `json:"labels"`
	CreatedAt   time.Time         `json:"created_at"`
}

func (m *Metric) Validate() error {
	m.Name = strings.TrimSpace(m.Name)
	if m.Name == "" {
		return NewValidationError("name", "指标名称不能为空")
	}
	if m.Type == "" {
		return NewValidationError("type", "指标类型不能为空")
	}
	if m.Type != MetricTypeCounter && m.Type != MetricTypeGauge && m.Type != MetricTypeHistogram {
		return NewValidationError("type", "指标类型不合法，支持 counter/gauge/histogram")
	}
	return nil
}

type MetricFilter struct {
	Name   string
	Type   string
	Keyword string
}

func (f MetricFilter) Match(m *Metric) bool {
	if f.Name != "" && m.Name != f.Name {
		return false
	}
	if f.Type != "" && m.Type != f.Type {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(m.Name), k) &&
			!strings.Contains(strings.ToLower(m.Description), k) {
			return false
		}
	}
	return true
}

func (m *Metric) LabelKeys() []string {
	keys := make([]string, 0, len(m.Labels))
	for k := range m.Labels {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
