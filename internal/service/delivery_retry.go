package service

import (
	"monitoralert/internal/model"
	"monitoralert/internal/store"
)

func DeliverWithRetry(commits *store.DeliveryCommitLog, key string, operation func() error) error {
	var first error
	for attempt := 0; attempt < 2; attempt++ {
		err := model.NormalizeDeliveryError(commits.Attempt(key, operation))
		if err == nil { return first }
		if first == nil { first = err }
		if !model.DeliveryRetryable(err) { return err }
	}
	return first
}
