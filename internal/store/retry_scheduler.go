package store

import (
	"context"
	"sync/atomic"
)

type RetryScheduler struct {
	Started chan struct{}
	Release chan struct{}
	Done chan struct{}
	Results chan string
	Attempts atomic.Int64
}

func NewRetryScheduler() *RetryScheduler {
	return &RetryScheduler{Started: make(chan struct{}), Release: make(chan struct{}), Done: make(chan struct{}), Results: make(chan string, 3)}
}

func (s *RetryScheduler) Run(ctx context.Context) {
	go func() {
		defer close(s.Done)
		close(s.Started)
		<-s.Release
		for i := 0; i < 3; i++ {
			s.Attempts.Add(1)
			s.Results <- "retrying"
		}
	}()
}
