package logger

import "sync"

type ScopeRecord struct {
	Tenant string
	Labels []string
}

type ScopeSink struct {
	mu sync.Mutex
	last *ScopeRecord
}

func (s *ScopeSink) Record(record *ScopeRecord) {
	s.mu.Lock()
	defer s.mu.Unlock()
	// 深拷 Labels，使记录成为不可变快照：此后调用方或池化对象
	// 改写各自持有的切片都不会污染已落库的日志。
	labels := make([]string, len(record.Labels))
	copy(labels, record.Labels)
	s.last = &ScopeRecord{Tenant: record.Tenant, Labels: labels}
}

func (s *ScopeSink) Last() ScopeRecord {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.last == nil {
		return ScopeRecord{}
	}
	return *s.last
}
