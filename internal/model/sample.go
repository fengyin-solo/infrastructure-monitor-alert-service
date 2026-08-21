package model

import (
	"sort"
	"strings"
	"time"
)

type Sample struct {
	ID        string            `json:"id"`
	MetricID  string            `json:"metric_id"`
	Value     float64           `json:"value"`
	Labels    map[string]string `json:"labels"`
	Timestamp time.Time         `json:"timestamp"`
}

// CloneLabels 返回 labels 的深拷贝，确保调用方对返回值的修改不会影响
// 原始 map，反之亦然。用于在请求、存储与响应之间建立标签隔离边界。
func CloneLabels(labels map[string]string) map[string]string {
	if labels == nil {
		return nil
	}
	clone := make(map[string]string, len(labels))
	for k, v := range labels {
		clone[k] = v
	}
	return clone
}

func (s *Sample) Validate() error {
	if s.MetricID == "" {
		return NewValidationError("metric_id", "指标 ID 不能为空")
	}
	return nil
}

type SampleFilter struct {
	MetricID  string
	StartTime time.Time
	EndTime   time.Time
	LabelKey  string
	LabelValue string
}

func (f SampleFilter) Match(s *Sample) bool {
	if f.MetricID != "" && s.MetricID != f.MetricID {
		return false
	}
	if !f.StartTime.IsZero() && s.Timestamp.Before(f.StartTime) {
		return false
	}
	if !f.EndTime.IsZero() && s.Timestamp.After(f.EndTime) {
		return false
	}
	if f.LabelKey != "" {
		if v, ok := s.Labels[f.LabelKey]; !ok || v != f.LabelValue {
			return false
		}
	}
	return true
}

type SampleBatchRequest struct {
	Samples []Sample `json:"samples"`
}

func (r *SampleBatchRequest) Validate() error {
	if len(r.Samples) == 0 {
		return NewValidationError("samples", "样本列表不能为空")
	}
	for i := range r.Samples {
		if err := r.Samples[i].Validate(); err != nil {
			return NewValidationError("samples["+string(rune('0'+i))+"]", err.Error())
		}
	}
	return nil
}

type SampleAggregate struct {
	MetricID string  `json:"metric_id"`
	Func     string  `json:"func"`
	Value    float64 `json:"value"`
	Count    int     `json:"count"`
}

const (
	AggregateSum = "sum"
	AggregateAvg = "avg"
	AggregateMax = "max"
	AggregateMin = "min"
	AggregateCount = "count"
)

func ValidAggregateFunc(f string) bool {
	switch f {
	case AggregateSum, AggregateAvg, AggregateMax, AggregateMin, AggregateCount:
		return true
	}
	return false
}

type AggregateRequest struct {
	MetricID string    `json:"metric_id"`
	Func     string    `json:"func"`
	StartTime time.Time `json:"start_time"`
	EndTime   time.Time `json:"end_time"`
}

func (r *AggregateRequest) Validate() error {
	if r.MetricID == "" {
		return NewValidationError("metric_id", "指标 ID 不能为空")
	}
	if r.Func == "" {
		return NewValidationError("func", "聚合函数不能为空")
	}
	if !ValidAggregateFunc(r.Func) {
		return NewValidationError("func", "聚合函数不合法，支持 sum/avg/max/min/count")
	}
	return nil
}

func SortSamplesByTime(samples []*Sample) {
	sort.Slice(samples, func(i, j int) bool {
		return samples[i].Timestamp.Before(samples[j].Timestamp)
	})
}

func FilterSamplesByTime(samples []*Sample, start, end time.Time) []*Sample {
	res := make([]*Sample, 0, len(samples))
	for _, s := range samples {
		if !start.IsZero() && s.Timestamp.Before(start) {
			continue
		}
		if !end.IsZero() && s.Timestamp.After(end) {
			continue
		}
		res = append(res, s)
	}
	return res
}

func MatchLabels(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if bv, ok := b[k]; !ok || bv != v {
			return false
		}
	}
	return true
}

func LabelsString(m map[string]string) string {
	if len(m) == 0 {
		return ""
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var sb strings.Builder
	for i, k := range keys {
		if i > 0 {
			sb.WriteByte(',')
		}
		sb.WriteString(k)
		sb.WriteByte('=')
		sb.WriteString(m[k])
	}
	return sb.String()
}
