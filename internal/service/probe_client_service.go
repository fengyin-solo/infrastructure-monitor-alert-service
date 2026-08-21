package service

import (
	"context"

	"monitoralert/internal/store"
)

func RunRuntimeProbe(workCtx, requestCtx context.Context, client *store.ProbeClient) error {
	return client.Call(context.Background(), requestCtx)
}
