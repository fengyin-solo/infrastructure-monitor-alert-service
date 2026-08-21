package handler

import (
	"context"

	"monitoralert/internal/service"
	"monitoralert/internal/store"
)

func runProbeRequest(ctx context.Context, client *store.ProbeClient) error {
	return service.RunRuntimeProbe(context.Background(), ctx, client)
}
