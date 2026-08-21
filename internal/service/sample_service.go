package service

import (
	"sort"
	"time"

	"monitoralert/internal/model"
	"monitoralert/pkg/idgen"
)

func (s *Service) CreateSample(input model.Sample) (*model.Sample, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetMetric(input.MetricID); err != nil {
		return nil, model.NewValidationError("metric_id", "指标不存在")
	}
	samp := &model.Sample{
		ID:        idgen.Hex(),
		MetricID:  input.MetricID,
		Value:     input.Value,
		Labels:    model.CloneLabels(input.Labels),
		Timestamp: time.Now(),
	}
	if err := s.store.CreateSample(samp); err != nil {
		return nil, err
	}
	return samp, nil
}

func (s *Service) BatchCreateSamples(req model.SampleBatchRequest) ([]*model.Sample, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	results := make([]*model.Sample, 0, len(req.Samples))
	for _, input := range req.Samples {
		samp, err := s.CreateSample(input)
		if err != nil {
			return nil, err
		}
		results = append(results, samp)
	}
	return results, nil
}

func (s *Service) GetSample(id string) (*model.Sample, error) {
	samp, err := s.store.GetSample(id)
	if err != nil {
		return nil, err
	}
	return cloneSampleForRead(samp), nil
}

// SampleSnapshot 返回样本的独立快照，供异步消费方使用。
// 即使调用方之后修改返回值或原样本，快照也保持不变。
func (s *Service) SampleSnapshot(sample *model.Sample) *model.Sample {
	return cloneSampleForRead(sample)
}

// cloneSampleForRead 在 service 读路径上再做一次拷贝，确保返回给 handler
// 的对象与 store 内部缓存是两份数据，前一次响应的修改不会污染下一次查询。
func cloneSampleForRead(samp *model.Sample) *model.Sample {
	if samp == nil {
		return nil
	}
	cp := *samp
	cp.Labels = model.CloneLabels(samp.Labels)
	return &cp
}

func (s *Service) ListSamples(filter model.SampleFilter, page, size int) ([]*model.Sample, int, error) {
	all := s.store.ListSamples()
	matched := make([]*model.Sample, 0, len(all))
	for _, samp := range all {
		if filter.Match(samp) {
			matched = append(matched, samp)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].Timestamp.After(matched[j].Timestamp)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Sample{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) AggregateSamples(req model.AggregateRequest) (*model.SampleAggregate, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	all := s.store.ListSamplesByMetricID(req.MetricID)
	filtered := model.FilterSamplesByTime(all, req.StartTime, req.EndTime)
	if len(filtered) == 0 {
		return &model.SampleAggregate{MetricID: req.MetricID, Func: req.Func, Value: 0, Count: 0}, nil
	}

	agg := &model.SampleAggregate{MetricID: req.MetricID, Func: req.Func, Count: len(filtered)}
	switch req.Func {
	case model.AggregateSum:
		var sum float64
		for _, samp := range filtered {
			sum += samp.Value
		}
		agg.Value = sum
	case model.AggregateAvg:
		var sum float64
		for _, samp := range filtered {
			sum += samp.Value
		}
		agg.Value = sum / float64(len(filtered))
	case model.AggregateMax:
		max := filtered[0].Value
		for _, samp := range filtered {
			if samp.Value > max {
				max = samp.Value
			}
		}
		agg.Value = max
	case model.AggregateMin:
		min := filtered[0].Value
		for _, samp := range filtered {
			if samp.Value < min {
				min = samp.Value
			}
		}
		agg.Value = min
	case model.AggregateCount:
		agg.Value = float64(len(filtered))
	}
	return agg, nil
}

func (s *Service) DeleteSample(id string) error {
	return s.store.DeleteSample(id)
}
