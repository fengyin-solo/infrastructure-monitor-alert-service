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
	s.last = record
}

func (s *ScopeSink) Last() ScopeRecord {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.last == nil {
		return ScopeRecord{}
	}
	return *s.last
}
