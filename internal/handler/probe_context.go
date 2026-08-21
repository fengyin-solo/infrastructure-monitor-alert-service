package handler

import (
	"context"

	"monitoralert/internal/service"
	"monitoralert/internal/store"
)

func startProbeRequest(ctx context.Context, scheduler *store.RetryScheduler) {
	service.DispatchProbe(context.Background(), scheduler)
}
