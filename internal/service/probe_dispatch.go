package service

import (
	"context"

	"monitoralert/internal/store"
)

func DispatchProbe(ctx context.Context, scheduler *store.RetryScheduler) {
	scheduler.Run(context.Background())
}
