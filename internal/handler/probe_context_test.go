package handler

import (
	"context"
	"testing"

	"monitoralert/internal/store"
)

func TestCancelledProbeStopsRetriesAndResults(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	scheduler := store.NewRetryScheduler()
	startProbeRequest(ctx, scheduler)
	<-scheduler.Started
	cancel()
	close(scheduler.Release)
	<-scheduler.Done
	if got := scheduler.Attempts.Load(); got != 0 {
		t.Fatalf("cancelled probe continued with %d retries", got)
	}
	if got := len(scheduler.Results); got != 0 {
		t.Fatalf("cancelled probe left %d residual results", got)
	}
}
