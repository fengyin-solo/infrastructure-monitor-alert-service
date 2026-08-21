package handler

import (
	"context"
	"errors"
	"testing"

	"monitoralert/internal/store"
)

func TestProbeCancellationDoesNotLeakIntoNextRequest(t *testing.T) {
	client := store.NewProbeClient()
	first, cancel := context.WithCancel(context.Background())
	cancel()
	if err := runProbeRequest(first, client); !errors.Is(err, context.Canceled) {
		t.Errorf("cancelled first probe returned success: %v", err)
	}
	if err := runProbeRequest(context.Background(), client); err != nil {
		t.Errorf("healthy second probe inherited old cancellation: %v", err)
	}
}
