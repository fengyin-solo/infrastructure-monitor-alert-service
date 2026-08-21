package store

import (
	"monitoralert/internal/model"
)

func (s *MemoryStore) CreateSample(samp *model.Sample) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.samples[samp.ID] = samp
	return nil
}

func (s *MemoryStore) GetSample(id string) (*model.Sample, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	samp, ok := s.samples[id]
	if !ok {
		return nil, ErrNotFound
	}
	return cloneSample(samp), nil
}

func (s *MemoryStore) ListSamples() []*model.Sample {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Sample, 0, len(s.samples))
	for _, samp := range s.samples {
		list = append(list, cloneSample(samp))
	}
	return list
}

func (s *MemoryStore) ListSamplesByMetricID(metricID string) []*model.Sample {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Sample, 0)
	for _, samp := range s.samples {
		if samp.MetricID == metricID {
			list = append(list, cloneSample(samp))
		}
	}
	return list
}

// cloneSample 返回样本的独立拷贝，包含深拷贝的标签。
// 这样调用方对返回样本的修改不会回写到存储内部状态，保证读路径与存储隔离。
func cloneSample(samp *model.Sample) *model.Sample {
	if samp == nil {
		return nil
	}
	cp := *samp
	cp.Labels = model.CloneLabels(samp.Labels)
	return &cp
}

func (s *MemoryStore) DeleteSample(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.samples[id]; !ok {
		return ErrNotFound
	}
	delete(s.samples, id)
	return nil
}

func (s *MemoryStore) DeleteSamplesByMetricID(metricID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, samp := range s.samples {
		if samp.MetricID == metricID {
			delete(s.samples, id)
		}
	}
	return nil
}
